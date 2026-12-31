package collectorfleet

import (
	"context"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	opampCommon "github.com/open-telemetry/opamp-go/client/types"
	"github.com/open-telemetry/opamp-go/protobufs"
	"github.com/open-telemetry/opamp-go/server"
	opampTypes "github.com/open-telemetry/opamp-go/server/types"
)

const opampCapabilities = protobufs.ServerCapabilities_ServerCapabilities_AcceptsStatus |
	protobufs.ServerCapabilities_ServerCapabilities_AcceptsEffectiveConfig

const opampProtobufContentType = "application/x-protobuf"

type opampSession struct {
	cluster *collectorfleettypes.CollectorCluster
	isHTTP  bool
}

type noopOpAMPLogger struct{}

func (noopOpAMPLogger) Debugf(context.Context, string, ...any) {}
func (noopOpAMPLogger) Errorf(context.Context, string, ...any) {}

type slogOpAMPLogger struct{ logger *slog.Logger }

func NewSlogLogger(logger *slog.Logger) opampCommon.Logger {
	if logger == nil {
		return noopOpAMPLogger{}
	}
	return slogOpAMPLogger{logger: logger.With(slog.String("pkg", "collectorfleet.opamp"))}
}

func (l slogOpAMPLogger) Debugf(ctx context.Context, format string, args ...any) {
	l.logger.DebugContext(ctx, fmt.Sprintf(format, args...))
}

func (l slogOpAMPLogger) Errorf(ctx context.Context, format string, args ...any) {
	l.logger.ErrorContext(ctx, fmt.Sprintf(format, args...))
}

func (s *service) OpAMPHandler() http.Handler {
	s.opampOnce.Do(func() {
		logger := s.logger
		if logger == nil {
			logger = noopOpAMPLogger{}
		}
		srv := server.New(logger)
		handler, connCtx, err := srv.Attach(server.Settings{
			Callbacks: opampTypes.Callbacks{
				OnConnecting: s.onConnecting,
			},
		})
		if err != nil {
			s.opampErr = err
			s.opampHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "opamp endpoint unavailable", http.StatusInternalServerError)
			})
			return
		}
		s.opampServer = srv
		s.opampConnCtx = connCtx
		s.opampHandler = http.HandlerFunc(handler)
	})
	return s.opampHandler
}

func (s *service) OpAMPConnContext() server.ConnContext {
	_ = s.OpAMPHandler()
	return s.opampConnCtx
}

func (s *service) onConnecting(req *http.Request) opampTypes.ConnectionResponse {
	cluster, err := s.AuthenticateBearerToken(req.Context(), req.Header.Get("Authorization"))
	if err != nil {
		return opampTypes.ConnectionResponse{
			Accept:         false,
			HTTPStatusCode: http.StatusUnauthorized,
		}
	}
	session := &opampSession{
		cluster: cluster,
		isHTTP:  req.Header.Get("Content-Type") == opampProtobufContentType,
	}
	return opampTypes.ConnectionResponse{
		Accept: true,
		ConnectionCallbacks: opampTypes.ConnectionCallbacks{
			OnMessage: func(ctx context.Context, conn opampTypes.Connection, msg *protobufs.AgentToServer) *protobufs.ServerToAgent {
				return s.onMessage(ctx, session, conn, msg)
			},
			OnConnectionClose: func(conn opampTypes.Connection) {
				s.onConnectionClose(session, conn)
			},
		},
	}
}

func (s *service) onMessage(ctx context.Context, session *opampSession, conn opampTypes.Connection, msg *protobufs.AgentToServer) *protobufs.ServerToAgent {
	uid := formatInstanceUID(msg.GetInstanceUid())
	if uid == "" {
		return &protobufs.ServerToAgent{
			ErrorResponse: &protobufs.ServerErrorResponse{
				Type:         protobufs.ServerErrorResponseType_ServerErrorResponseType_BadRequest,
				ErrorMessage: "instance_uid is required",
			},
		}
	}

	if !session.isHTTP {
		s.trackConnection(session.cluster.ID.StringValue(), conn, uid)
	}

	version, hasVersion := extractAgentVersion(msg.GetAgentDescription())
	state := collectorfleettypes.StateConnected
	lastError := ""
	hasHealth := msg.GetHealth() != nil
	if hasHealth && !msg.GetHealth().GetHealthy() {
		state = collectorfleettypes.StateError
		lastError = msg.GetHealth().GetLastError()
	}

	_ = s.store.UpsertInstance(ctx, InstanceHeartbeat{
		ClusterID:   session.cluster.ID,
		InstanceUID: uid,
		Version:     version,
		HasVersion:  hasVersion,
		State:       state,
		LastError:   lastError,
		HasHealth:   hasHealth,
		SeenAt:      s.now(),
	})

	return &protobufs.ServerToAgent{
		InstanceUid:  msg.GetInstanceUid(),
		Capabilities: uint64(opampCapabilities),
	}
}

func (s *service) onConnectionClose(session *opampSession, conn opampTypes.Connection) {
	if session.isHTTP {
		// Plain HTTP OpAMP polling closes the virtual connection after every poll.
		return
	}
	uid, ok := s.untrackConnection(session.cluster.ID.StringValue(), conn)
	if !ok || uid == "" {
		return
	}
	_ = s.store.MarkInstanceDisconnected(context.Background(), session.cluster.ID, uid, s.now())
}

func formatInstanceUID(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	if id, err := valuer.NewUUIDFromBytes(raw); err == nil {
		return id.StringValue()
	}
	return hex.EncodeToString(raw)
}

func extractAgentVersion(desc *protobufs.AgentDescription) (string, bool) {
	if desc == nil {
		return "", false
	}
	for _, kv := range desc.GetIdentifyingAttributes() {
		if kv.GetKey() == "service.version" {
			return kv.GetValue().GetStringValue(), true
		}
	}
	return "", false
}
