package middleware

import (
	"fmt"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/PureTeamLead/parkly/pkg/logger"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"net/http"
)

func RequireRole(role string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userRole, exists := utils.GetUserRole(c.Request().Context())
			if !exists || userRole != role {
				l, ok := logger.FromCtx(c.Request().Context())
				if ok {
					l.Info("authorization failed: insufficient permissions",
						zap.String("required_role", role),
						zap.String("user_role", userRole),
						zap.String("path", c.Path()),
						zap.String("method", c.Request().Method))
				}

				return c.JSON(http.StatusForbidden, response.NewErrorResponse(fmt.Errorf("insufficient permissions"),
					"user role has insufficient permissions to access this resource"))
			}
			return next(c)
		}
	}
}
