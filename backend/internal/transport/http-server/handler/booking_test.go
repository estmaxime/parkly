package handler_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestBookingHandler_CreateBooking(t *testing.T) {
	t.Parallel()

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		h := handler.NewBookingHandler(&mocks.FakeBookingService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/bookings", `{}`)

		require.NoError(t, h.CreateBooking(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid parking id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		h := handler.NewBookingHandler(&mocks.FakeBookingService{}, zap.NewNop())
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

		svc := &mocks.FakeBookingService{
			CreateBookingFn: func(_ context.Context, gotParkingID, gotUserID uuid.UUID, gotStart, gotEnd time.Time, totalPrice float64) (*aggregate.Booking, error) {
				assert.Equal(t, parkingID, gotParkingID)
				assert.Equal(t, userID, gotUserID)
				assert.Equal(t, startTime, gotStart)
				assert.Equal(t, endTime, gotEnd)
				assert.Equal(t, 30.0, totalPrice)
				return expected, nil
			},
		}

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

		svc := &mocks.FakeBookingService{
			CreateBookingFn: func(_ context.Context, _, _ uuid.UUID, _, _ time.Time, _ float64) (*aggregate.Booking, error) {
				return nil, apperrs.NewAppError("invalid booking payload", apperrs.ErrorValidationFailed, nil)
			},
		}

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

		svc := &mocks.FakeBookingService{
			CreateBookingFn: func(_ context.Context, gotParkingID, gotUserID uuid.UUID, gotStart, gotEnd time.Time, totalPrice float64) (*aggregate.Booking, error) {
				assert.Equal(t, parkingID, gotParkingID)
				assert.Equal(t, userID, gotUserID)
				assert.Equal(t, startTime, gotStart)
				assert.Equal(t, endTime, gotEnd)
				assert.Equal(t, 30.0, totalPrice)
				return expected, nil
			},
		}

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
		h := handler.NewBookingHandler(&mocks.FakeBookingService{}, zap.NewNop())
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

		svc := &mocks.FakeBookingService{
			GetBookingByIDFn: func(_ context.Context, bookingID uuid.UUID) (*aggregate.Booking, error) {
				assert.Equal(t, booking.ID.UUID(), bookingID)
				return booking, nil
			},
		}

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

		svc := &mocks.FakeBookingService{
			GetBookingByIDFn: func(_ context.Context, _ uuid.UUID) (*aggregate.Booking, error) {
				return nil, apperrs.ErrBookingNotFound("not found")
			},
		}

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
		h := handler.NewBookingHandler(&mocks.FakeBookingService{}, zap.NewNop())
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

		svc := &mocks.FakeBookingService{
			GetBookingsByUserIDFn: func(_ context.Context, gotUserID uuid.UUID, limit, offset uint64) ([]*aggregate.Booking, error) {
				assert.Equal(t, userID, gotUserID)
				assert.Equal(t, uint64(10), limit)
				assert.Equal(t, uint64(5), offset)
				return bookings, nil
			},
		}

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
		h := handler.NewBookingHandler(&mocks.FakeBookingService{}, zap.NewNop())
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

		svc := &mocks.FakeBookingService{
			GetBookingsByParkingIDFn: func(_ context.Context, gotParkingID uuid.UUID, limit, offset uint64) ([]*aggregate.Booking, error) {
				assert.Equal(t, parkingID, gotParkingID)
				assert.Equal(t, uint64(10), limit)
				assert.Equal(t, uint64(5), offset)
				return bookings, nil
			},
		}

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

		svc := &mocks.FakeBookingService{
			GetBookingsByParkingIDFn: func(_ context.Context, _ uuid.UUID, _, _ uint64) ([]*aggregate.Booking, error) {
				return nil, apperrs.ErrInternal("db down", nil)
			},
		}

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
	svc := &mocks.FakeBookingService{
		GetAllBookingsFn: func(_ context.Context, filter *appdto.BookingFilter, limit, offset uint64) ([]*aggregate.Booking, error) {
			assert.Nil(t, filter)
			assert.Equal(t, uint64(20), limit)
			assert.Equal(t, uint64(5), offset)
			return bookings, nil
		},
	}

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
		h := handler.NewBookingHandler(&mocks.FakeBookingService{}, zap.NewNop())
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
		svc := &mocks.FakeBookingService{
			DeleteBookingFn: func(_ context.Context, id uuid.UUID) error {
				assert.Equal(t, bookingID, id)
				return nil
			},
		}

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
		svc := &mocks.FakeBookingService{
			DeleteBookingFn: func(_ context.Context, _ uuid.UUID) error {
				return apperrs.ErrBookingNotFound("not found")
			},
		}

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
	svc := &mocks.FakeBookingService{
		ChangeBookingStatusFn: func(_ context.Context, id uuid.UUID, status string) error {
			assert.Equal(t, bookingID, id)
			assert.Equal(t, string(entity.BookingStatusCancelled), status)
			return nil
		},
	}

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
		h := handler.NewBookingHandler(&mocks.FakeBookingService{}, zap.NewNop())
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
		h := handler.NewBookingHandler(&mocks.FakeBookingService{}, zap.NewNop())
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
		svc := &mocks.FakeBookingService{
			ChangeBookingStatusFn: func(_ context.Context, id uuid.UUID, status string) error {
				assert.Equal(t, bookingID, id)
				assert.Equal(t, string(entity.BookingStatusActive), status)
				return nil
			},
		}

		h := handler.NewBookingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/bookings/"+bookingID.String()+"/status", `{"status":"active"}`)
		c.SetParamNames("id")
		c.SetParamValues(bookingID.String())

		require.NoError(t, h.ChangeBookingStatus(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}
