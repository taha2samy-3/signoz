package sqlstore

import "context"

type sensitiveQueryKey struct{}

// NewContextWithSensitiveQuery keeps the values of queries that run with this context out of the logs.
func NewContextWithSensitiveQuery(ctx context.Context) context.Context {
	return context.WithValue(ctx, sensitiveQueryKey{}, true)
}

func IsSensitiveQuery(ctx context.Context) bool {
	sensitive, _ := ctx.Value(sensitiveQueryKey{}).(bool)
	return sensitive
}
