package server_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/httpserver/httpservertest"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/http/oapi"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/http/server"
	handlermocks "github.com/estmaxime/parkly/services/booking-payment/mocks/handler"
)

type fixture struct {
	e        *echo.Echo
	bookings *handlermocks.MockBookingService
	payments *handlermocks.MockPaymentService
	userID   uuid.UUID
	token    string // a driver (normal_user)
	adminID  uuid.UUID
	admin    string
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	signer, err := auth.NewSigner("k1", priv, "parkly", time.Hour)
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}

	verifier, err := auth.NewVerifier("parkly", map[string]ed25519.PublicKey{"k1": pub})
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}

	userID, adminID := uuid.New(), uuid.New()

	token, err := signer.Sign(userID, auth.RoleUser)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	admin, err := signer.Sign(adminID, auth.RoleAdmin)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	ctrl := gomock.NewController(t)
	bookings := handlermocks.NewMockBookingService(ctrl)
	payments := handlermocks.NewMockPaymentService(ctrl)

	cfg := httpserver.Config{
		Host: "127.0.0.1", Port: "0", RWTimeout: time.Second, IdleTimeout: time.Second, BodyLimit: "64K",
		CORS: httpserver.CORSConfig{
			AllowedOrigins: []string{"*"}, AllowedMethods: []string{"GET", "POST", "DELETE"}, AllowedHeaders: []string{"Authorization"},
			ExposedHeaders: []string{"X-Request-ID"}, AllowCredentials: false, MaxAgeSeconds: 0,
		},
	}

	e, err := server.New(cfg, zap.NewNop(), verifier, handler.New(bookings, payments))
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	return fixture{e: e, bookings: bookings, payments: payments, userID: userID, token: token, adminID: adminID, admin: admin}
}

func (f fixture) do(t *testing.T, method, target, token, body string) *httptest.ResponseRecorder {
	t.Helper()

	return f.send(t, method, target, token, body, nil)
}

func (f fixture) send(t *testing.T, method, target, token, body string, header http.Header) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequestWithContext(t.Context(), method, target, reader)
	if body != "" {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}

	if token != "" {
		req.Header.Set(echo.HeaderAuthorization, "Bearer "+token)
	}

	for k, v := range header {
		req.Header[k] = v
	}

	rec := httptest.NewRecorder()
	f.e.ServeHTTP(rec, req)

	return rec
}

func expectStatus(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()

	if rec.Code != status {
		t.Fatalf("expected %d, got %d: %s", status, rec.Code, rec.Body.String())
	}
}

func expectProblem(t *testing.T, rec *httptest.ResponseRecorder, status int) string {
	t.Helper()

	expectStatus(t, rec, status)

	if got := rec.Header().Get(echo.HeaderContentType); got != "application/problem+json" {
		t.Fatalf("expected a problem, got content type %q", got)
	}

	var p struct {
		Status int    `json:"status"`
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || p.Status != status {
		t.Fatalf("bad problem body %q: %v", rec.Body.String(), err)
	}

	return p.Detail
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}

	return v
}

func testBookingInfo(userID uuid.UUID, status entity.BookingStatus, entryCode *string) *dto.BookingInfo {
	start := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)

	return &dto.BookingInfo{
		Booking: &aggregate.Booking{
			ID:        entity.NewBookingID(),
			ParkingID: entity.NewParkingID(),
			UserID:    entity.UserID(userID),
			Status:    status,
			StartTime: start,
			EndTime:   start.Add(2 * time.Hour),
			Price:     entity.Money{AmountCents: 1600, Currency: "EUR"},
			Parking:   entity.ParkingSnapshot{Title: "Garage", Address: "1 Main St", Latitude: 48.1486, Longitude: 17.1077},
			CreatedAt: start.Add(-time.Hour),
			UpdatedAt: start.Add(-time.Hour),
		},
		EntryCode: entryCode,
	}
}

// TestAccess pins the operations that run without an access token (none: the
// Stripe webhook isn't in the embedded spec, see server.StripeWebhookPath) and
// checks that every other route answers 401 without one.
func TestAccess(t *testing.T) {
	t.Parallel()

	spec, err := oapi.GetSpec()
	if err != nil {
		t.Fatalf("GetSpec: %v", err)
	}

	httpservertest.AssertAccess(t, newFixture(t).e, spec, nil)
}

func TestUnknownRoute(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	expectProblem(t, f.do(t, http.MethodGet, "/v1/nothing-here", f.token, ""), http.StatusNotFound)
}

func TestCreateBooking(t *testing.T) {
	t.Parallel()

	parkingID := uuid.New()
	body := `{"parking_id":"` + parkingID.String() + `","start_time":"2026-12-24T09:00:00Z","end_time":"2026-12-24T11:00:00Z"}`

	t.Run("books for the caller and returns the booking without an entry code", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		info := testBookingInfo(f.userID, entity.BookingStatusPending, nil)
		f.bookings.EXPECT().
			CreateBooking(gomock.Any(), f.userID, parkingID,
				time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC), time.Date(2026, 12, 24, 11, 0, 0, 0, time.UTC)).
			DoAndReturn(func(_, _, _ any, start, end time.Time) (*dto.BookingInfo, error) {
				if !start.Equal(info.Booking.StartTime) || !end.Equal(info.Booking.EndTime) {
					t.Errorf("unexpected window %s-%s", start, end)
				}

				return info, nil
			})

		rec := f.do(t, http.MethodPost, "/v1/bookings", f.token, body)
		expectStatus(t, rec, http.StatusCreated)

		got := decode[map[string]any](t, rec)
		if got["id"] != info.Booking.ID.String() || got["status"] != "pending" {
			t.Fatalf("unexpected booking %v", got)
		}

		price, ok := got["total_price"].(map[string]any)
		if !ok || price["amount_cents"] != float64(1600) || price["currency"] != "EUR" {
			t.Fatalf("unexpected total_price %v", got["total_price"])
		}

		if parking, ok := got["parking"].(map[string]any); !ok || parking["title"] != "Garage" {
			t.Fatalf("unexpected parking %v", got["parking"])
		}

		if code, present := got["entry_code"]; present && code != nil {
			t.Fatalf("a new booking must not carry the entry code, got %v", code)
		}
	})

	t.Run("503 while parking-operation can't be reached", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.bookings.EXPECT().CreateBooking(gomock.Any(), f.userID, parkingID, gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrDependencyUnavailable("listings can't be read right now; try again later", nil))

		detail := expectProblem(t, f.do(t, http.MethodPost, "/v1/bookings", f.token, body), http.StatusServiceUnavailable)
		if detail != "listings can't be read right now; try again later" {
			t.Fatalf("unexpected detail %q", detail)
		}
	})

	t.Run("409 when the slot is taken", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.bookings.EXPECT().CreateBooking(gomock.Any(), f.userID, parkingID, gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrBookingSlotTaken("this time is already booked", nil))

		expectProblem(t, f.do(t, http.MethodPost, "/v1/bookings", f.token, body), http.StatusConflict)
	})

	t.Run("the validator answers 400 before the handler runs", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)

		for _, bad := range []string{
			`{"parking_id":"not-a-uuid","start_time":"2026-12-24T09:00:00Z","end_time":"2026-12-24T11:00:00Z"}`,
			`{"parking_id":"` + parkingID.String() + `","start_time":"2026-12-24T09:00:00Z"}`,
			`{"parking_id":"` + parkingID.String() + `","start_time":"tomorrow","end_time":"2026-12-24T11:00:00Z"}`,
		} {
			expectProblem(t, f.do(t, http.MethodPost, "/v1/bookings", f.token, bad), http.StatusBadRequest)
		}
	})

	t.Run("an internal error is a 500 that shows no internal text", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.bookings.EXPECT().CreateBooking(gomock.Any(), f.userID, parkingID, gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrInternal("failed to create booking", io.ErrUnexpectedEOF))

		detail := expectProblem(t, f.do(t, http.MethodPost, "/v1/bookings", f.token, body), http.StatusInternalServerError)
		if strings.Contains(detail, "EOF") {
			t.Fatalf("internal cause leaked: %q", detail)
		}
	})
}

func TestGetBooking(t *testing.T) {
	t.Parallel()

	t.Run("the driver gets the booking with its entry code", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		code := "1234#"
		info := testBookingInfo(f.userID, entity.BookingStatusActive, &code)
		f.bookings.EXPECT().GetBooking(gomock.Any(), info.Booking.ID.UUID(), dto.Caller{ID: f.userID, Admin: false}).Return(info, nil)

		rec := f.do(t, http.MethodGet, "/v1/bookings/"+info.Booking.ID.String(), f.token, "")
		expectStatus(t, rec, http.StatusOK)

		if got := decode[map[string]any](t, rec); got["entry_code"] != code {
			t.Fatalf("expected the entry code, got %v", got["entry_code"])
		}
	})

	t.Run("an admin is passed on as an admin", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		info := testBookingInfo(uuid.New(), entity.BookingStatusPending, nil)
		f.bookings.EXPECT().GetBooking(gomock.Any(), info.Booking.ID.UUID(), dto.Caller{ID: f.adminID, Admin: true}).Return(info, nil)

		expectStatus(t, f.do(t, http.MethodGet, "/v1/bookings/"+info.Booking.ID.String(), f.admin, ""), http.StatusOK)
	})

	t.Run("403 for someone else's booking", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		bookingID := uuid.New()
		f.bookings.EXPECT().GetBooking(gomock.Any(), bookingID, gomock.Any()).Return(nil, errs.ErrNotOwner("this is not your booking"))

		expectProblem(t, f.do(t, http.MethodGet, "/v1/bookings/"+bookingID.String(), f.token, ""), http.StatusForbidden)
	})

	t.Run("404 for a missing booking", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		bookingID := uuid.New()
		f.bookings.EXPECT().GetBooking(gomock.Any(), bookingID, gomock.Any()).Return(nil, errs.ErrBookingNotFound("booking not found"))

		expectProblem(t, f.do(t, http.MethodGet, "/v1/bookings/"+bookingID.String(), f.token, ""), http.StatusNotFound)
	})

	t.Run("400 for a booking id that isn't a uuid", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodGet, "/v1/bookings/abc", f.token, ""), http.StatusBadRequest)
	})
}

func TestListBookings(t *testing.T) {
	t.Parallel()

	t.Run("mine uses the default page and returns items", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		infos := []*dto.BookingInfo{testBookingInfo(f.userID, entity.BookingStatusPending, nil)}
		f.bookings.EXPECT().ListMyBookings(gomock.Any(), f.userID, dto.Page{Limit: 20, Offset: 0}).Return(infos, nil)

		rec := f.do(t, http.MethodGet, "/v1/bookings/mine", f.token, "")
		expectStatus(t, rec, http.StatusOK)

		if got := decode[oapi.BookingList](t, rec); len(got.Items) != 1 || got.Items[0].Id != infos[0].Booking.ID.UUID() {
			t.Fatalf("unexpected list %+v", got)
		}
	})

	t.Run("an empty list is an empty items array", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.bookings.EXPECT().ListMyBookings(gomock.Any(), f.userID, dto.Page{Limit: 5, Offset: 10}).Return(nil, nil)

		rec := f.do(t, http.MethodGet, "/v1/bookings/mine?limit=5&offset=10", f.token, "")
		expectStatus(t, rec, http.StatusOK)

		if body := strings.TrimSpace(rec.Body.String()); body != `{"items":[]}` {
			t.Fatalf("unexpected body %s", body)
		}
	})

	t.Run("a limit out of range is 400 from the validator", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodGet, "/v1/bookings/mine?limit=101", f.token, ""), http.StatusBadRequest)
		expectProblem(t, f.do(t, http.MethodGet, "/v1/bookings/mine?offset=-1", f.token, ""), http.StatusBadRequest)
	})

	t.Run("a listing's bookings for its owner", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		parkingID := uuid.New()
		f.bookings.EXPECT().ListParkingBookings(gomock.Any(), parkingID, dto.Caller{ID: f.userID, Admin: false}, dto.Page{Limit: 20, Offset: 0}).
			Return([]*dto.BookingInfo{}, nil)

		expectStatus(t, f.do(t, http.MethodGet, "/v1/bookings?parking_id="+parkingID.String(), f.token, ""), http.StatusOK)
	})

	t.Run("a listing's bookings: 403 for another owner, 503 while the owner can't be read", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		parkingID := uuid.New()
		gomock.InOrder(
			f.bookings.EXPECT().ListParkingBookings(gomock.Any(), parkingID, gomock.Any(), gomock.Any()).
				Return(nil, errs.ErrNotOwner("this is not your listing")),
			f.bookings.EXPECT().ListParkingBookings(gomock.Any(), parkingID, gomock.Any(), gomock.Any()).
				Return(nil, errs.ErrDependencyUnavailable("listings can't be read right now; try again later", nil)),
		)

		expectProblem(t, f.do(t, http.MethodGet, "/v1/bookings?parking_id="+parkingID.String(), f.token, ""), http.StatusForbidden)
		expectProblem(t, f.do(t, http.MethodGet, "/v1/bookings?parking_id="+parkingID.String(), f.token, ""),
			http.StatusServiceUnavailable)
	})

	t.Run("parking_id is required", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodGet, "/v1/bookings", f.token, ""), http.StatusBadRequest)
	})
}

func TestAdminListBookings(t *testing.T) {
	t.Parallel()

	t.Run("an admin lists with filters", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		userID, parkingID := uuid.New(), uuid.New()
		status := entity.BookingStatusActive
		wantUser, wantParking := entity.UserID(userID), entity.ParkingID(parkingID)

		f.bookings.EXPECT().
			ListAllBookings(
				gomock.Any(),
				dto.BookingFilter{Status: &status, UserID: &wantUser, ParkingID: &wantParking},
				dto.Page{Limit: 50, Offset: 0},
			).
			Return([]*dto.BookingInfo{testBookingInfo(userID, status, nil)}, nil)

		target := "/v1/admin/bookings?status=active&user_id=" + userID.String() + "&parking_id=" + parkingID.String() + "&limit=50"
		rec := f.do(t, http.MethodGet, target, f.admin, "")
		expectStatus(t, rec, http.StatusOK)

		if got := decode[oapi.BookingList](t, rec); len(got.Items) != 1 {
			t.Fatalf("unexpected list %+v", got)
		}
	})

	t.Run("403 for a driver", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodGet, "/v1/admin/bookings", f.token, ""), http.StatusForbidden)
	})

	t.Run("an unknown status is 400 from the validator", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodGet, "/v1/admin/bookings?status=lost", f.admin, ""), http.StatusBadRequest)
	})
}

func TestChangeBookingStatus(t *testing.T) {
	t.Parallel()

	actions := map[string]service.BookingAction{
		"cancel":   service.BookingActionCancel,
		"confirm":  service.BookingActionConfirm,
		"reject":   service.BookingActionReject,
		"complete": service.BookingActionComplete,
	}

	for path, action := range actions {
		t.Run(path+" returns the updated booking", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			info := testBookingInfo(f.userID, entity.BookingStatusCancelled, nil)
			f.bookings.EXPECT().
				ChangeBookingStatus(gomock.Any(), info.Booking.ID.UUID(), action, dto.Caller{ID: f.userID, Admin: false}).
				Return(info, nil)

			rec := f.do(t, http.MethodPost, "/v1/bookings/"+info.Booking.ID.String()+"/"+path, f.token, "")
			expectStatus(t, rec, http.StatusOK)

			if got := decode[oapi.Booking](t, rec); got.Id != info.Booking.ID.UUID() || got.Status != oapi.BookingStatusCancelled {
				t.Fatalf("unexpected booking %+v", got)
			}
		})
	}

	t.Run("409 when the status doesn't allow it", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		bookingID := uuid.New()
		f.bookings.EXPECT().ChangeBookingStatus(gomock.Any(), bookingID, service.BookingActionConfirm, gomock.Any()).
			Return(nil, errs.ErrStatusChangeNotAllowed("a completed booking can't be active"))

		expectProblem(t, f.do(t, http.MethodPost, "/v1/bookings/"+bookingID.String()+"/confirm", f.token, ""), http.StatusConflict)
	})

	t.Run("409 when a concurrent request won", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		bookingID := uuid.New()
		f.bookings.EXPECT().ChangeBookingStatus(gomock.Any(), bookingID, service.BookingActionCancel, gomock.Any()).
			Return(nil, errs.ErrConcurrentUpdate("the booking was changed by another request; try again", nil))

		expectProblem(t, f.do(t, http.MethodPost, "/v1/bookings/"+bookingID.String()+"/cancel", f.token, ""), http.StatusConflict)
	})

	t.Run("403 for someone else's booking", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		bookingID := uuid.New()
		f.bookings.EXPECT().ChangeBookingStatus(gomock.Any(), bookingID, service.BookingActionReject, gomock.Any()).
			Return(nil, errs.ErrNotOwner("only the listing's owner can reject this booking"))

		expectProblem(t, f.do(t, http.MethodPost, "/v1/bookings/"+bookingID.String()+"/reject", f.token, ""), http.StatusForbidden)
	})

	t.Run("400 for a cancel too close to the start", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		bookingID := uuid.New()
		f.bookings.EXPECT().ChangeBookingStatus(gomock.Any(), bookingID, service.BookingActionCancel, gomock.Any()).
			Return(nil, errs.ErrValidationFailed("a booking can't be cancelled within two hours of its start time"))

		expectProblem(t, f.do(t, http.MethodPost, "/v1/bookings/"+bookingID.String()+"/cancel", f.token, ""), http.StatusBadRequest)
	})
}

func TestDeleteBooking(t *testing.T) {
	t.Parallel()

	t.Run("204 for an unpaid booking", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		bookingID := uuid.New()
		f.bookings.EXPECT().DeleteBooking(gomock.Any(), bookingID, dto.Caller{ID: f.userID, Admin: false}).Return(nil)

		rec := f.do(t, http.MethodDelete, "/v1/bookings/"+bookingID.String(), f.token, "")
		expectStatus(t, rec, http.StatusNoContent)

		if rec.Body.Len() != 0 {
			t.Fatalf("expected no body, got %q", rec.Body.String())
		}
	})

	t.Run("409 for a paid booking", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		bookingID := uuid.New()
		f.bookings.EXPECT().DeleteBooking(gomock.Any(), bookingID, gomock.Any()).
			Return(errs.ErrBookingPaid("the booking is paid: cancel it instead, so the payment is refunded", nil))

		expectProblem(t, f.do(t, http.MethodDelete, "/v1/bookings/"+bookingID.String(), f.token, ""), http.StatusConflict)
	})
}

func TestCreatePayment(t *testing.T) {
	t.Parallel()

	bookingID := uuid.New()
	body := `{"booking_id":"` + bookingID.String() + `"}`

	checkout := &dto.PaymentCheckout{
		PaymentID: uuid.New(), IntentID: "pi_test_1", ClientSecret: "pi_test_1_secret", EphemeralKey: "ek_test_1",
		CustomerID: "cus_test_1", Amount: entity.Money{AmountCents: 1600, Currency: "EUR"},
	}

	for _, tc := range []struct {
		name    string
		created bool
		status  int
	}{
		{name: "201 for a new payment", created: true, status: http.StatusCreated},
		{name: "200 for the existing unfinished payment", created: false, status: http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			f.payments.EXPECT().CreatePayment(gomock.Any(), f.userID, bookingID).Return(checkout, tc.created, nil)

			rec := f.do(t, http.MethodPost, "/v1/payments", f.token, body)
			expectStatus(t, rec, tc.status)

			got := decode[oapi.PaymentCheckout](t, rec)
			if got.PaymentId != checkout.PaymentID || got.ClientSecret != "pi_test_1_secret" || got.Amount.AmountCents != 1600 {
				t.Fatalf("unexpected checkout %+v", got)
			}
		})
	}

	t.Run("an amount in the body is ignored: the service sets the price", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.payments.EXPECT().CreatePayment(gomock.Any(), f.userID, bookingID).Return(checkout, true, nil)

		rec := f.do(t, http.MethodPost, "/v1/payments", f.token, `{"booking_id":"`+bookingID.String()+`","amount_cents":1}`)
		expectStatus(t, rec, http.StatusCreated)

		if got := decode[oapi.PaymentCheckout](t, rec); got.Amount.AmountCents != 1600 {
			t.Fatalf("expected the booking's price, got %+v", got.Amount)
		}
	})

	t.Run("409 for a booking that can't be paid", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.payments.EXPECT().CreatePayment(gomock.Any(), f.userID, bookingID).
			Return(nil, false, errs.ErrBookingNotPayable("the booking is already paid"))

		expectProblem(t, f.do(t, http.MethodPost, "/v1/payments", f.token, body), http.StatusConflict)
	})

	t.Run("503 while the user service can't be reached", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.payments.EXPECT().CreatePayment(gomock.Any(), f.userID, bookingID).
			Return(nil, false, errs.ErrDependencyUnavailable("payments can't be started right now; try again later", nil))

		expectProblem(t, f.do(t, http.MethodPost, "/v1/payments", f.token, body), http.StatusServiceUnavailable)
	})
}

func TestGetPayment(t *testing.T) {
	t.Parallel()

	t.Run("the payer gets the payment", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		bookingID, intent := uuid.New(), "pi_test_2"
		p := &dto.Payment{
			ID: uuid.New(), UserID: f.userID, ParkingID: nil, BookingID: &bookingID, Status: entity.PaymentStatusPaid,
			StripePaymentIntentID: &intent, Amount: entity.Money{AmountCents: 1600, Currency: "EUR"}, CreatedAt: time.Now().UTC(),
		}
		f.payments.EXPECT().GetPayment(gomock.Any(), p.ID, dto.Caller{ID: f.userID, Admin: false}).Return(p, nil)

		rec := f.do(t, http.MethodGet, "/v1/payments/"+p.ID.String(), f.token, "")
		expectStatus(t, rec, http.StatusOK)

		got := decode[oapi.Payment](t, rec)
		if got.Id != p.ID || got.BookingId != bookingID || got.Status != oapi.PaymentStatusPaid {
			t.Fatalf("unexpected payment %+v", got)
		}
	})

	t.Run("403 for someone else's payment, 404 for a missing one", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		paymentID := uuid.New()
		gomock.InOrder(
			f.payments.EXPECT().GetPayment(gomock.Any(), paymentID, gomock.Any()).Return(nil, errs.ErrNotOwner("this is not your payment")),
			f.payments.EXPECT().GetPayment(gomock.Any(), paymentID, gomock.Any()).Return(nil, errs.ErrPaymentNotFound("payment not found")),
		)

		expectProblem(t, f.do(t, http.MethodGet, "/v1/payments/"+paymentID.String(), f.token, ""), http.StatusForbidden)
		expectProblem(t, f.do(t, http.MethodGet, "/v1/payments/"+paymentID.String(), f.token, ""), http.StatusNotFound)
	})
}

func TestStripeWebhookRoute(t *testing.T) {
	t.Parallel()

	const payload = `{"id":"evt_test_1","type":"payment_intent.succeeded","data":{"object":{"id":"pi_test_1"}}}`

	t.Run("passes the raw body and signature, needs no token, answers 200", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.payments.EXPECT().HandleWebhookEvent(gomock.Any(), []byte(payload), "t=1,v1=abc").Return(nil)

		rec := f.send(t, http.MethodPost, "/v1/webhooks/stripe", "", payload, http.Header{"Stripe-Signature": {"t=1,v1=abc"}})
		expectStatus(t, rec, http.StatusOK)
	})

	t.Run("a bad signature is 400", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.payments.EXPECT().HandleWebhookEvent(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(errs.ErrValidationFailed("the webhook signature or payload is invalid"))

		rec := f.send(t, http.MethodPost, "/v1/webhooks/stripe", "", payload, http.Header{"Stripe-Signature": {"t=1,v1=bad"}})
		expectProblem(t, rec, http.StatusBadRequest)
	})

	t.Run("a missing signature header reaches the service as an empty signature", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.payments.EXPECT().HandleWebhookEvent(gomock.Any(), []byte(payload), "").
			Return(errs.ErrValidationFailed("the webhook signature or payload is invalid"))

		expectProblem(t, f.do(t, http.MethodPost, server.StripeWebhookPath, "", payload), http.StatusBadRequest)
	})
}

func TestHealth(t *testing.T) {
	t.Parallel()

	httpservertest.AssertHealth(t, newFixture(t).e)
}

func TestSpec(t *testing.T) {
	t.Parallel()

	httpservertest.AssertSpec(t, newFixture(t).e, "../../../../api/openapi.bundled.yaml")
}
