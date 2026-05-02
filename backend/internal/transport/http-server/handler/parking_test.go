package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler/mocks"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/PureTeamLead/parkly/pkg/validation"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func newTestEcho(t *testing.T) *echo.Echo {
	t.Helper()
	e := echo.New()
	v, err := validation.NewValidator()
	require.NoError(t, err)
	e.Validator = v
	return e
}

func newValidatingEcho(t *testing.T) *echo.Echo {
	t.Helper()
	e := echo.New()
	v, err := validation.NewValidator()
	require.NoError(t, err)
	e.Validator = v
	return e
}

func jsonCtx(e *echo.Echo, method, path, body string) (echo.Context, *httptest.ResponseRecorder) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec), rec
}

func withAuth(c echo.Context, userID uuid.UUID, role string) {
	ctx := utils.WithUserID(c.Request().Context(), userID)
	ctx = utils.WithUserRole(ctx, role)
	c.SetRequest(c.Request().WithContext(ctx))
}

func validParkingEntity(ownerID uuid.UUID) *aggregate.Parking {
	rate := entity.ParkingRate{HourlyRate: ptrF(10.0), MinimumBookingDurationHours: 1}
	return &aggregate.Parking{
		ID:             entity.NewParkingID(),
		OwnerID:        entity.UserID(ownerID),
		Title:          "Test Parking",
		SpotType:       entity.SpotTypeDriveway,
		MaxVehicleSize: entity.VehicleSizeCompact,
		Rate:           rate,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
}

func validParkingDTO(ownerID uuid.UUID) *dto.Parking {
	return &dto.Parking{
		Parking: validParkingEntity(ownerID),
		Stats:   &dto.ParkingStats{RatingAvg: 4.5, RatingCount: 5, TotalBookings: 3},
	}
}

func validExploreParking(title string) *dto.ExploreParking {
	hourly := 10.0
	return &dto.ExploreParking{
		ID:      uuid.New().String(),
		Title:   title,
		Address: "123 Test St",
		Price:   &entity.ParkingRate{HourlyRate: &hourly, MinimumBookingDurationHours: 1},
		Stats:   &dto.ParkingStats{RatingAvg: 4.2, RatingCount: 3, TotalBookings: 1},
		Perks:   entity.NewParkingPerks(true, false, false, false, false),
	}
}

func ptrF(v float64) *float64 { return &v }

func newParkingMock(t *testing.T) *mocks.MockParkingService {
	t.Helper()
	return mocks.NewMockParkingService(gomock.NewController(t))
}

// ---------------------------------------------------------------------------
// GetSpot
// ---------------------------------------------------------------------------

func TestParkingHandler_GetSpot(t *testing.T) {
	t.Parallel()

	t.Run("success returns 200 with parking data", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		parkingID := uuid.New()
		expected := validParkingDTO(ownerID)

		svc := newParkingMock(t)
		svc.EXPECT().GetSpot(gomock.Any(), parkingID).Return(expected, nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/"+parkingID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.GetSpot(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("invalid UUID returns 400 without calling service", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newParkingMock(t)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/bad-uuid", "")
		c.SetParamNames("id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.GetSpot(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("not found returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()

		svc := newParkingMock(t)
		svc.EXPECT().
			GetSpot(gomock.Any(), parkingID).
			Return(nil, apperrs.ErrParkingNotFound("not found"))

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/"+parkingID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.GetSpot(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// ListParking (owner)
// ---------------------------------------------------------------------------

func TestParkingHandler_ListParking(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401 without calling service", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newParkingMock(t)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/owner", "")

		require.NoError(t, h.ListParking(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("success returns 200 with list", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()

		svc := newParkingMock(t)
		svc.EXPECT().
			ListSpots(gomock.Any(), ownerID, gomock.Any(), gomock.Any()).
			Return([]*dto.ExploreParking{validExploreParking("spot1")}, nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/owner", "{}")
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.ListParking(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()

		svc := newParkingMock(t)
		svc.EXPECT().
			ListSpots(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrInternal("db down", nil))

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/owner", "{}")
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.ListParking(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// CreateParkingListing
// ---------------------------------------------------------------------------

func TestParkingHandler_CreateParkingListing(t *testing.T) {
	t.Parallel()

	validBody := `{
		"title":"My Spot","address":"1 St","latitude":40.0,"longitude":-74.0,
		"spot_type":"driveway","max_vehicle_size":"compact",
		"hourly_rate":10.0,"minimum_booking_duration_hours":1
	}`

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newParkingMock(t)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/parkings", validBody)

		require.NoError(t, h.CreateParkingListing(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("validation failure returns 400 without calling service", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		ownerID := uuid.New()

		svc := newParkingMock(t)
		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/parkings", `{}`)
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.CreateParkingListing(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 201", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()

		svc := newParkingMock(t)
		svc.EXPECT().
			CreateListing(gomock.Any(), ownerID, gomock.Any()).
			Return(validParkingEntity(ownerID), nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/parkings", validBody)
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.CreateParkingListing(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("service validation error returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()

		svc := newParkingMock(t)
		svc.EXPECT().
			CreateListing(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrInvalidSpotType("invalid spot type"))

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/parkings", validBody)
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.CreateParkingListing(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// GetParking (owner)
// ---------------------------------------------------------------------------

func TestParkingHandler_GetParking(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newParkingMock(t)
		h := handler.NewParkingHandler(svc, zap.NewNop())
		pID := uuid.New()
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/owner/"+pID.String(), "")
		c.SetParamNames("parking_id")
		c.SetParamValues(pID.String())

		require.NoError(t, h.GetParking(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("non-owner receives 403", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		callerID := uuid.New()
		parkingID := uuid.New()

		svc := newParkingMock(t)
		svc.EXPECT().
			GetSpot(gomock.Any(), parkingID).
			Return(validParkingDTO(ownerID), nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/owner/"+parkingID.String(), "")
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())
		withAuth(c, callerID, string(entity.UserRoleRegular))

		require.NoError(t, h.GetParking(c))
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("owner receives 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		parkingID := uuid.New()

		svc := newParkingMock(t)
		svc.EXPECT().
			GetSpot(gomock.Any(), parkingID).
			Return(validParkingDTO(ownerID), nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/owner/"+parkingID.String(), "")
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.GetParking(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("admin receives 200 for any parking", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		adminID := uuid.New()
		parkingID := uuid.New()

		svc := newParkingMock(t)
		svc.EXPECT().
			GetSpot(gomock.Any(), parkingID).
			Return(validParkingDTO(ownerID), nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/owner/"+parkingID.String(), "")
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())
		withAuth(c, adminID, string(entity.AdminRole))

		require.NoError(t, h.GetParking(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// UpdateParkingDetails
// ---------------------------------------------------------------------------

func TestParkingHandler_UpdateParkingDetails(t *testing.T) {
	t.Parallel()

	t.Run("invalid UUID returns 400 without calling service", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newParkingMock(t)
		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/bad-id/details", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues("not-a-uuid")
		withAuth(c, uuid.New(), "normal_user")

		require.NoError(t, h.UpdateParkingDetails(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		svc := newParkingMock(t)
		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/"+parkingID.String()+"/details", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.UpdateParkingDetails(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		parkingID := uuid.New()

		svc := newParkingMock(t)
		svc.EXPECT().
			UpdateSpotDetails(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole), gomock.Any()).
			Return(nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/"+parkingID.String()+"/details", `{"title":"New Title"}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.UpdateParkingDetails(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service forbidden error returns 403", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		parkingID := uuid.New()

		svc := newParkingMock(t)
		svc.EXPECT().
			UpdateSpotDetails(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(apperrs.ErrNotOwner("not your parking"))

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/"+parkingID.String()+"/details", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())
		withAuth(c, ownerID, string(entity.UserRoleRegular))

		require.NoError(t, h.UpdateParkingDetails(c))
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// DeleteParking
// ---------------------------------------------------------------------------

func TestParkingHandler_DeleteParking(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		pID := uuid.New()
		svc := newParkingMock(t)
		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/parkings/owner/"+pID.String(), "")
		c.SetParamNames("parking_id")
		c.SetParamValues(pID.String())

		require.NoError(t, h.DeleteParking(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		parkingID := uuid.New()

		svc := newParkingMock(t)
		svc.EXPECT().
			DeleteParking(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole)).
			Return(nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/parkings/owner/"+parkingID.String(), "")
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.DeleteParking(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("not found returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		parkingID := uuid.New()

		svc := newParkingMock(t)
		svc.EXPECT().
			DeleteParking(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(apperrs.ErrParkingNotFound("not found"))

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/parkings/owner/"+parkingID.String(), "")
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.DeleteParking(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("forbidden returns 403", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		parkingID := uuid.New()

		svc := newParkingMock(t)
		svc.EXPECT().
			DeleteParking(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(apperrs.ErrNotOwner("not your parking"))

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/parkings/owner/"+parkingID.String(), "")
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())
		withAuth(c, ownerID, string(entity.UserRoleRegular))

		require.NoError(t, h.DeleteParking(c))
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
}
