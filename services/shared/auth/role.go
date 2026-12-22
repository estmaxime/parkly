package auth

import (
	"context"
	"net/http"
	"slices"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/httpserver/httperror"
	"github.com/estmaxime/parkly/services/shared/logger"
)

// Role is the role carried in an access token. The user service assigns it;
// every other service only compares it.
type Role string

const (
	// RoleAdmin manages users and every listing.
	RoleAdmin Role = "admin"
	// RoleOwner lists parking spots.
	RoleOwner Role = "parking_owner"
	// RoleUser books parking spots.
	RoleUser Role = "normal_user"
)

// String returns the role as it appears in the token.
func (r Role) String() string {
	return string(r)
}

type contextKey int

const (
	userIDKey contextKey = iota
	roleKey
)

// WithUserID returns a copy of ctx that carries the signed-in user's ID.
func WithUserID(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

// UserIDFromContext returns the signed-in user's ID, which JWTAuth stores.
func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	userID, ok := ctx.Value(userIDKey).(uuid.UUID)

	return userID, ok
}

// WithRole returns a copy of ctx that carries the signed-in user's role.
func WithRole(ctx context.Context, role Role) context.Context {
	return context.WithValue(ctx, roleKey, role)
}

// RoleFromContext returns the signed-in user's role, which JWTAuth stores.
func RoleFromContext(ctx context.Context) (Role, bool) {
	role, ok := ctx.Value(roleKey).(Role)

	return role, ok
}

// RequireRole lets a request through only when the signed-in user has one of
// the given roles, and answers 403 otherwise. Put it after JWTAuth.
func RequireRole(roles ...Role) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := c.Request().Context()

			role, ok := RoleFromContext(ctx)
			if ok && slices.Contains(roles, role) {
				return next(c)
			}

			if l, found := logger.FromCtx(ctx); found {
				l.Info("authorization failed: insufficient role",
					zap.Stringers("required_roles", roles),
					zap.String("user_role", role.String()),
					zap.String("path", c.Path()),
					zap.String("method", c.Request().Method))
			}

			return httperror.Write(c, http.StatusForbidden, "Your role does not allow this action.")
		}
	}
}
