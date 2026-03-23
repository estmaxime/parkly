package handlers

import (
	"net/http"
	"time"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/labstack/echo/v4"
)

const (
	accessCookieName  = "parkly_access"
	refreshCookieName = "parkly_refresh"
)

type JWTConfig struct {
	SigningKey           string        `yaml:"signing_key"            env:"SIGNING_KEY"          validate:"required"`
	AccessTokenDuration  time.Duration `yaml:"access_token_duration"  env:"JWT_ACCESS_DURATION"  env-default:"15m"  validate:"required,min=0"`
	RefreshTokenDuration time.Duration `yaml:"refresh_token_duration" env:"JWT_REFRESH_DURATION" env-default:"168h" validate:"required,min=0"`
}

type CookieConfig struct {
	Secure bool   `yaml:"secure" env:"COOKIE_SECURE" env-default:"false"`
	Domain string `yaml:"domain" env:"COOKIE_DOMAIN" env-default:""`
	Path   string `yaml:"path"   env:"COOKIE_PATH"   env-default:"/api"`
}

func setAuthCookies(c echo.Context, tokens *application.TokenPair, accessDuration, refreshDuration time.Duration, cfg *CookieConfig) {
	c.SetCookie(&http.Cookie{
		Name:     accessCookieName,
		Value:    tokens.AccessToken,
		Path:     cfg.Path,
		Domain:   cfg.Domain,
		MaxAge:   int(accessDuration.Seconds()),
		HttpOnly: true,
		Secure:   cfg.Secure,
		SameSite: http.SameSiteLaxMode,
	})

	c.SetCookie(&http.Cookie{
		Name:     refreshCookieName,
		Value:    tokens.RefreshToken,
		Path:     cfg.Path,
		Domain:   cfg.Domain,
		MaxAge:   int(refreshDuration.Seconds()),
		HttpOnly: true,
		Secure:   cfg.Secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearAuthCookies(c echo.Context, cfg *CookieConfig) {
	c.SetCookie(&http.Cookie{
		Name:     accessCookieName,
		Value:    "",
		Path:     cfg.Path,
		Domain:   cfg.Domain,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   cfg.Secure,
		SameSite: http.SameSiteLaxMode,
	})

	c.SetCookie(&http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     cfg.Path,
		Domain:   cfg.Domain,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   cfg.Secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func getRefreshTokenFromCookie(c echo.Context) (string, error) {
	cookie, err := c.Cookie(refreshCookieName)
	if err != nil {
		return "", err
	}
	return cookie.Value, nil
}
