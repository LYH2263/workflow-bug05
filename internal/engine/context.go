package engine

import "context"

// detach returns ctx unchanged; helper for pipeline boundaries.
func detach(ctx context.Context) context.Context {
	return ctx
}
