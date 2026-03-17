package middleware

import (
	"github.com/PureTeamLead/parkly/internal/infrastructure/token"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/golang-jwt/jwt/v4"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"net/http"
)

func CheckJWT(next echo.HandlerFunc, jwtCookieName string, signingKey string, logger *zap.Logger) echo.HandlerFunc {
	return func(e echo.Context) error {
		authCookie, err := e.Cookie(jwtCookieName)
		if err != nil {
			logger.Error("Couldn't get authentication cookie", zap.Error(err))
			resp := response.NewErrorResponse(err, "Failed to get needed cookie")
			return e.JSON(http.StatusInternalServerError, resp)
		}

		var retrievedToken *jwt.Token
		retrievedToken, err = token.ValidateJWT(authCookie.Value, signingKey)
		if err != nil {
			logger.Error("Wrong JWT token", zap.Error(err))
			return e.Redirect(http.StatusUnauthorized, "/user/login")
		}

		logger.Info("User got access to protected route", zap.String("user_id", retrievedToken.Claims.(jwt.MapClaims)["user_id"].(string)))
		return next(e)
	}
}
