package middleware

import (
	"net/http"

	"github.com/PureTeamLead/parkly/internal/infrastructure/token"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

const accessCookieName = "parkly_access"

func JWTAuth(signingKey []byte, logger *zap.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			cookie, err := c.Cookie(accessCookieName)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "missing access token"))
			}

			var claims *token.UserClaims
			claims, err = token.ValidateAccessToken(cookie.Value, signingKey)
			if err != nil {
				logger.Warn("invalid JWT token", zap.Error(err))
				return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(err, "invalid or expired token"))
			}

			ctx := utils.WithUserID(c.Request().Context(), claims.UserID)
			ctx = utils.WithUserRole(ctx, claims.Role)
			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	}
}
