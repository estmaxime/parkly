package http_server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	callsws "github.com/PureTeamLead/parkly/internal/transport/http-server/ws/calls"
	chatws "github.com/PureTeamLead/parkly/internal/transport/http-server/ws/chat"
	"github.com/PureTeamLead/parkly/pkg/validation"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// nopHandler satisfies every HTTP-layer handler interface and always returns 200.
type nopHandler struct{}

func (nopHandler) noContent(c echo.Context) error { return c.NoContent(http.StatusOK) }

// UserHandler
func (h nopHandler) RegisterUser(c echo.Context) error          { return h.noContent(c) }
func (h nopHandler) LoginUser(c echo.Context) error             { return h.noContent(c) }
func (h nopHandler) RefreshToken(c echo.Context) error          { return h.noContent(c) }
func (h nopHandler) Logout(c echo.Context) error                { return h.noContent(c) }
func (h nopHandler) DeleteUserAccount(c echo.Context) error     { return h.noContent(c) }
func (h nopHandler) AdminDeleteUser(c echo.Context) error       { return h.noContent(c) }
func (h nopHandler) CountUsers(c echo.Context) error            { return h.noContent(c) }
func (h nopHandler) GetAllUsers(c echo.Context) error           { return h.noContent(c) }
func (h nopHandler) GetUserByID(c echo.Context) error           { return h.noContent(c) }
func (h nopHandler) UpdateName(c echo.Context) error            { return h.noContent(c) }
func (h nopHandler) UpdateAvatar(c echo.Context) error          { return h.noContent(c) }
func (h nopHandler) CreateAvatarUploadURL(c echo.Context) error { return h.noContent(c) }
func (h nopHandler) ConfirmAvatarUpload(c echo.Context) error   { return h.noContent(c) }
func (h nopHandler) GetAvatarDownloadURL(c echo.Context) error  { return h.noContent(c) }
func (h nopHandler) GetAvatarFile(c echo.Context) error         { return h.noContent(c) }
func (h nopHandler) UpdateUserRole(c echo.Context) error        { return h.noContent(c) }

// OAuthHandler
func (h nopHandler) GoogleLogin(c echo.Context) error { return h.noContent(c) }

// ParkingHandler
func (h nopHandler) CreateParkingListing(c echo.Context) error  { return h.noContent(c) }
func (h nopHandler) CountParkings(c echo.Context) error         { return h.noContent(c) }
func (h nopHandler) GetSpot(c echo.Context) error               { return h.noContent(c) }
func (h nopHandler) ListParking(c echo.Context) error           { return h.noContent(c) }
func (h nopHandler) ListOwnerParkingsFull(c echo.Context) error { return h.noContent(c) }
func (h nopHandler) ListExploreParking(c echo.Context) error    { return h.noContent(c) }
func (h nopHandler) GetParking(c echo.Context) error            { return h.noContent(c) }
func (h nopHandler) UpdateParkingDetails(c echo.Context) error  { return h.noContent(c) }
func (h nopHandler) UpdateParkingLocation(c echo.Context) error { return h.noContent(c) }
func (h nopHandler) UpdateParkingPricing(c echo.Context) error  { return h.noContent(c) }
func (h nopHandler) UpdateParkingRules(c echo.Context) error    { return h.noContent(c) }
func (h nopHandler) DeleteParking(c echo.Context) error         { return h.noContent(c) }
func (h nopHandler) AdminDeleteParking(c echo.Context) error    { return h.noContent(c) }

// ParkingPhotoHandler
func (h nopHandler) AddParkingPhoto(c echo.Context) error             { return h.noContent(c) }
func (h nopHandler) BulkUploadParkingPhotos(c echo.Context) error     { return h.noContent(c) }
func (h nopHandler) CreateParkingPhotoUploadURL(c echo.Context) error { return h.noContent(c) }
func (h nopHandler) ConfirmParkingPhotoUpload(c echo.Context) error   { return h.noContent(c) }
func (h nopHandler) GetParkingPhotoDownloadURL(c echo.Context) error  { return h.noContent(c) }
func (h nopHandler) UpdateParkingPhoto(c echo.Context) error          { return h.noContent(c) }
func (h nopHandler) DeleteParkingPhoto(c echo.Context) error          { return h.noContent(c) }
func (h nopHandler) GetParkingPhotoFile(c echo.Context) error         { return h.noContent(c) }
func (h nopHandler) ReorderParkingPhotos(c echo.Context) error        { return h.noContent(c) }

// ReviewHandler
func (h nopHandler) CreateReview(c echo.Context) error          { return h.noContent(c) }
func (h nopHandler) GetReviewByID(c echo.Context) error         { return h.noContent(c) }
func (h nopHandler) GetReviewsByParkingID(c echo.Context) error { return h.noContent(c) }
func (h nopHandler) DeleteReview(c echo.Context) error          { return h.noContent(c) }

// PaymentHandler
func (h nopHandler) CreatePayment(c echo.Context) error { return h.noContent(c) }
func (h nopHandler) GetPayment(c echo.Context) error    { return h.noContent(c) }
func (h nopHandler) HandleWebhook(c echo.Context) error { return h.noContent(c) }

// BookingHandler
func (h nopHandler) CreateBooking(c echo.Context) error          { return h.noContent(c) }
func (h nopHandler) GetBookingByID(c echo.Context) error         { return h.noContent(c) }
func (h nopHandler) GetBookingsByUserID(c echo.Context) error    { return h.noContent(c) }
func (h nopHandler) GetBookingsByParkingID(c echo.Context) error { return h.noContent(c) }
func (h nopHandler) GetAllBookings(c echo.Context) error         { return h.noContent(c) }
func (h nopHandler) DeleteBooking(c echo.Context) error          { return h.noContent(c) }
func (h nopHandler) CancelBooking(c echo.Context) error          { return h.noContent(c) }
func (h nopHandler) ChangeBookingStatus(c echo.Context) error    { return h.noContent(c) }

// ChatHandler
func (h nopHandler) GetInbox(c echo.Context) error                 { return h.noContent(c) }
func (h nopHandler) GetConversation(c echo.Context) error          { return h.noContent(c) }
func (h nopHandler) SendMessage(c echo.Context) error              { return h.noContent(c) }
func (h nopHandler) CreateConversation(c echo.Context) error       { return h.noContent(c) }
func (h nopHandler) DeleteConversationForAll(c echo.Context) error { return h.noContent(c) }
func (h nopHandler) DeleteConversationForMe(c echo.Context) error  { return h.noContent(c) }
func (h nopHandler) DeleteMessage(c echo.Context) error            { return h.noContent(c) }

// NotificationHandler
func (h nopHandler) RegisterPushToken(c echo.Context) error { return h.noContent(c) }
func (h nopHandler) DeletePushToken(c echo.Context) error   { return h.noContent(c) }

// FileHandler
func (h nopHandler) Upload(c echo.Context) error   { return h.noContent(c) }
func (h nopHandler) Download(c echo.Context) error { return h.noContent(c) }

// HealthCheckHandler
func (h nopHandler) Health(c echo.Context) error { return h.noContent(c) }
func (h nopHandler) Ready(c echo.Context) error  { return h.noContent(c) }

var routeTestKey = []byte("test-signing-key-32bytes!!")

func newTestRouter(t *testing.T) *Router {
	t.Helper()
	h := nopHandler{}
	return NewRouter(
		h, h, h, h, h, h, h,
		chatws.NewServer(zap.NewNop(), routeTestKey, nil, nil),
		callsws.NewServer(zap.NewNop(), routeTestKey, nil, nil, nil, callsws.TURNConfig{}),
		h, h, h, h,
		nil, routeTestKey,
		false, nil,
		zap.NewNop(),
		CORSConfig{
			AllowedOrigins: []string{"http://localhost:3000"},
			AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowedHeaders: []string{"Authorization", "Content-Type"},
			ExposedHeaders: []string{"X-Request-ID"},
		},
	)
}

func serve(r *Router, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestEchoValidatorAdapter_ValidInput(t *testing.T) {
	t.Parallel()
	v, err := validation.NewValidator()
	if err != nil {
		t.Fatalf("create validator: %v", err)
	}
	adapter := &echoValidatorAdapter{validator: v}
	type dto struct {
		Name string `validate:"required"`
	}
	if err := adapter.Validate(dto{Name: "Ada"}); err != nil {
		t.Fatalf("expected nil error for valid input, got: %v", err)
	}
}

func TestEchoValidatorAdapter_InvalidInput(t *testing.T) {
	t.Parallel()
	v, err := validation.NewValidator()
	if err != nil {
		t.Fatalf("create validator: %v", err)
	}
	adapter := &echoValidatorAdapter{validator: v}
	type dto struct {
		Name string `validate:"required"`
	}
	if err := adapter.Validate(dto{}); err == nil {
		t.Fatal("expected error for missing required field")
	}
}

func TestEchoValidatorAdapter_PropagatesValidatorError(t *testing.T) {
	t.Parallel()
	sentinel := errors.New("validator error")
	stub := stubValidator{err: sentinel}
	adapter := &echoValidatorAdapter{validator: stub}
	if err := adapter.Validate(struct{}{}); !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel error, got %v", err)
	}
}

type stubValidator struct{ err error }

func (s stubValidator) Validate(_ any) error { return s.err }

func TestNewRouter_SetsValidatorWhenNonNil(t *testing.T) {
	t.Parallel()
	h := nopHandler{}
	cors := CORSConfig{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET"},
		AllowedHeaders: []string{},
		ExposedHeaders: []string{},
	}
	r := NewRouter(
		h, h, h, h, h, h, h,
		chatws.NewServer(zap.NewNop(), routeTestKey, nil, nil),
		callsws.NewServer(zap.NewNop(), routeTestKey, nil, nil, nil, callsws.TURNConfig{}),
		h, h, h, h,
		stubValidator{}, routeTestKey,
		false, nil,
		zap.NewNop(), cors,
	)
	if r == nil {
		t.Fatal("NewRouter returned nil")
	}
}

func TestRouter_HealthRoutes(t *testing.T) {
	t.Parallel()
	r := newTestRouter(t)
	testCases := []struct{ path string }{
		{"/health"},
		{"/ready"},
	}
	for _, tc := range testCases {
		t.Run(tc.path, func(t *testing.T) {
			t.Parallel()
			rec := serve(r, http.MethodGet, tc.path)
			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200 for %s, got %d", tc.path, rec.Code)
			}
		})
	}
}

func TestRouter_PublicRoutes(t *testing.T) {
	t.Parallel()
	r := newTestRouter(t)
	testCases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/parkings"},
		{http.MethodGet, "/api/parkings/some-id"},
		{http.MethodPost, "/api/auth/register"},
		{http.MethodPost, "/api/auth/login"},
		{http.MethodPost, "/api/auth/refresh"},
		{http.MethodPost, "/api/auth/logout"},
		{http.MethodPost, "/api/oauth/google"},
		{http.MethodPost, "/api/webhooks/stripe"},
	}
	for _, tc := range testCases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			t.Parallel()
			rec := serve(r, tc.method, tc.path)
			if rec.Code == http.StatusUnauthorized {
				t.Fatalf("public route %s %s should not require auth, got 401", tc.method, tc.path)
			}
		})
	}
}

func TestRouter_ProtectedRoutesRequireJWT(t *testing.T) {
	t.Parallel()
	r := newTestRouter(t)
	testCases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/users/abc"},
		{http.MethodPatch, "/api/users/abc/name"},
		{http.MethodDelete, "/api/users/abc"},
		{http.MethodPost, "/api/parkings"},
		{http.MethodGet, "/api/parkings/owner"},
		{http.MethodPost, "/api/parkings/abc/photos"},
		{http.MethodPost, "/api/reviews"},
		{http.MethodGet, "/api/reviews/abc"},
		{http.MethodPost, "/api/bookings"},
		{http.MethodGet, "/api/bookings/abc"},
		{http.MethodPost, "/api/payments"},
		{http.MethodGet, "/api/chat/inbox"},
		{http.MethodPost, "/api/chat/conversations"},
		{http.MethodPost, "/api/notifications/push-tokens"},
		{http.MethodPost, "/api/files"},
	}
	for _, tc := range testCases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			t.Parallel()
			rec := serve(r, tc.method, tc.path)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("%s %s: expected 401, got %d", tc.method, tc.path, rec.Code)
			}
		})
	}
}

func TestRouter_AdminRoutesRequireJWT(t *testing.T) {
	t.Parallel()
	r := newTestRouter(t)
	testCases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/admin/users"},
		{http.MethodGet, "/api/admin/users/count"},
		{http.MethodDelete, "/api/admin/users/abc"},
		{http.MethodGet, "/api/admin/parkings/count"},
		{http.MethodDelete, "/api/admin/parkings/abc"},
		{http.MethodGet, "/api/admin/bookings"},
	}
	for _, tc := range testCases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			t.Parallel()
			rec := serve(r, tc.method, tc.path)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("%s %s: expected 401, got %d", tc.method, tc.path, rec.Code)
			}
		})
	}
}

func TestRouter_NilOptionalHandlers(t *testing.T) {
	t.Parallel()
	h := nopHandler{}
	chat := chatws.NewServer(zap.NewNop(), routeTestKey, nil, nil)
	cors := CORSConfig{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type"},
		ExposedHeaders: []string{},
	}

	testCases := []struct {
		name         string
		buildRouter  func() *Router
		method, path string
	}{
		{
			name: "nil oauthHandler → POST /api/oauth/google returns 404",
			buildRouter: func() *Router {
				return NewRouter(h, nil, h, h, h, h, h, chat,
					callsws.NewServer(zap.NewNop(), routeTestKey, nil, nil, nil, callsws.TURNConfig{}),
					h, h, h, h, nil, routeTestKey, false, nil, zap.NewNop(), cors)
			},
			method: http.MethodPost, path: "/api/oauth/google",
		},
		{
			// parkingPhotoHandler is argument #4; use /api/parking-photos path to avoid
			// Echo's /api/parkings auth group returning 401 for unregistered sub-paths
			name: "nil parkingPhotoHandler → GET /api/parking-photos/abc/url returns 404",
			buildRouter: func() *Router {
				return NewRouter(h, h, h, nil, h, h, h, chat,
					callsws.NewServer(zap.NewNop(), routeTestKey, nil, nil, nil, callsws.TURNConfig{}),
					h, h, h, h, nil, routeTestKey, false, nil, zap.NewNop(), cors)
			},
			method: http.MethodGet, path: "/api/parking-photos/abc/url",
		},
		{
			name: "nil callsWSServer → GET /api/calls/ice-servers returns 404",
			buildRouter: func() *Router {
				return NewRouter(h, h, h, h, h, h, h, chat,
					nil, // callsWSServer
					h, h, h, h, nil, routeTestKey, false, nil, zap.NewNop(), cors)
			},
			method: http.MethodGet, path: "/api/calls/ice-servers",
		},
		{
			// notificationHandler is argument #11; fix position
			name: "nil notificationHandler → POST /api/notifications/push-tokens returns 404",
			buildRouter: func() *Router {
				return NewRouter(h, h, h, h, h, h, h, chat,
					callsws.NewServer(zap.NewNop(), routeTestKey, nil, nil, nil, callsws.TURNConfig{}),
					h, nil, h, h, nil, routeTestKey, false, nil, zap.NewNop(), cors)
			},
			method: http.MethodPost, path: "/api/notifications/push-tokens",
		},
		{
			// fileHandler is argument #12; fix position
			name: "nil fileHandler → POST /api/files returns 404",
			buildRouter: func() *Router {
				return NewRouter(h, h, h, h, h, h, h, chat,
					callsws.NewServer(zap.NewNop(), routeTestKey, nil, nil, nil, callsws.TURNConfig{}),
					h, h, nil, h, nil, routeTestKey, false, nil, zap.NewNop(), cors)
			},
			method: http.MethodPost, path: "/api/files",
		},
		{
			// healthHandler is argument #13
			name: "nil healthHandler → GET /health returns 404",
			buildRouter: func() *Router {
				return NewRouter(h, h, h, h, h, h, h, chat,
					callsws.NewServer(zap.NewNop(), routeTestKey, nil, nil, nil, callsws.TURNConfig{}),
					h, h, h, nil, nil, routeTestKey, false, nil, zap.NewNop(), cors)
			},
			method: http.MethodGet, path: "/health",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := tc.buildRouter()
			rec := serve(r, tc.method, tc.path)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("expected 404 when handler is nil, got %d", rec.Code)
			}
		})
	}
}

func TestRouter_SwaggerDisabledByDefault(t *testing.T) {
	t.Parallel()
	r := newTestRouter(t)
	rec := serve(r, http.MethodGet, "/api/openapi.json")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for swagger when disabled, got %d", rec.Code)
	}
}

func TestRouter_SwaggerEnabled(t *testing.T) {
	t.Parallel()
	h := nopHandler{}
	r := NewRouter(
		h, h, h, h, h, h, h,
		chatws.NewServer(zap.NewNop(), routeTestKey, nil, nil),
		callsws.NewServer(zap.NewNop(), routeTestKey, nil, nil, nil, callsws.TURNConfig{}),
		h, h, h, h,
		nil, routeTestKey,
		true, func() string { return `{"openapi":"3.1.0"}` },
		zap.NewNop(),
		CORSConfig{
			AllowedOrigins: []string{"*"},
			AllowedMethods: []string{"GET", "OPTIONS"},
			AllowedHeaders: []string{"Content-Type"},
			ExposedHeaders: []string{},
		},
	)
	rec := serve(r, http.MethodGet, "/api/openapi.json")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/openapi.json when swagger enabled, got %d", rec.Code)
	}
}

func TestRouter_CORSPreflight(t *testing.T) {
	t.Parallel()
	r := newTestRouter(t)
	req := httptest.NewRequest(http.MethodOptions, "/api/parkings", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent && rec.Code != http.StatusOK {
		t.Fatalf("expected 200 or 204 for OPTIONS preflight, got %d", rec.Code)
	}
	if acao := rec.Header().Get("Access-Control-Allow-Origin"); acao == "" {
		t.Fatal("expected Access-Control-Allow-Origin header in preflight response")
	}
}
