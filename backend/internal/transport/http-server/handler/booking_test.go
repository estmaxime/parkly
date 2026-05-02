package handler_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler/mocks"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func validHandlerBooking(t *testing.T) *aggregate.Booking {
	t.Helper()
	now := time.Now()
	booking, err := aggregate.NewBooking(
		entity.NewParkingID(),
		entity.NewUserID(),
		now.Add(time.Hour),
		now.Add(2*time.Hour),
		30.0,
	)
	require.NoError(t, err)
	return booking
}

func newBookingMock(t *testing.T) *mocks.MockBookingService {
	t.Helper()
	return mocks.NewMockBookingService(gomock.NewController(t))
}

func TestBookingHandler_CreateBooking(t *testing.T) {
	t.Parallel()

	t.Run("validation failure returns 400 without calling service", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		svc := newBookingMock(t)
		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/bookings", `{}`)

		require.NoError(t, h.CreateBooking(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid parking id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newBookingMock(t)
		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(
			e,
			http.MethodPost,
			"/bookings",
			`{"parking_id":"bad","user_id":"`+uuid.New().String()+`","start_time":"2026-04-13 10:00:00","end_time":"2026-04-13 12:00:00","total_price":30}`,
		)

		require.NoError(t, h.CreateBooking(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 201", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		userID := uuid.New()
		startTime := time.Date(2026, 4, 13, 10, 0, 0, 0, time.UTC)
		endTime := startTime.Add(2 * time.Hour)
		expected := validHandlerBooking(t)

		svc := newBookingMock(t)
		svc.EXPECT().
			CreateBooking(gomock.Any(), parkingID, userID, startTime, endTime, 30.0).
			Return(expected, nil)

		body := `{"parking_id":"` + parkingID.String() + `","user_id":"` + userID.String() + `","start_time":"` + startTime.Format(time.DateTime) + `","end_time":"` + endTime.Format(time.DateTime) + `","total_price":30}`
		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/bookings", body)

		require.NoError(t, h.CreateBooking(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("service validation error returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		userID := uuid.New()
		startTime := time.Date(2026, 4, 13, 10, 0, 0, 0, time.UTC)
		endTime := startTime.Add(2 * time.Hour)

		svc := newBookingMock(t)
		svc.EXPECT().
			CreateBooking(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.NewAppError("invalid booking payload", apperrs.ErrorValidationFailed, nil))

		body := `{"parking_id":"` + parkingID.String() + `","user_id":"` + userID.String() + `","start_time":"` + startTime.Format(time.DateTime) + `","end_time":"` + endTime.Format(time.DateTime) + `","total_price":30}`
		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/bookings", body)

		require.NoError(t, h.CreateBooking(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("accepts RFC3339 timestamps", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		userID := uuid.New()
		startTime := time.Date(2026, 4, 13, 10, 0, 0, 0, time.UTC)
		endTime := startTime.Add(2 * time.Hour)
		expected := validHandlerBooking(t)

		svc := newBookingMock(t)
		svc.EXPECT().
			CreateBooking(gomock.Any(), parkingID, userID, startTime, endTime, 30.0).
			Return(expected, nil)

		body := `{"parking_id":"` + parkingID.String() + `","user_id":"` + userID.String() + `","start_time":"` + startTime.Format(time.RFC3339) + `","end_time":"` + endTime.Format(time.RFC3339) + `","total_price":30}`
		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/bookings", body)

		require.NoError(t, h.CreateBooking(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
	})
}

func TestBookingHandler_GetBookingByID(t *testing.T) {
	t.Parallel()

	t.Run("invalid UUID returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newBookingMock(t)
		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/bookings/bad", "")
		c.SetParamNames("id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.GetBookingByID(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		booking := validHandlerBooking(t)

		svc := newBookingMock(t)
		svc.EXPECT().GetBookingByID(gomock.Any(), booking.ID.UUID()).Return(booking, nil)

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/bookings/"+booking.ID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(booking.ID.String())

		require.NoError(t, h.GetBookingByID(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("not found returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		bookingID := uuid.New()

		svc := newBookingMock(t)
		svc.EXPECT().
			GetBookingByID(gomock.Any(), bookingID).
			Return(nil, apperrs.ErrBookingNotFound("not found"))

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/bookings/"+bookingID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(bookingID.String())

		require.NoError(t, h.GetBookingByID(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestBookingHandler_GetBookingsByUserID(t *testing.T) {
	t.Parallel()

	t.Run("invalid UUID returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newBookingMock(t)
		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/bookings/user/bad", `{}`)
		c.SetParamNames("user_id")
		c.SetParamValues("bad-id")

		require.NoError(t, h.GetBookingsByUserID(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		bookings := []*aggregate.Booking{validHandlerBooking(t)}

		svc := newBookingMock(t)
		svc.EXPECT().
			GetBookingsByUserID(gomock.Any(), userID, uint64(10), uint64(5)).
			Return(bookings, nil)

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/bookings/user/"+userID.String(), `{"limit":10,"offset":5}`)
		c.SetParamNames("user_id")
		c.SetParamValues(userID.String())

		require.NoError(t, h.GetBookingsByUserID(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestBookingHandler_GetBookingsByParkingID(t *testing.T) {
	t.Parallel()

	t.Run("invalid UUID returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newBookingMock(t)
		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/bookings/parking/bad", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues("bad-id")

		require.NoError(t, h.GetBookingsByParkingID(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		bookings := []*aggregate.Booking{validHandlerBooking(t)}

		svc := newBookingMock(t)
		svc.EXPECT().
			GetBookingsByParkingID(gomock.Any(), parkingID, uint64(10), uint64(5)).
			Return(bookings, nil)

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/bookings/parking/"+parkingID.String(), `{"limit":10,"offset":5}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.GetBookingsByParkingID(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()

		svc := newBookingMock(t)
		svc.EXPECT().
			GetBookingsByParkingID(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrInternal("db down", nil))

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/bookings/parking/"+parkingID.String(), `{"limit":10,"offset":5}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.GetBookingsByParkingID(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestBookingHandler_GetAllBookings(t *testing.T) {
	t.Parallel()

	e := newTestEcho(t)
	bookings := []*aggregate.Booking{validHandlerBooking(t)}

	svc := newBookingMock(t)
	svc.EXPECT().
		GetAllBookings(gomock.Any(), gomock.Nil(), uint64(20), uint64(5)).
		Return(bookings, nil)

	h := handler.NewBookingHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodGet, "/admin/bookings", `{"limit":20,"offset":5}`)

	require.NoError(t, h.GetAllBookings(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestBookingHandler_DeleteBooking(t *testing.T) {
	t.Parallel()

	t.Run("invalid UUID returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newBookingMock(t)
		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/bookings/bad", "")
		c.SetParamNames("id")
		c.SetParamValues("bad-id")

		require.NoError(t, h.DeleteBooking(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		bookingID := uuid.New()

		svc := newBookingMock(t)
		svc.EXPECT().DeleteBooking(gomock.Any(), bookingID).Return(nil)

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/bookings/"+bookingID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(bookingID.String())

		require.NoError(t, h.DeleteBooking(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("not found returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		bookingID := uuid.New()

		svc := newBookingMock(t)
		svc.EXPECT().
			DeleteBooking(gomock.Any(), gomock.Any()).
			Return(apperrs.ErrBookingNotFound("not found"))

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/bookings/"+bookingID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(bookingID.String())

		require.NoError(t, h.DeleteBooking(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestBookingHandler_CancelBooking(t *testing.T) {
	t.Parallel()

	e := newTestEcho(t)
	bookingID := uuid.New()

	svc := newBookingMock(t)
	svc.EXPECT().
		ChangeBookingStatus(gomock.Any(), bookingID, string(entity.BookingStatusCancelled)).
		Return(nil)

	h := handler.NewBookingHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodPatch, "/bookings/"+bookingID.String()+"/cancel", "")
	c.SetParamNames("id")
	c.SetParamValues(bookingID.String())

	require.NoError(t, h.CancelBooking(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestBookingHandler_ChangeBookingStatus(t *testing.T) {
	t.Parallel()

	t.Run("invalid UUID returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newBookingMock(t)
		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/bookings/bad/status", `{"status":"active"}`)
		c.SetParamNames("id")
		c.SetParamValues("bad-id")

		require.NoError(t, h.ChangeBookingStatus(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		bookingID := uuid.New()
		svc := newBookingMock(t)
		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/bookings/"+bookingID.String()+"/status", `{}`)
		c.SetParamNames("id")
		c.SetParamValues(bookingID.String())

		require.NoError(t, h.ChangeBookingStatus(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		bookingID := uuid.New()

		svc := newBookingMock(t)
		svc.EXPECT().
			ChangeBookingStatus(gomock.Any(), bookingID, string(entity.BookingStatusActive)).
			Return(nil)

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/bookings/"+bookingID.String()+"/status", `{"status":"active"}`)
		c.SetParamNames("id")
		c.SetParamValues(bookingID.String())

		require.NoError(t, h.ChangeBookingStatus(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		bookingID := uuid.New()

		svc := newBookingMock(t)
		svc.EXPECT().
			ChangeBookingStatus(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(apperrs.ErrInternal("db", nil))

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/bookings/"+bookingID.String()+"/status", `{"status":"active"}`)
		c.SetParamNames("id")
		c.SetParamValues(bookingID.String())

		require.NoError(t, h.ChangeBookingStatus(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// Additional coverage tests
// ---------------------------------------------------------------------------

func TestBookingHandler_CreateBooking_Extra(t *testing.T) {
	t.Parallel()

	t.Run("invalid start_time returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		userID := uuid.New()
		svc := newBookingMock(t)
		h := handler.NewBookingHandler(svc, zap.NewNop())
		body := `{"parking_id":"` + parkingID.String() + `","user_id":"` + userID.String() + `","start_time":"not-a-time","end_time":"2026-04-13 12:00:00","total_price":30}`
		c, rec := jsonCtx(e, http.MethodPost, "/bookings", body)

		require.NoError(t, h.CreateBooking(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid end_time returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		userID := uuid.New()
		svc := newBookingMock(t)
		h := handler.NewBookingHandler(svc, zap.NewNop())
		body := `{"parking_id":"` + parkingID.String() + `","user_id":"` + userID.String() + `","start_time":"2026-04-13 10:00:00","end_time":"not-a-time","total_price":30}`
		c, rec := jsonCtx(e, http.MethodPost, "/bookings", body)

		require.NoError(t, h.CreateBooking(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid user_id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		svc := newBookingMock(t)
		h := handler.NewBookingHandler(svc, zap.NewNop())
		body := `{"parking_id":"` + parkingID.String() + `","user_id":"bad-uuid","start_time":"2026-04-13 10:00:00","end_time":"2026-04-13 12:00:00","total_price":30}`
		c, rec := jsonCtx(e, http.MethodPost, "/bookings", body)

		require.NoError(t, h.CreateBooking(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("RFC3339Nano timestamps accepted", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		userID := uuid.New()
		startTime := time.Date(2026, 4, 13, 10, 0, 0, 123000000, time.UTC)
		endTime := startTime.Add(2 * time.Hour)
		expected := validHandlerBooking(t)

		svc := newBookingMock(t)
		svc.EXPECT().
			CreateBooking(gomock.Any(), parkingID, userID, startTime, endTime, 30.0).
			Return(expected, nil)

		body := `{"parking_id":"` + parkingID.String() + `","user_id":"` + userID.String() + `","start_time":"` + startTime.Format(time.RFC3339Nano) + `","end_time":"` + endTime.Format(time.RFC3339Nano) + `","total_price":30}`
		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/bookings", body)

		require.NoError(t, h.CreateBooking(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
	})
}

func TestBookingHandler_GetBookingByID_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		bookingID := uuid.New()

		svc := newBookingMock(t)
		svc.EXPECT().
			GetBookingByID(gomock.Any(), bookingID).
			Return(nil, apperrs.ErrInternal("db", nil))

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/bookings/"+bookingID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(bookingID.String())

		require.NoError(t, h.GetBookingByID(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestBookingHandler_GetBookingsByUserID_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		svc := newBookingMock(t)
		svc.EXPECT().
			GetBookingsByUserID(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrInternal("db", nil))

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/bookings/user/"+userID.String(), `{}`)
		c.SetParamNames("user_id")
		c.SetParamValues(userID.String())

		require.NoError(t, h.GetBookingsByUserID(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestBookingHandler_GetAllBookings_Extra(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)

		svc := newBookingMock(t)
		svc.EXPECT().
			GetAllBookings(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrInternal("db", nil))

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/admin/bookings", `{"limit":20,"offset":5}`)

		require.NoError(t, h.GetAllBookings(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestBookingHandler_DeleteBooking_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		bookingID := uuid.New()

		svc := newBookingMock(t)
		svc.EXPECT().
			DeleteBooking(gomock.Any(), bookingID).
			Return(apperrs.ErrInternal("db", nil))

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/bookings/"+bookingID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(bookingID.String())

		require.NoError(t, h.DeleteBooking(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestBookingHandler_CancelBooking_Extra(t *testing.T) {
	t.Parallel()

	t.Run("invalid UUID returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		svc := newBookingMock(t)
		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/bookings/bad/cancel", "")
		c.SetParamNames("id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.CancelBooking(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("not found returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		bookingID := uuid.New()

		svc := newBookingMock(t)
		svc.EXPECT().
			ChangeBookingStatus(gomock.Any(), bookingID, string(entity.BookingStatusCancelled)).
			Return(apperrs.ErrBookingNotFound("not found"))

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/bookings/"+bookingID.String()+"/cancel", "")
		c.SetParamNames("id")
		c.SetParamValues(bookingID.String())

		require.NoError(t, h.CancelBooking(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		bookingID := uuid.New()

		svc := newBookingMock(t)
		svc.EXPECT().
			ChangeBookingStatus(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(apperrs.ErrInternal("db", nil))

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/bookings/"+bookingID.String()+"/cancel", "")
		c.SetParamNames("id")
		c.SetParamValues(bookingID.String())

		require.NoError(t, h.CancelBooking(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}


// ---------------------------------------------------------------------------
// BOOKING – validate error path (booking.go:229)
// echoNoValidator → c.Validate returns ErrValidatorNotRegistered (not *ValidationError)
// ---------------------------------------------------------------------------

func TestBookingHandler_GetAllBookings_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	svc := newBookingMock(t)
	h := handler.NewBookingHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodGet, "/admin/bookings", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	require.NoError(t, h.GetAllBookings(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}


// ---------------------------------------------------------------------------
// Booking – CreateBooking uuid.Parse paths via noopValidator
// ---------------------------------------------------------------------------

func TestBookingHandler_CreateBooking_InvalidParkingID_NoopValidator(t *testing.T) {
	t.Parallel()
	e := echoWithNoopValidator()
	svc := newBookingMock(t)
	h := handler.NewBookingHandler(svc, zap.NewNop())
	// valid user_id but bad parking_id
	body := `{"parking_id":"bad-uuid","user_id":"` + uuid.New().String() + `","start_time":"2026-04-13 10:00:00","end_time":"2026-04-13 12:00:00","total_price":30}`
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/bookings", body)
	require.NoError(t, h.CreateBooking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestBookingHandler_CreateBooking_InvalidUserID_NoopValidator(t *testing.T) {
	t.Parallel()
	e := echoWithNoopValidator()
	svc := newBookingMock(t)
	h := handler.NewBookingHandler(svc, zap.NewNop())
	// valid parking_id but bad user_id
	body := `{"parking_id":"` + uuid.New().String() + `","user_id":"bad-uuid","start_time":"2026-04-13 10:00:00","end_time":"2026-04-13 12:00:00","total_price":30}`
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/bookings", body)
	require.NoError(t, h.CreateBooking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// ---------------------------------------------------------------------------
// mapError via handler paths – non-AppError and empty-message AppError
// These are covered in internal_coverage_test.go via mapError directly,
// but also exercise handleError for completeness via a service mock.
// ---------------------------------------------------------------------------

func TestBookingHandler_GetBookingsByParkingID_PlainError(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t)
	parkingID := uuid.New()

	svc := newBookingMock(t)
	// Return a plain non-AppError – mapError should return 500 + genericInternalMessage
	svc.EXPECT().
		GetBookingsByParkingID(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil, errors.New("plain db error"))

	h := handler.NewBookingHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodGet, "/bookings/parking/"+parkingID.String(), `{"limit":10,"offset":5}`)
	c.SetParamNames("parking_id")
	c.SetParamValues(parkingID.String())

	require.NoError(t, h.GetBookingsByParkingID(c))
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Contains(t, rec.Body.String(), "internal server error")
}

// ---------------------------------------------------------------------------
// BOOKING – bind error paths (failingBinder)
// ---------------------------------------------------------------------------

func TestBookingHandler_GetBookingByID_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newBookingMock(t)
	h := handler.NewBookingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/bookings/"+uuid.New().String(), "")
	require.NoError(t, h.GetBookingByID(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestBookingHandler_GetBookingsByUserID_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newBookingMock(t)
	h := handler.NewBookingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/bookings/user/"+uuid.New().String(), "")
	require.NoError(t, h.GetBookingsByUserID(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestBookingHandler_GetBookingsByParkingID_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newBookingMock(t)
	h := handler.NewBookingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/bookings/parking/"+uuid.New().String(), "")
	require.NoError(t, h.GetBookingsByParkingID(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestBookingHandler_DeleteBooking_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newBookingMock(t)
	h := handler.NewBookingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodDelete, "/bookings/"+uuid.New().String(), "")
	require.NoError(t, h.DeleteBooking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestBookingHandler_CancelBooking_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newBookingMock(t)
	h := handler.NewBookingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPatch, "/bookings/"+uuid.New().String()+"/cancel", "")
	require.NoError(t, h.CancelBooking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestBookingHandler_GetAllBookings_BindError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	svc := newBookingMock(t)
	h := handler.NewBookingHandler(svc, zap.NewNop())
	// ?limit=not-a-number → bind error for uint64
	req := httptest.NewRequest(http.MethodGet, "/admin/bookings?limit=not-a-number", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	require.NoError(t, h.GetAllBookings(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestBookingHandler_CreateBooking_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newBookingMock(t)
	h := handler.NewBookingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/bookings", `{broken`)
	require.NoError(t, h.CreateBooking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestBookingHandler_ChangeBookingStatus_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newBookingMock(t)
	h := handler.NewBookingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPatch, "/bookings/"+uuid.New().String()+"/status", `{"status":"active"}`)
	require.NoError(t, h.ChangeBookingStatus(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}