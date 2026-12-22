// Package draftcontext distinguishes standalone UC14 submissions from
// path-based edits on the same model port without changing the wire contract.
package draftcontext

import "context"

type standalone struct{}

func WithSubmission(ctx context.Context) context.Context {
	return context.WithValue(ctx, standalone{}, true)
}

func IsSubmission(ctx context.Context) bool {
	return ctx.Value(standalone{}) == true
}
