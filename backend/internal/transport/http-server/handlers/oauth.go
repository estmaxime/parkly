package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"io"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// TODO: save states somewhere

const (
	oAuthUserInfoURL = "https://www.googleapis.com/oauth2/v2/userinfo"

	// State cookie
	oAuthStateCookieName = "oauth_state"
	oAuthStateCookieAge  = 300 // 5 minutes
	oAuthStateCookiePath = "/api/oauth/google"

	// Default config values
	defaultAccessTokenDuration  = time.Hour           // 1 hour
	defaultRefreshTokenDuration = 16 * 24 * time.Hour // 2 weeks
)

type OAuthHandlerConfig struct {
	ClientID             string        `yaml:"client_id" env:"GOOGLE_CLIENT_ID" validate:"required"`
	ClientSecret         string        `env:"GOOGLE_CLIENT_SECRET" validate:"required"`
	RedirectURL          string        `yaml:"redirect_url" env:"GOOGLE_REDIRECT_URL" env-default:"http://localhost:8080/api/oauth/google/callback" validate:"url"`
	AccessTokenDuration  time.Duration `yaml:"access_token_duration" env-default:"15m" validate:"gt=0"`
	RefreshTokenDuration time.Duration `yaml:"refresh_token_duration" env-default:"168h" validate:"gt=0"`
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
	oauthConfig  *oauth2.Config
	userService  UserService
	l            *zap.Logger
	cfg          *OAuthHandlerConfig
	cookieConfig *CookieConfig
}

func NewOAuthHandler(userService UserService, l *zap.Logger, cfg *OAuthHandlerConfig, cookieConfig *CookieConfig) *OAuthHandler {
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

	if cfg.RefreshTokenDuration == 0 {
		cfg.RefreshTokenDuration = defaultRefreshTokenDuration
	}
	if cfg.AccessTokenDuration == 0 {
		cfg.AccessTokenDuration = defaultAccessTokenDuration
	}

	return &OAuthHandler{
		oauthConfig:  oauthConfig,
		userService:  userService,
		l:            l,
		cfg:          cfg,
		cookieConfig: cookieConfig,
	}
}

// GoogleLogin godoc
//
//	@Summary		Google OAuth login
//	@Description	Starts Google OAuth flow and redirects to Google's consent screen.
//	@Tags			OAuth
//	@Produce		plain
//	@Success		307	{string}	string						"Temporary Redirect"
//	@Failure		500	{object}	response.OAuthErrorResponse	"Internal server error"
//	@Router			/oauth/google [get]
func (h *OAuthHandler) GoogleLogin(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GoogleLogin")
	state, err := generateState()
	if err != nil {
		logging.Error("failed to generate OAuth state", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, response.NewOAuthErrorResponse("internal server error"))
	}

	c.SetCookie(&http.Cookie{
		Name:     oAuthStateCookieName,
		Value:    state,
		Path:     oAuthStateCookiePath,
		MaxAge:   oAuthStateCookieAge,
		HttpOnly: true,
		Secure:   h.cookieConfig.Secure,
		SameSite: http.SameSiteLaxMode,
	})

	url := h.oauthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
	return c.Redirect(http.StatusTemporaryRedirect, url)
}

// GoogleCallback godoc
//
//	@Summary		Google OAuth callback
//	@Description	Finishes Google OAuth flow, issues Parkly auth cookies.
//	@Tags			OAuth
//	@Produce		json
//	@Param			state	query		string							true	"OAuth state"
//	@Param			code	query		string							true	"Google authorization code"
//	@Success		200		{object}	response.OAuthCallbackResponse	"Logged in via Google"
//	@Failure		400		{object}	response.OAuthErrorResponse		"Bad request"
//	@Failure		500		{object}	response.OAuthErrorResponse		"Internal server error"
//	@Router			/oauth/google/callback [get]
func (h *OAuthHandler) GoogleCallback(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GoogleCallback")

	stateCookie, err := c.Cookie("oauth_state")
	if err != nil || stateCookie.Value != c.QueryParam("state") {
		logging.Warn("OAuth state mismatch")
		return c.JSON(http.StatusBadRequest, response.NewOAuthErrorResponse("invalid OAuth state"))
	}

	// Clearing cookie to prevent reuse
	c.SetCookie(&http.Cookie{
		Name:   oAuthStateCookieName,
		Value:  "",
		Path:   oAuthStateCookiePath,
		MaxAge: -1,
	})

	code := c.QueryParam("code")
	if code == "" {
		logging.Debug("missing authorization code in callback")
		return c.JSON(http.StatusBadRequest, response.NewOAuthErrorResponse("missing authorization code"))
	}

	googleToken, err := h.oauthConfig.Exchange(context.Background(), code)
	if err != nil {
		logging.Error("failed to exchange OAuth code", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, response.NewOAuthErrorResponse("OAuth exchange failed"))
	}

	userInfo, err := h.getGoogleUserInfo(googleToken)
	if err != nil {
		logging.Error("failed to get Google user info", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, response.NewOAuthErrorResponse("failed to get user info from Google"))
	}

	if !userInfo.VerifiedEmail {
		logging.Debug("Google email not verified", zap.String("email", userInfo.Email))
		return c.JSON(http.StatusBadRequest, response.NewOAuthErrorResponse("Google email not verified"))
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
		return c.JSON(http.StatusInternalServerError, response.NewOAuthErrorResponse("failed to process login"))
	}

	setAuthCookies(c, tokens, h.cfg.AccessTokenDuration, h.cfg.RefreshTokenDuration, h.cookieConfig)

	logging.Info("OAuth login successful", zap.String("email", userInfo.Email))
	return c.JSON(http.StatusOK, response.NewOAuthCallbackResponse("logged in successfully via Google", userInfo.Email))
}

func (h *OAuthHandler) getGoogleUserInfo(token *oauth2.Token) (*GoogleUserInfo, error) {
	const op = "handlers.(OAuthHandler).getGoogleUserInfo"
	client := h.oauthConfig.Client(context.Background(), token)
	resp, err := client.Get(oAuthUserInfoURL)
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
