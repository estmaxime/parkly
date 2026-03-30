package middleware

import (
	"net/http"
	"strings"

	"github.com/PureTeamLead/parkly/internal/infrastructure/token"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func JWTAuth(signingKey []byte, logger *zap.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get(echo.HeaderAuthorization)
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "missing authorization header"))
			}

			const bearerPrefix = "Bearer "
			if !strings.HasPrefix(authHeader, bearerPrefix) {
				return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "invalid authorization scheme"))
			}

			accessToken := strings.TrimSpace(strings.TrimPrefix(authHeader, bearerPrefix))
			if accessToken == "" {
				return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "missing access token"))
			}

			claims, err := token.ValidateAccessToken(accessToken, signingKey)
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
