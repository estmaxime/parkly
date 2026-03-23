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

type CookieSettings struct {
	Secure bool
	Domain string
	Path   string
}

func setAuthCookies(c echo.Context, tokens *application.TokenPair, accessDuration, refreshDuration time.Duration, settings CookieSettings) {
	c.SetCookie(&http.Cookie{
		Name:     accessCookieName,
		Value:    tokens.AccessToken,
		Path:     settings.Path,
		Domain:   settings.Domain,
		MaxAge:   int(accessDuration.Seconds()),
		HttpOnly: true,
		Secure:   settings.Secure,
		SameSite: http.SameSiteLaxMode,
	})

	c.SetCookie(&http.Cookie{
		Name:     refreshCookieName,
		Value:    tokens.RefreshToken,
		Path:     settings.Path,
		Domain:   settings.Domain,
		MaxAge:   int(refreshDuration.Seconds()),
		HttpOnly: true,
		Secure:   settings.Secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearAuthCookies(c echo.Context, settings CookieSettings) {
	c.SetCookie(&http.Cookie{
		Name:     accessCookieName,
		Value:    "",
		Path:     settings.Path,
		Domain:   settings.Domain,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   settings.Secure,
		SameSite: http.SameSiteLaxMode,
	})

	c.SetCookie(&http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     settings.Path,
		Domain:   settings.Domain,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   settings.Secure,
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
