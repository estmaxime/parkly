package handler

import (
	"net/http"
	"testing"
	"time"

	appdto "github.com/estmaxime/parkly/internal/application/dto"
	apperrs "github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	"github.com/estmaxime/parkly/mocks/handler"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func newBookingInfoFixture(t *testing.T, bookingID, parkingID, userID uuid.UUID) *appdto.BookingInfo {
	t.Helper()
	start := time.Now().UTC().Add(time.Hour).Truncate(time.Second)
	booking, err := aggregate.NewBooking(entity.ParkingID(parkingID), entity.UserID(userID), start, start.Add(time.Hour), 12.5)
	if err != nil {
		t.Fatalf("create booking fixture: %v", err)
	}
	booking.ID = entity.BookingID(bookingID)
	return &appdto.BookingInfo{Booking: booking, Latitude: 10, Longitude: 20}
}

func TestBookingHandlerUnauthorized(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
		run  func(*BookingHandler, echo.Context) error
		body string
	}{
		{name: "create", run: (*BookingHandler).CreateBooking, body: `{}`},
		{name: "get by id", run: (*BookingHandler).GetBookingByID},
		{name: "list by user", run: (*BookingHandler).GetBookingsByUserID},
		{name: "list by parking", run: (*BookingHandler).GetBookingsByParkingID},
		{name: "delete", run: (*BookingHandler).DeleteBooking},
		{name: "cancel", run: (*BookingHandler).CancelBooking},
		{name: "change status", run: (*BookingHandler).ChangeBookingStatus, body: `{}`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockBookingService(ctrl)
			_, c, rec := newJSONContext(t, http.MethodPost, "/bookings", testCase.body)
			h := NewBookingHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d body=%s", http.StatusUnauthorized, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != "missing authentication" {
				t.Fatalf("expected missing authentication, got %q", got.Message)
			}
		})
	}
}

func TestBookingHandlerSuccess(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	otherUserID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	start := time.Now().UTC().Add(time.Hour).Truncate(time.Second)
	end := start.Add(time.Hour)
	info := newBookingInfoFixture(t, bookingID, parkingID, userID)

	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		paramName  string
		paramValue string
		role       string
		run        func(*BookingHandler, echo.Context) error
		setup      func(*handlermocks.MockBookingService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:   "create",
			method: http.MethodPost,
			target: "/bookings",
			body:   `{"parking_id":"` + parkingID.String() + `","start_time":"` + start.Format(time.RFC3339) + `","end_time":"` + end.Format(time.RFC3339) + `","total_price":12.5}`,
			role:   string(entity.UserRoleRegular),
			run:    (*BookingHandler).CreateBooking,
			setup: func(svc *handlermocks.MockBookingService) {
				// The client's total_price (12.5) is not passed on: the service prices the booking.
				svc.EXPECT().
					CreateBooking(gomock.Any(), parkingID, userID, start, end).
					Return(info, nil)
			},
			wantStatus: http.StatusCreated,
			wantMsg:    "booking created",
		},
		{
			name:   "create without total_price",
			method: http.MethodPost,
			target: "/bookings",
			body:   `{"parking_id":"` + parkingID.String() + `","start_time":"` + start.Format(time.RFC3339) + `","end_time":"` + end.Format(time.RFC3339) + `"}`,
			role:   string(entity.UserRoleRegular),
			run:    (*BookingHandler).CreateBooking,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().
					CreateBooking(gomock.Any(), parkingID, userID, start, end).
					Return(info, nil)
			},
			wantStatus: http.StatusCreated,
			wantMsg:    "booking created",
		},
		{
			name:       "get by id as owner",
			method:     http.MethodGet,
			target:     "/bookings/" + bookingID.String(),
			paramName:  "id",
			paramValue: bookingID.String(),
			role:       string(entity.UserRoleRegular),
			run:        (*BookingHandler).GetBookingByID,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().
					GetBookingByID(gomock.Any(), bookingID, userID).
					Return(info, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "booking fetched",
		},
		{
			name:       "get by id forbidden",
			method:     http.MethodGet,
			target:     "/bookings/" + bookingID.String(),
			paramName:  "id",
			paramValue: bookingID.String(),
			role:       string(entity.UserRoleRegular),
			run:        (*BookingHandler).GetBookingByID,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().
					GetBookingByID(gomock.Any(), bookingID, userID).
					Return(newBookingInfoFixture(t, bookingID, parkingID, otherUserID), nil)
			},
			wantStatus: http.StatusForbidden,
			wantMsg:    "you do not own this booking",
		},
		{
			name:       "list by user",
			method:     http.MethodGet,
			target:     "/bookings/user/" + userID.String(),
			paramName:  "user_id",
			paramValue: userID.String(),
			role:       string(entity.UserRoleRegular),
			run:        (*BookingHandler).GetBookingsByUserID,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().
					GetBookingsByUserID(gomock.Any(), userID, userID, uint64(20), uint64(0)).
					Return([]*appdto.BookingInfo{info}, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "bookings fetched",
		},
		{
			name:       "list by parking",
			method:     http.MethodGet,
			target:     "/bookings/parking/" + parkingID.String(),
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			role:       string(entity.OwnerRole),
			run:        (*BookingHandler).GetBookingsByParkingID,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().
					GetBookingsByParkingID(gomock.Any(), parkingID, userID, string(entity.OwnerRole), uint64(20), uint64(0)).
					Return([]*appdto.BookingInfo{info}, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "bookings fetched",
		},
		{
			name:   "list all",
			method: http.MethodGet,
			target: "/admin/bookings",
			run:    (*BookingHandler).GetAllBookings,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().
					GetAllBookings(gomock.Any(), nil, uint64(50), uint64(0)).
					Return([]*appdto.BookingInfo{info}, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "all bookings fetched",
		},
		{
			name:   "list all with pagination",
			method: http.MethodGet,
			target: "/admin/bookings?limit=5&offset=1",
			run:    (*BookingHandler).GetAllBookings,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().
					GetAllBookings(gomock.Any(), nil, uint64(5), uint64(1)).
					Return([]*appdto.BookingInfo{info}, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "all bookings fetched",
		},
		{
			name:       "delete",
			method:     http.MethodDelete,
			target:     "/bookings/" + bookingID.String(),
			paramName:  "id",
			paramValue: bookingID.String(),
			role:       string(entity.AdminRole),
			run:        (*BookingHandler).DeleteBooking,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().
					DeleteBooking(gomock.Any(), bookingID, userID, string(entity.AdminRole)).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "booking deleted",
		},
		{
			name:       "cancel",
			method:     http.MethodPatch,
			target:     "/bookings/" + bookingID.String() + "/cancel",
			paramName:  "id",
			paramValue: bookingID.String(),
			role:       string(entity.UserRoleRegular),
			run:        (*BookingHandler).CancelBooking,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().
					ChangeBookingStatus(gomock.Any(), bookingID, string(entity.BookingStatusCancelled), userID, string(entity.UserRoleRegular)).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "booking cancelled",
		},
		{
			name:       "change status",
			method:     http.MethodPatch,
			target:     "/bookings/" + bookingID.String() + "/status",
			body:       `{"status":"completed"}`,
			paramName:  "id",
			paramValue: bookingID.String(),
			role:       string(entity.AdminRole),
			run:        (*BookingHandler).ChangeBookingStatus,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().
					ChangeBookingStatus(gomock.Any(), bookingID, string(entity.BookingStatusCompleted), userID, string(entity.AdminRole)).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "booking status changed",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockBookingService(ctrl)
			if testCase.setup != nil {
				testCase.setup(svc)
			}
			_, c, rec := newJSONContext(t, testCase.method, testCase.target, testCase.body)
			if testCase.paramName != "" {
				setPathParam(c, testCase.paramName, testCase.paramValue)
			}
			if testCase.role != "" {
				withUser(c, userID, testCase.role)
			}
			h := NewBookingHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestBookingHandlerValidationErrors(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		paramName  string
		paramValue string
		run        func(*BookingHandler, echo.Context) error
	}{
		{name: "create invalid body", method: http.MethodPost, target: "/bookings", body: `{}`, run: (*BookingHandler).CreateBooking},
		{name: "get invalid id", method: http.MethodGet, target: "/bookings/bad", paramName: "id", paramValue: "bad", run: (*BookingHandler).GetBookingByID},
		{name: "list by user invalid id", method: http.MethodGet, target: "/bookings/user/bad", paramName: "user_id", paramValue: "bad", run: (*BookingHandler).GetBookingsByUserID},
		{name: "list by parking invalid id", method: http.MethodGet, target: "/bookings/parking/bad", paramName: "parking_id", paramValue: "bad", run: (*BookingHandler).GetBookingsByParkingID},
		{name: "delete invalid id", method: http.MethodDelete, target: "/bookings/bad", paramName: "id", paramValue: "bad", run: (*BookingHandler).DeleteBooking},
		{name: "cancel invalid id", method: http.MethodPatch, target: "/bookings/bad/cancel", paramName: "id", paramValue: "bad", run: (*BookingHandler).CancelBooking},
		{name: "change status invalid body", method: http.MethodPatch, target: "/bookings/bad/status", body: `{"status":"unknown"}`, paramName: "id", paramValue: "bad", run: (*BookingHandler).ChangeBookingStatus},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockBookingService(ctrl)
			_, c, rec := newJSONContext(t, testCase.method, testCase.target, testCase.body)
			if testCase.paramName != "" {
				setPathParam(c, testCase.paramName, testCase.paramValue)
			}
			withUser(c, userID, string(entity.AdminRole))
			h := NewBookingHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestBookingHandlerServiceErrors(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	start := time.Now().UTC().Add(time.Hour).Truncate(time.Second)
	end := start.Add(time.Hour)
	serviceErr := apperrs.ErrInvalidInput("booking service failed", nil)

	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		paramName  string
		paramValue string
		role       string
		run        func(*BookingHandler, echo.Context) error
		setup      func(*handlermocks.MockBookingService)
	}{
		{
			name:   "create",
			method: http.MethodPost,
			target: "/bookings",
			body:   `{"parking_id":"` + parkingID.String() + `","start_time":"` + start.Format(time.RFC3339) + `","end_time":"` + end.Format(time.RFC3339) + `","total_price":12.5}`,
			role:   string(entity.UserRoleRegular),
			run:    (*BookingHandler).CreateBooking,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().CreateBooking(gomock.Any(), parkingID, userID, start, end).Return(nil, serviceErr)
			},
		},
		{
			name:       "get by id",
			method:     http.MethodGet,
			target:     "/bookings/" + bookingID.String(),
			paramName:  "id",
			paramValue: bookingID.String(),
			role:       string(entity.UserRoleRegular),
			run:        (*BookingHandler).GetBookingByID,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().GetBookingByID(gomock.Any(), bookingID, userID).Return(nil, serviceErr)
			},
		},
		{
			name:       "list by user",
			method:     http.MethodGet,
			target:     "/bookings/user/" + userID.String(),
			paramName:  "user_id",
			paramValue: userID.String(),
			role:       string(entity.UserRoleRegular),
			run:        (*BookingHandler).GetBookingsByUserID,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().GetBookingsByUserID(gomock.Any(), userID, userID, uint64(20), uint64(0)).Return(nil, serviceErr)
			},
		},
		{
			name:       "list by parking",
			method:     http.MethodGet,
			target:     "/bookings/parking/" + parkingID.String(),
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			role:       string(entity.OwnerRole),
			run:        (*BookingHandler).GetBookingsByParkingID,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().GetBookingsByParkingID(gomock.Any(), parkingID, userID, string(entity.OwnerRole), uint64(20), uint64(0)).Return(nil, serviceErr)
			},
		},
		{
			name:   "list all",
			method: http.MethodGet,
			target: "/admin/bookings",
			run:    (*BookingHandler).GetAllBookings,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().GetAllBookings(gomock.Any(), nil, uint64(50), uint64(0)).Return(nil, serviceErr)
			},
		},
		{
			name:       "delete",
			method:     http.MethodDelete,
			target:     "/bookings/" + bookingID.String(),
			paramName:  "id",
			paramValue: bookingID.String(),
			role:       string(entity.AdminRole),
			run:        (*BookingHandler).DeleteBooking,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().DeleteBooking(gomock.Any(), bookingID, userID, string(entity.AdminRole)).Return(serviceErr)
			},
		},
		{
			name:       "cancel",
			method:     http.MethodPatch,
			target:     "/bookings/" + bookingID.String() + "/cancel",
			paramName:  "id",
			paramValue: bookingID.String(),
			role:       string(entity.UserRoleRegular),
			run:        (*BookingHandler).CancelBooking,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().ChangeBookingStatus(gomock.Any(), bookingID, string(entity.BookingStatusCancelled), userID, string(entity.UserRoleRegular)).Return(serviceErr)
			},
		},
		{
			name:       "change status",
			method:     http.MethodPatch,
			target:     "/bookings/" + bookingID.String() + "/status",
			body:       `{"status":"completed"}`,
			paramName:  "id",
			paramValue: bookingID.String(),
			role:       string(entity.AdminRole),
			run:        (*BookingHandler).ChangeBookingStatus,
			setup: func(svc *handlermocks.MockBookingService) {
				svc.EXPECT().ChangeBookingStatus(gomock.Any(), bookingID, string(entity.BookingStatusCompleted), userID, string(entity.AdminRole)).Return(serviceErr)
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockBookingService(ctrl)
			testCase.setup(svc)
			_, c, rec := newJSONContext(t, testCase.method, testCase.target, testCase.body)
			if testCase.paramName != "" {
				setPathParam(c, testCase.paramName, testCase.paramValue)
			}
			if testCase.role != "" {
				withUser(c, userID, testCase.role)
			}
			h := NewBookingHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != "booking service failed" {
				t.Fatalf("expected service error message, got %q", got.Message)
			}
		})
	}
}
