package handler

//go:generate go run go.uber.org/mock/mockgen -source=oauth.go -destination=mocks/oauth.go -package=mocks

import (
	"context"
	"fmt"
	"net/http"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/pkg/oauth"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"google.golang.org/api/idtoken"
)

type GoogleIDTokenValidator interface {
	Validate(ctx context.Context, idToken string, audience string) (*idtoken.Payload, error)
}

type googleIDTokenValidatorFunc func(ctx context.Context, idToken string, audience string) (*idtoken.Payload, error)

func (f googleIDTokenValidatorFunc) Validate(ctx context.Context, idToken string, audience string) (*idtoken.Payload, error) {
	return f(ctx, idToken, audience)
}

type OAuthHandler struct {
	userService UserService
	l           *zap.Logger
	cfg         *oauth.GoogleOAuthConfig
	validator   GoogleIDTokenValidator
}

func NewOAuthHandler(userService UserService, l *zap.Logger, cfg *oauth.GoogleOAuthConfig) *OAuthHandler {
	return NewOAuthHandlerWithValidator(userService, l, cfg, nil)
}

func NewOAuthHandlerWithValidator(userService UserService, l *zap.Logger, cfg *oauth.GoogleOAuthConfig, validator GoogleIDTokenValidator) *OAuthHandler {
	if validator == nil {
		validator = googleIDTokenValidatorFunc(idtoken.Validate)
	}

	return &OAuthHandler{
		userService: userService,
		l:           l,
		cfg:         cfg,
		validator:   validator,
	}
}

// GoogleLogin godoc
//
//	@Summary		Google OAuth login
//	@Description	Validates Google ID token and logs in (or creates) a user.
//	@Tags			OAuth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		request.OAuthLogin		true	"Google OAuth payload"
//	@Success		200		{object}	response.Response		"OAuth login success"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401		{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/oauth/google [post]
func (h *OAuthHandler) GoogleLogin(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GoogleLogin")

	var req request.OAuthLogin
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body for Google OAuth login")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}

	if req.IDToken == "" || req.DeviceID == "" {
		return badRequest(c, logging, fmt.Errorf("id_token and device_id are required"), "missing id_token or device_id for Google OAuth login")
	}

	payload, err := h.validator.Validate(c.Request().Context(), req.IDToken, h.cfg.ClientID)
	if err != nil {
		logging.Info("invalid Google token", zap.Error(err))
		return handleError(c, errs.ErrUnauthenticated("invalid Google ID token"), logging)
	}

	email, _ := payload.Claims["email"].(string)
	emailVerified, _ := payload.Claims["email_verified"].(bool)
	googleID := payload.Subject
	givenName, _ := payload.Claims["given_name"].(string)
	familyName, _ := payload.Claims["family_name"].(string)

	if email == "" || googleID == "" {
		logging.Warn("google token payload missing required claims")
		return handleError(c, errs.ErrUnauthenticated("Google token payload is invalid"), logging)
	}

	if !emailVerified {
		logging.Warn("google email is not verified", zap.String("email", email))
		return c.JSON(http.StatusBadRequest, response.NewErrorResponse(nil, "Google email not verified"))
	}

	authResult, err := h.userService.LoginOrCreateOAuthUser(
		c.Request().Context(),
		"google",
		googleID,
		email,
		givenName,
		familyName,
		req.DeviceID,
	)
	if err != nil {
		return handleError(c, err, logging)
	}

	loginResp := response.LoginResponse{
		AccessToken:  authResult.TokenPair.AccessToken,
		RefreshToken: authResult.TokenPair.RefreshToken,
		UserID:       authResult.UserID.String(),
		Role:         authResult.Role,
	}

	logging.Info("oauth login succeeded", zap.String("user_id", loginResp.UserID), zap.String("email", email))
	return c.JSON(http.StatusOK, response.NewOkResponse("logged in successfully via Google OAuth", loginResp))
}
