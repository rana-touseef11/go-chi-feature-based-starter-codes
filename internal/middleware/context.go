package middleware

import (
	"context"

	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/security"
)

type ContextKey string

const (
	BodyKey ContextKey = "body"
	UserKey ContextKey = "jwt_claims"
)

func GetBodyFromCTX[T any](ctx context.Context) (*T, bool) {
	u, ok := ctx.Value(BodyKey).(T)
	return &u, ok
}

func GetClaimsFromCTX(ctx context.Context) (*security.CustomClaims, bool) {
	claims, ok := ctx.Value(UserKey).(*security.CustomClaims)
	return claims, ok
}
