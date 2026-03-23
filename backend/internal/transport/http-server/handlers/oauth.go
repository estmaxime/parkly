package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	OAuthStateCookieName = "oauth_state"

	OAuthUserInfoURL = "https://www.googleapis.com/oauth2/v2/userinfo"
)

type OAuthHandlerConfig struct {
	ClientID             string
	ClientSecret         string
	RedirectURL          string
	CookieSettings       CookieSettings
	AccessTokenDuration  time.Duration
	RefreshTokenDuration time.Duration
}

type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
}

type OAuthHandler struct {
	oauthConfig *oauth2.Config
	userService UserService
	l           *zap.Logger
	cfg         *OAuthHandlerConfig
}

func NewOAuthHandler(userService UserService, l *zap.Logger, cfg *OAuthHandlerConfig) *OAuthHandler {
	oauthConfig := &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}

	return &OAuthHandler{
		oauthConfig: oauthConfig,
		userService: userService,
		l:           l,
		cfg:         cfg,
	}
}

func (h *OAuthHandler) GoogleLogin(c echo.Context) error {
	state, err := generateState()
	if err != nil {
		h.l.Error("failed to generate OAuth state", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	c.SetCookie(&http.Cookie{
		Name:     OAuthStateCookieName,
		Value:    state,
		Path:     "/api/auth",
		MaxAge:   300,
		HttpOnly: true,
		Secure:   h.cfg.CookieSettings.Secure,
		SameSite: http.SameSiteLaxMode,
	})

	url := h.oauthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
	return c.Redirect(http.StatusTemporaryRedirect, url)
}

func (h *OAuthHandler) GoogleCallback(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GoogleCallback")

	stateCookie, err := c.Cookie("oauth_state")
	if err != nil || stateCookie.Value != c.QueryParam("state") {
		logging.Warn("OAuth state mismatch")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid OAuth state"})
	}

	c.SetCookie(&http.Cookie{
		Name:   OAuthStateCookieName,
		Value:  "",
		Path:   "/api/auth",
		MaxAge: -1,
	})

	code := c.QueryParam("code")
	if code == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "missing authorization code"})
	}

	googleToken, err := h.oauthConfig.Exchange(context.Background(), code)
	if err != nil {
		logging.Error("failed to exchange OAuth code", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "OAuth exchange failed"})
	}

	userInfo, err := h.getGoogleUserInfo(googleToken)
	if err != nil {
		logging.Error("failed to get Google user info", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to get user info from Google"})
	}

	if !userInfo.VerifiedEmail {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Google email not verified"})
	}

	tokens, err := h.userService.LoginOrCreateOAuthUser(
		c.Request().Context(),
		"google",
		userInfo.ID,
		userInfo.Email,
		userInfo.GivenName,
		userInfo.FamilyName,
	)
	if err != nil {
		logging.Error("failed to process OAuth user", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to process login"})
	}

	setAuthCookies(c, tokens, h.cfg.AccessTokenDuration, h.cfg.RefreshTokenDuration, h.cfg.CookieSettings)

	logging.Info("OAuth login successful", zap.String("email", userInfo.Email))
	return c.JSON(http.StatusOK, map[string]string{
		"message": "logged in successfully via Google",
		"email":   userInfo.Email,
	})
}

func (h *OAuthHandler) getGoogleUserInfo(token *oauth2.Token) (*GoogleUserInfo, error) {
	const op = "handlers.(OAuthHandler).getGoogleUserInfo"
	client := h.oauthConfig.Client(context.Background(), token)
	resp, err := client.Get(OAuthUserInfoURL)
	if err != nil {
		return nil, fmt.Errorf("%s: request: %w", op, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: read body: %w", op, err)
	}

	var userInfo GoogleUserInfo
	if err = json.Unmarshal(body, &userInfo); err != nil {
		return nil, fmt.Errorf("%s: unmarshal: %w", op, err)
	}

	return &userInfo, nil
}

func generateState() (string, error) {
	b := make([]byte, 16)
	// No error handling here needed
	_, _ = rand.Read(b)
	return hex.EncodeToString(b), nil
}
