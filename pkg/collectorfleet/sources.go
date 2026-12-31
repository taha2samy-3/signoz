package collectorfleet

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/valuer"
)

const maxSampleMetrics = 25

func (s *service) ListSources(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.GettableSource, error) {
	sources, links, err := s.store.ListSources(ctx, orgID)
	if err != nil {
		return nil, err
	}
	secrets, err := s.store.ListSecrets(ctx, orgID)
	if err != nil {
		return nil, err
	}
	secretFiles := make(map[string]string, len(secrets))
	for _, sec := range secrets {
		secretFiles[sec.Name] = collectorfleettypes.FormatSecretFilePath(sec.FileName)
	}
	out := make([]collectorfleettypes.GettableSource, 0, len(sources))
	for _, src := range sources {
		view, err := s.buildSourceView(src, links[src.ID.StringValue()], secretFiles)
		if err != nil {
			return nil, err
		}
		out = append(out, view)
	}
	return out, nil
}

func (s *service) GetSource(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.GettableSource, error) {
	src, clusterIDs, err := s.store.GetSource(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	secretFiles, err := s.secretFileMap(ctx, orgID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(clusterIDs))
	for i, cid := range clusterIDs {
		ids[i] = cid.StringValue()
	}
	view, err := s.buildSourceView(*src, ids, secretFiles)
	if err != nil {
		return nil, err
	}
	return &view, nil
}

func (s *service) CreateSource(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PostableSource) (*collectorfleettypes.GettableSource, error) {
	name, spec, err := collectorfleettypes.ValidateAndNormalizeSource(req.Kind, req.Name, req.Spec)
	if err != nil {
		return nil, err
	}
	secretFilePath, err := s.resolveSourceSecret(ctx, orgID, spec)
	if err != nil {
		return nil, err
	}
	clusterIDs, err := s.validateClusterIDs(ctx, orgID, req.ClusterIDs)
	if err != nil {
		return nil, err
	}
	specJSON, err := json.Marshal(spec)
	if err != nil {
		return nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to encode source spec")
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	now := s.now()
	src := &collectorfleettypes.CollectorSource{
		Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
		TimeAuditable: types.TimeAuditable{CreatedAt: now, UpdatedAt: now},
		OrgID:         orgID,
		Kind:          collectorfleettypes.SourceKindPrometheus,
		Name:          name,
		Spec:          string(specJSON),
		Enabled:       enabled,
	}
	if err := s.store.CreateSource(ctx, src, clusterIDs); err != nil {
		return nil, err
	}
	rendered, err := collectorfleettypes.BuildPrometheusYAML(name, spec, secretFilePath)
	if err != nil {
		return nil, err
	}
	idStrings := make([]string, len(clusterIDs))
	for i, cid := range clusterIDs {
		idStrings[i] = cid.StringValue()
	}
	return &collectorfleettypes.GettableSource{
		ID:         src.ID,
		OrgID:      src.OrgID,
		Kind:       src.Kind,
		Name:       src.Name,
		Enabled:    src.Enabled,
		Spec:       spec,
		ClusterIDs: idStrings,
		YAML:       rendered,
		CreatedAt:  src.CreatedAt,
		UpdatedAt:  src.UpdatedAt,
	}, nil
}

func (s *service) UpdateSource(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.UpdatableSource) (*collectorfleettypes.GettableSource, error) {
	existing, _, err := s.store.GetSource(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	name, spec, err := collectorfleettypes.ValidateAndNormalizeSource(existing.Kind, req.Name, req.Spec)
	if err != nil {
		return nil, err
	}
	secretFilePath, err := s.resolveSourceSecret(ctx, orgID, spec)
	if err != nil {
		return nil, err
	}
	clusterIDs, err := s.validateClusterIDs(ctx, orgID, req.ClusterIDs)
	if err != nil {
		return nil, err
	}
	specJSON, err := json.Marshal(spec)
	if err != nil {
		return nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to encode source spec")
	}
	existing.Name = name
	existing.Spec = string(specJSON)
	if req.Enabled != nil {
		existing.Enabled = *req.Enabled
	}
	existing.UpdatedAt = s.now()
	if err := s.store.UpdateSource(ctx, existing, clusterIDs); err != nil {
		return nil, err
	}
	rendered, err := collectorfleettypes.BuildPrometheusYAML(name, spec, secretFilePath)
	if err != nil {
		return nil, err
	}
	idStrings := make([]string, len(clusterIDs))
	for i, cid := range clusterIDs {
		idStrings[i] = cid.StringValue()
	}
	return &collectorfleettypes.GettableSource{
		ID:         existing.ID,
		OrgID:      existing.OrgID,
		Kind:       existing.Kind,
		Name:       existing.Name,
		Enabled:    existing.Enabled,
		Spec:       spec,
		ClusterIDs: idStrings,
		YAML:       rendered,
		CreatedAt:  existing.CreatedAt,
		UpdatedAt:  existing.UpdatedAt,
	}, nil
}

func (s *service) DeleteSource(ctx context.Context, orgID, id valuer.UUID) error {
	return s.store.DeleteSource(ctx, orgID, id)
}

func (s *service) PreviewSource(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PreviewSourceRequest) *collectorfleettypes.PreviewSourceResponse {
	name, spec, err := collectorfleettypes.ValidateAndNormalizeSource(req.Kind, req.Name, req.Spec)
	if err != nil {
		return &collectorfleettypes.PreviewSourceResponse{Valid: false, Errors: []string{err.Error()}}
	}
	secretPath := ""
	if spec.SecretName != "" {
		if sec, err := s.store.GetSecretByName(ctx, orgID, spec.SecretName); err == nil {
			secretPath = collectorfleettypes.FormatSecretFilePath(sec.FileName)
		} else {
			if fileName, ferr := collectorfleettypes.ValidateSecretFileName(spec.SecretName); ferr != nil {
				return &collectorfleettypes.PreviewSourceResponse{Valid: false, Errors: []string{ferr.Error()}}
			} else {
				secretPath = collectorfleettypes.FormatSecretFilePath(fileName)
			}
		}
	}
	rendered, err := collectorfleettypes.BuildPrometheusYAML(name, spec, secretPath)
	if err != nil {
		return &collectorfleettypes.PreviewSourceResponse{Valid: false, Errors: []string{err.Error()}}
	}
	return &collectorfleettypes.PreviewSourceResponse{Valid: true, YAML: rendered}
}

func (s *service) GetSourceStatus(ctx context.Context, orgID, id valuer.UUID, rawWindow, rawCluster string) (*collectorfleettypes.SourceStatusResponse, error) {
	windowLabel, duration, err := collectorfleettypes.ParseStatusWindow(rawWindow)
	if err != nil {
		return nil, err
	}
	clusterFilter := strings.TrimSpace(rawCluster)
	if strings.Contains(clusterFilter, "${") {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
	}
	src, _, err := s.store.GetSource(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	now := s.now()
	resp := &collectorfleettypes.SourceStatusResponse{
		SourceID:      src.ID,
		JobName:       src.Name,
		Window:        windowLabel,
		CheckedAt:     now,
		Targets:       []collectorfleettypes.TargetScrapeStatus{},
		SampleMetrics: []collectorfleettypes.SampleMetricPoint{},
	}

	s.mu.RLock()
	q := s.querier
	s.mu.RUnlock()
	if q == nil {
		resp.Error = "metrics querier is not configured"
		return resp, nil
	}

	startMs := uint64(now.Add(-duration).UnixMilli())
	endMs := uint64(now.UnixMilli())
	selector := "job=" + strconv.Quote(src.Name)
	if clusterFilter != "" {
		selector += `,"k8s.cluster.name"=` + strconv.Quote(clusterFilter)
	}

	type targetKey struct {
		cluster  string
		instance string
	}
	targetsByKey := map[targetKey]*collectorfleettypes.TargetScrapeStatus{}
	ensureTarget := func(cluster, inst string) *collectorfleettypes.TargetScrapeStatus {
		if inst == "" {
			inst = "unknown"
		}
		k := targetKey{cluster: cluster, instance: inst}
		if t, ok := targetsByKey[k]; ok {
			return t
		}
		t := &collectorfleettypes.TargetScrapeStatus{Cluster: cluster, Instance: inst, State: collectorfleettypes.TargetStateNoData}
		targetsByKey[k] = t
		return t
	}
	clusterLabel := func(labels []*qbtypes.Label) string {
		if c := labelValue(labels, "k8s.cluster.name"); c != "" {
			return c
		}
		return labelValue(labels, "k8s_cluster_name")
	}

	var firstErr string
	if series, qerr := runPromQuery(ctx, q, orgID, startMs, endMs, "up{"+selector+"}"); qerr != nil {
		firstErr = qerr.Error()
	} else {
		for _, ts := range series {
			val, tsTime, ok := latestValidPoint(ts)
			if !ok {
				continue
			}
			t := ensureTarget(clusterLabel(ts.Labels), labelValue(ts.Labels, "instance"))
			isUp := val >= 1
			t.Up = &isUp
			if isUp {
				t.State = collectorfleettypes.TargetStateUp
			} else {
				t.State = collectorfleettypes.TargetStateDown
			}
			t.LastScrapeAt = maxTimePtr(t.LastScrapeAt, tsTime)
		}
	}

	if series, qerr := runPromQuery(ctx, q, orgID, startMs, endMs, "scrape_duration_seconds{"+selector+"}"); qerr == nil {
		for _, ts := range series {
			val, tsTime, ok := latestValidPoint(ts)
			if !ok {
				continue
			}
			t := ensureTarget(clusterLabel(ts.Labels), labelValue(ts.Labels, "instance"))
			v := val
			t.ScrapeDurationSeconds = &v
			t.LastScrapeAt = maxTimePtr(t.LastScrapeAt, tsTime)
		}
	}

	if series, qerr := runPromQuery(ctx, q, orgID, startMs, endMs, "scrape_samples_scraped{"+selector+"}"); qerr == nil {
		for _, ts := range series {
			val, tsTime, ok := latestValidPoint(ts)
			if !ok {
				continue
			}
			t := ensureTarget(clusterLabel(ts.Labels), labelValue(ts.Labels, "instance"))
			v := val
			t.SamplesScraped = &v
			t.LastScrapeAt = maxTimePtr(t.LastScrapeAt, tsTime)
		}
	}

	if series, qerr := runPromQuery(ctx, q, orgID, startMs, endMs, "{"+selector+"}"); qerr == nil {
		for _, ts := range series {
			name := labelValue(ts.Labels, "__name__")
			if name == "" || name == "up" || strings.HasPrefix(name, "scrape_") {
				continue
			}
			val, tsTime, ok := latestValidPoint(ts)
			if !ok {
				continue
			}
			c := clusterLabel(ts.Labels)
			labels := map[string]string{}
			for _, lbl := range ts.Labels {
				k := lbl.Key.Name
				if k == "__name__" || k == "job" {
					continue
				}
				if s, ok := lbl.Value.(string); ok {
					labels[k] = s
				}
			}
			if len(labels) == 0 {
				labels = nil
			}
			resp.SampleMetrics = append(resp.SampleMetrics, collectorfleettypes.SampleMetricPoint{
				Cluster:   c,
				Name:      name,
				Value:     val,
				Labels:    labels,
				Timestamp: tsTime,
			})
			if len(resp.SampleMetrics) >= maxSampleMetrics {
				break
			}
		}
	} else if firstErr == "" {
		firstErr = qerr.Error()
	}

	// Sort targets deterministically by cluster then instance.
	keys := make([]targetKey, 0, len(targetsByKey))
	for k := range targetsByKey {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].cluster != keys[j].cluster {
			return keys[i].cluster < keys[j].cluster
		}
		return keys[i].instance < keys[j].instance
	})
	for _, k := range keys {
		t := *targetsByKey[k]
		resp.Targets = append(resp.Targets, t)
		resp.TargetsTotal++
		if t.State == collectorfleettypes.TargetStateUp {
			resp.TargetsUp++
		}
	}
	resp.ReceivingData = resp.TargetsUp > 0 || len(resp.SampleMetrics) > 0
	if firstErr != "" && len(resp.Targets) == 0 && len(resp.SampleMetrics) == 0 {
		resp.Error = firstErr
	}
	return resp, nil
}

func runPromQuery(ctx context.Context, q interface {
	QueryRange(context.Context, valuer.UUID, *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error)
}, orgID valuer.UUID, startMs, endMs uint64, expr string) ([]*qbtypes.TimeSeries, error) {
	res, err := q.QueryRange(ctx, orgID, &qbtypes.QueryRangeRequest{
		SchemaVersion: "v1",
		Start:         startMs,
		End:           endMs,
		RequestType:   qbtypes.RequestTypeTimeSeries,
		NoCache:       true,
		CompositeQuery: qbtypes.CompositeQuery{
			Queries: []qbtypes.QueryEnvelope{{
				Type: qbtypes.QueryTypePromQL,
				Spec: qbtypes.PromQuery{
					Name:  "A",
					Query: expr,
					Step:  qbtypes.Step{Duration: 60 * time.Second},
				},
			}},
		},
	})
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	var out []*qbtypes.TimeSeries
	for _, r := range res.Data.Results {
		tsData, ok := r.(*qbtypes.TimeSeriesData)
		if !ok {
			continue
		}
		for _, bucket := range tsData.Aggregations {
			out = append(out, bucket.Series...)
		}
	}
	return out, nil
}

func latestValidPoint(ts *qbtypes.TimeSeries) (float64, time.Time, bool) {
	if ts == nil {
		return 0, time.Time{}, false
	}
	for i := len(ts.Values) - 1; i >= 0; i-- {
		v := ts.Values[i]
		if v == nil || math.IsNaN(v.Value) || math.IsInf(v.Value, 0) {
			continue
		}
		return v.Value, time.UnixMilli(v.Timestamp).UTC(), true
	}
	return 0, time.Time{}, false
}

func labelValue(labels []*qbtypes.Label, key string) string {
	for _, lbl := range labels {
		if lbl != nil && lbl.Key.Name == key {
			if s, ok := lbl.Value.(string); ok {
				return s
			}
		}
	}
	return ""
}

func maxTimePtr(cur *time.Time, next time.Time) *time.Time {
	if cur == nil || next.After(*cur) {
		t := next
		return &t
	}
	return cur
}

func secretMatchesRef(sec collectorfleettypes.CollectorSecret, ref string) bool {
	return sec.Name == ref || sec.FileName == ref
}

func (s *service) ListSecrets(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.GettableSecret, error) {
	secrets, err := s.store.ListSecrets(ctx, orgID)
	if err != nil {
		return nil, err
	}
	sources, _, err := s.store.ListSources(ctx, orgID)
	if err != nil {
		return nil, err
	}
	usedByID := make(map[string][]string, len(secrets))
	for _, sec := range secrets {
		seen := map[string]struct{}{}
		for _, src := range sources {
			var spec collectorfleettypes.PrometheusSourceSpec
			if err := json.Unmarshal([]byte(src.Spec), &spec); err != nil {
				continue
			}
			for _, ref := range collectorfleettypes.SourceSecretRefs(spec) {
				if secretMatchesRef(sec, ref) {
					if _, dup := seen[src.Name]; !dup {
						seen[src.Name] = struct{}{}
						usedByID[sec.ID.StringValue()] = append(usedByID[sec.ID.StringValue()], src.Name)
					}
					break
				}
			}
		}
	}
	out := make([]collectorfleettypes.GettableSecret, len(secrets))
	for i, sec := range secrets {
		refs := usedByID[sec.ID.StringValue()]
		if refs == nil {
			refs = []string{}
		}
		out[i] = collectorfleettypes.GettableSecret{
			ID:        sec.ID,
			OrgID:     sec.OrgID,
			Name:      sec.Name,
			Kind:      sec.Kind,
			FileName:  sec.FileName,
			FilePath:  collectorfleettypes.FormatSecretFilePath(sec.FileName),
			HasValue:  sec.Ciphertext != "",
			UsedBy:    refs,
			CreatedAt: sec.CreatedAt,
			UpdatedAt: sec.UpdatedAt,
		}
	}
	return out, nil
}

func (s *service) CreateSecret(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PostableSecret) (*collectorfleettypes.GettableSecret, error) {
	name, kind, fileName, err := collectorfleettypes.ValidateSecretInput(*req)
	if err != nil {
		return nil, err
	}
	ciphertext := ""
	if kind == collectorfleettypes.SecretKindUI {
		s.mu.RLock()
		c := s.cipher
		s.mu.RUnlock()
		ciphertext, err = c.Encrypt(req.Value)
		if err != nil {
			return nil, err
		}
	}
	now := s.now()
	sec := &collectorfleettypes.CollectorSecret{
		Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
		TimeAuditable: types.TimeAuditable{CreatedAt: now, UpdatedAt: now},
		OrgID:         orgID,
		Name:          name,
		Kind:          kind,
		FileName:      fileName,
		Ciphertext:    ciphertext,
	}
	if err := s.store.CreateSecret(ctx, sec); err != nil {
		return nil, err
	}
	return &collectorfleettypes.GettableSecret{
		ID:        sec.ID,
		OrgID:     sec.OrgID,
		Name:      sec.Name,
		Kind:      sec.Kind,
		FileName:  sec.FileName,
		FilePath:  collectorfleettypes.FormatSecretFilePath(sec.FileName),
		HasValue:  sec.Ciphertext != "",
		UsedBy:    []string{},
		CreatedAt: sec.CreatedAt,
		UpdatedAt: sec.UpdatedAt,
	}, nil
}

func (s *service) ReplaceSecret(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.UpdatableSecret) (*collectorfleettypes.GettableSecret, error) {
	if req.Value == "" {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "secret value is required")
	}
	sec, err := s.store.GetSecret(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	if sec.Kind != collectorfleettypes.SecretKindUI {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "only ui secrets can have their value replaced")
	}
	s.mu.RLock()
	c := s.cipher
	s.mu.RUnlock()
	ciphertext, err := c.Encrypt(req.Value)
	if err != nil {
		return nil, err
	}
	updatedAt := s.now()
	if err := s.store.UpdateSecretCiphertext(ctx, orgID, id, ciphertext, updatedAt); err != nil {
		return nil, err
	}
	return &collectorfleettypes.GettableSecret{
		ID:        sec.ID,
		OrgID:     sec.OrgID,
		Name:      sec.Name,
		Kind:      sec.Kind,
		FileName:  sec.FileName,
		FilePath:  collectorfleettypes.FormatSecretFilePath(sec.FileName),
		HasValue:  true,
		UsedBy:    []string{},
		CreatedAt: sec.CreatedAt,
		UpdatedAt: updatedAt,
	}, nil
}

func (s *service) DeleteSecret(ctx context.Context, orgID, id valuer.UUID) error {
	sec, err := s.store.GetSecret(ctx, orgID, id)
	if err != nil {
		return err
	}
	sources, _, err := s.store.ListSources(ctx, orgID)
	if err != nil {
		return err
	}
	var users []string
	for _, src := range sources {
		var spec collectorfleettypes.PrometheusSourceSpec
		if err := json.Unmarshal([]byte(src.Spec), &spec); err != nil {
			continue
		}
		for _, ref := range collectorfleettypes.SourceSecretRefs(spec) {
			if secretMatchesRef(*sec, ref) {
				users = append(users, src.Name)
				break
			}
		}
	}
	if len(users) > 0 {
		return errors.Newf(errors.TypeAlreadyExists, errors.CodeAlreadyExists, "secret %q is used by source(s): %s", sec.Name, strings.Join(users, ", "))
	}
	return s.store.DeleteSecret(ctx, orgID, id)
}

// FetchClusterSecrets authenticates by cluster bearer token and returns only
// decrypted UI secrets referenced by enabled sources attached to that cluster,
// including mTLS CA/client cert/key files.
func (s *service) FetchClusterSecrets(ctx context.Context, authHeader string) (*collectorfleettypes.ClusterSecretBundle, error) {
	cluster, err := s.AuthenticateBearerToken(ctx, authHeader)
	if err != nil {
		return nil, err
	}
	sources, err := s.store.ListEnabledSourcesForCluster(ctx, cluster.ID)
	if err != nil {
		return nil, err
	}
	needed := map[string]struct{}{}
	for _, src := range sources {
		var spec collectorfleettypes.PrometheusSourceSpec
		if err := json.Unmarshal([]byte(src.Spec), &spec); err != nil {
			continue
		}
		for _, ref := range collectorfleettypes.SourceSecretRefs(spec) {
			needed[ref] = struct{}{}
		}
	}
	bundle := &collectorfleettypes.ClusterSecretBundle{Secrets: map[string]string{}}
	if len(needed) == 0 {
		return bundle, nil
	}
	orgSecrets, err := s.store.ListSecrets(ctx, cluster.OrgID)
	if err != nil {
		return nil, err
	}
	s.mu.RLock()
	c := s.cipher
	s.mu.RUnlock()
	for _, sec := range orgSecrets {
		if sec.Kind != collectorfleettypes.SecretKindUI || sec.Ciphertext == "" {
			continue
		}
		matched := false
		for ref := range needed {
			if secretMatchesRef(sec, ref) {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		plaintext, err := c.Decrypt(sec.Ciphertext)
		if err != nil {
			return nil, err
		}
		bundle.Secrets[sec.FileName] = plaintext
	}
	return bundle, nil
}

func (s *service) buildSourceView(src collectorfleettypes.CollectorSource, clusterIDs []string, secretFiles map[string]string) (collectorfleettypes.GettableSource, error) {
	var spec collectorfleettypes.PrometheusSourceSpec
	if err := json.Unmarshal([]byte(src.Spec), &spec); err != nil {
		return collectorfleettypes.GettableSource{}, errors.WrapInternalf(err, errors.CodeInternal, "failed to decode source spec for %q", src.Name)
	}
	secretPath := ""
	if spec.SecretName != "" {
		secretPath = secretFiles[spec.SecretName]
	}
	rendered, _ := collectorfleettypes.BuildPrometheusYAML(src.Name, spec, secretPath)
	if clusterIDs == nil {
		clusterIDs = []string{}
	}
	return collectorfleettypes.GettableSource{
		ID:         src.ID,
		OrgID:      src.OrgID,
		Kind:       src.Kind,
		Name:       src.Name,
		Enabled:    src.Enabled,
		Spec:       spec,
		ClusterIDs: clusterIDs,
		YAML:       rendered,
		CreatedAt:  src.CreatedAt,
		UpdatedAt:  src.UpdatedAt,
	}, nil
}

func (s *service) resolveSourceSecret(ctx context.Context, orgID valuer.UUID, spec collectorfleettypes.PrometheusSourceSpec) (string, error) {
	if spec.SecretName == "" {
		return "", nil
	}
	sec, err := s.store.GetSecretByName(ctx, orgID, spec.SecretName)
	if err != nil {
		return "", err
	}
	return collectorfleettypes.FormatSecretFilePath(sec.FileName), nil
}

func (s *service) secretFileMap(ctx context.Context, orgID valuer.UUID) (map[string]string, error) {
	secrets, err := s.store.ListSecrets(ctx, orgID)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(secrets))
	for _, sec := range secrets {
		out[sec.Name] = collectorfleettypes.FormatSecretFilePath(sec.FileName)
	}
	return out, nil
}

func (s *service) validateClusterIDs(ctx context.Context, orgID valuer.UUID, rawIDs []string) ([]valuer.UUID, error) {
	seen := map[string]struct{}{}
	out := make([]valuer.UUID, 0, len(rawIDs))
	for _, raw := range rawIDs {
		id, err := valuer.NewUUID(strings.TrimSpace(raw))
		if err != nil {
			return nil, err
		}
		if _, dup := seen[id.StringValue()]; dup {
			continue
		}
		if _, err := s.store.GetCluster(ctx, orgID, id); err != nil {
			return nil, err
		}
		seen[id.StringValue()] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}
