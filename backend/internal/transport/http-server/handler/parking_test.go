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

// Ensure unused imports don't break the build — these are used in test helpers
var _ = strings.NewReader
var _ = time.Now
var _ aggregate.Parking
var _ = utils.WithUserID
var _ = validation.NewValidator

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

// ---------------------------------------------------------------------------
// CountParkings
// ---------------------------------------------------------------------------

func TestParkingHandler_CountParkings(t *testing.T) {
	t.Parallel()

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newParkingMock(t)
		svc.EXPECT().CountParkings(gomock.Any()).Return(int64(42), nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/admin/parkings/count", "")

		require.NoError(t, h.CountParkings(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), "42")
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newParkingMock(t)
		svc.EXPECT().CountParkings(gomock.Any()).Return(int64(0), apperrs.ErrInternal("db", nil))

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/admin/parkings/count", "")

		require.NoError(t, h.CountParkings(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// ListExploreParking
// ---------------------------------------------------------------------------

func TestParkingHandler_ListExploreParking(t *testing.T) {
	t.Parallel()

	t.Run("validation failure missing required lat/lng returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		svc := newParkingMock(t)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings", "")

		require.NoError(t, h.ListExploreParking(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newParkingMock(t)
		svc.EXPECT().
			ExploreList(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]*dto.ExploreParking{validExploreParking("spot1")}, nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		req := httptest.NewRequest(http.MethodGet, "/parkings?latitude=1.0&longitude=2.0", nil)
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		require.NoError(t, h.ListExploreParking(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newParkingMock(t)
		svc.EXPECT().
			ExploreList(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrInternal("db", nil))

		h := handler.NewParkingHandler(svc, zap.NewNop())
		req := httptest.NewRequest(http.MethodGet, "/parkings?latitude=1.0&longitude=2.0", nil)
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		require.NoError(t, h.ListExploreParking(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// ListOwnerParkingsFull
// ---------------------------------------------------------------------------

func TestParkingHandler_ListOwnerParkingsFull(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newParkingMock(t)
		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/owner/full", "")

		require.NoError(t, h.ListOwnerParkingsFull(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		svc := newParkingMock(t)
		svc.EXPECT().
			ListSpotsDetails(gomock.Any(), ownerID, gomock.Any(), gomock.Any()).
			Return([]*dto.Parking{validParkingDTO(ownerID)}, nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/owner/full", "")
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.ListOwnerParkingsFull(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		svc := newParkingMock(t)
		svc.EXPECT().
			ListSpotsDetails(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrInternal("db", nil))

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/owner/full", "")
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.ListOwnerParkingsFull(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// UpdateParkingLocation
// ---------------------------------------------------------------------------

func TestParkingHandler_UpdateParkingLocation(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		svc := newParkingMock(t)
		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/"+parkingID.String()+"/location", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.UpdateParkingLocation(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("invalid UUID returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newParkingMock(t)
		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/not-a-uuid/location", `{}`)
		withAuth(c, uuid.New(), string(entity.OwnerRole))
		c.SetParamNames("parking_id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.UpdateParkingLocation(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		parkingID := uuid.New()
		svc := newParkingMock(t)
		svc.EXPECT().
			UpdateLocation(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole), gomock.Any()).
			Return(nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		body := `{"address":"123 St","latitude":40.0,"longitude":-70.0}`
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/"+parkingID.String()+"/location", body)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.UpdateParkingLocation(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service error returns 403", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		parkingID := uuid.New()
		svc := newParkingMock(t)
		svc.EXPECT().
			UpdateLocation(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(apperrs.ErrNotOwner("not owner"))

		h := handler.NewParkingHandler(svc, zap.NewNop())
		body := `{"address":"123 St","latitude":40.0,"longitude":-70.0}`
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/"+parkingID.String()+"/location", body)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.UpdateParkingLocation(c))
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// UpdateParkingPricing
// ---------------------------------------------------------------------------

func TestParkingHandler_UpdateParkingPricing(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		svc := newParkingMock(t)
		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/"+parkingID.String()+"/pricing", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.UpdateParkingPricing(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("invalid UUID returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newParkingMock(t)
		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/not-a-uuid/pricing", `{}`)
		withAuth(c, uuid.New(), string(entity.OwnerRole))
		c.SetParamNames("parking_id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.UpdateParkingPricing(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		parkingID := uuid.New()
		svc := newParkingMock(t)
		svc.EXPECT().
			UpdatePricing(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole), gomock.Any()).
			Return(nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/"+parkingID.String()+"/pricing", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.UpdateParkingPricing(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service error returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		parkingID := uuid.New()
		svc := newParkingMock(t)
		svc.EXPECT().
			UpdatePricing(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(apperrs.ErrInvalidParkingPricing("bad"))

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/"+parkingID.String()+"/pricing", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.UpdateParkingPricing(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// UpdateParkingRules
// ---------------------------------------------------------------------------

func TestParkingHandler_UpdateParkingRules(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		svc := newParkingMock(t)
		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/"+parkingID.String()+"/rules", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.UpdateParkingRules(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("invalid UUID returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newParkingMock(t)
		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/not-a-uuid/rules", `{}`)
		withAuth(c, uuid.New(), string(entity.OwnerRole))
		c.SetParamNames("parking_id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.UpdateParkingRules(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		parkingID := uuid.New()
		svc := newParkingMock(t)
		svc.EXPECT().
			UpdateRules(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole), gomock.Any()).
			Return(nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/"+parkingID.String()+"/rules", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.UpdateParkingRules(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service error returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		ownerID := uuid.New()
		parkingID := uuid.New()
		svc := newParkingMock(t)
		svc.EXPECT().
			UpdateRules(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(apperrs.ErrParkingNotFound("not found"))

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/owner/"+parkingID.String()+"/rules", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())
		withAuth(c, ownerID, string(entity.OwnerRole))

		require.NoError(t, h.UpdateParkingRules(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// AdminDeleteParking
// ---------------------------------------------------------------------------

func TestParkingHandler_AdminDeleteParking(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		svc := newParkingMock(t)
		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/admin/parkings/"+parkingID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.AdminDeleteParking(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("invalid id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newParkingMock(t)
		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/admin/parkings/not-a-uuid", "")
		withAuth(c, uuid.New(), string(entity.AdminRole))
		c.SetParamNames("id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.AdminDeleteParking(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		adminID := uuid.New()
		parkingID := uuid.New()
		svc := newParkingMock(t)
		svc.EXPECT().
			DeleteParking(gomock.Any(), adminID, parkingID, string(entity.AdminRole)).
			Return(nil)

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/admin/parkings/"+parkingID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(parkingID.String())
		withAuth(c, adminID, string(entity.AdminRole))

		require.NoError(t, h.AdminDeleteParking(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("not found returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		adminID := uuid.New()
		parkingID := uuid.New()
		svc := newParkingMock(t)
		svc.EXPECT().
			DeleteParking(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(apperrs.ErrParkingNotFound("not found"))

		h := handler.NewParkingHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/admin/parkings/"+parkingID.String(), "")
		c.SetParamNames("id")
		c.SetParamValues(parkingID.String())
		withAuth(c, adminID, string(entity.AdminRole))

		require.NoError(t, h.AdminDeleteParking(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// PARKING – bind error paths
// ---------------------------------------------------------------------------

func TestParkingHandler_GetParking_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	parkingID := uuid.New()
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/parkings/owner/"+parkingID.String(), "")
	withAuth(c, uuid.New(), string(entity.OwnerRole))
	require.NoError(t, h.GetParking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingHandler_DeleteParking_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodDelete, "/parkings/owner/"+uuid.New().String(), "")
	withAuth(c, uuid.New(), string(entity.OwnerRole))
	require.NoError(t, h.DeleteParking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingHandler_AdminDeleteParking_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodDelete, "/admin/parkings/"+uuid.New().String(), "")
	withAuth(c, uuid.New(), string(entity.AdminRole))
	require.NoError(t, h.AdminDeleteParking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingHandler_CreateParkingListing_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/parkings", `{broken`)
	withAuth(c, uuid.New(), string(entity.OwnerRole))
	require.NoError(t, h.CreateParkingListing(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingHandler_UpdateParkingDetails_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPatch, "/parkings/owner/"+uuid.New().String()+"/details", `{broken`)
	withAuth(c, uuid.New(), string(entity.OwnerRole))
	require.NoError(t, h.UpdateParkingDetails(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingHandler_UpdateParkingLocation_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPatch, "/parkings/owner/"+uuid.New().String()+"/location", `{broken`)
	withAuth(c, uuid.New(), string(entity.OwnerRole))
	require.NoError(t, h.UpdateParkingLocation(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingHandler_UpdateParkingPricing_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPatch, "/parkings/owner/"+uuid.New().String()+"/pricing", `{broken`)
	withAuth(c, uuid.New(), string(entity.OwnerRole))
	require.NoError(t, h.UpdateParkingPricing(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingHandler_UpdateParkingRules_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPatch, "/parkings/owner/"+uuid.New().String()+"/rules", `{broken`)
	withAuth(c, uuid.New(), string(entity.OwnerRole))
	require.NoError(t, h.UpdateParkingRules(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// ---------------------------------------------------------------------------
// PARKING – validate error (no validator registered → fallback path)
// ---------------------------------------------------------------------------

func TestParkingHandler_ListParking_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	ownerID := uuid.New()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/parkings/owner", "{}")
	withAuth(c, ownerID, string(entity.OwnerRole))
	require.NoError(t, h.ListParking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingHandler_ListOwnerParkingsFull_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	ownerID := uuid.New()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/parkings/owner/full", "")
	withAuth(c, ownerID, string(entity.OwnerRole))
	require.NoError(t, h.ListOwnerParkingsFull(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingHandler_GetParking_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	ownerID := uuid.New()
	parkingID := uuid.New()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/parkings/owner/"+parkingID.String(), "")
	c.SetParamNames("parking_id")
	c.SetParamValues(parkingID.String())
	withAuth(c, ownerID, string(entity.OwnerRole))
	require.NoError(t, h.GetParking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingHandler_DeleteParking_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	ownerID := uuid.New()
	parkingID := uuid.New()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodDelete, "/parkings/owner/"+parkingID.String(), "")
	c.SetParamNames("parking_id")
	c.SetParamValues(parkingID.String())
	withAuth(c, ownerID, string(entity.OwnerRole))
	require.NoError(t, h.DeleteParking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// ---------------------------------------------------------------------------
// PARKING – limit/offset non-nil branches (ListParking & ListOwnerParkingsFull)
// ---------------------------------------------------------------------------

func TestParkingHandler_ListParking_WithLimitOffset(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t)
	ownerID := uuid.New()
	svc := newParkingMock(t)
	svc.EXPECT().
		ListSpots(gomock.Any(), ownerID, uint64(10), uint64(5)).
		Return([]*dto.ExploreParking{validExploreParking("spot1")}, nil)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodGet, "/parkings/owner?limit=10&offset=5", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	withAuth(c, ownerID, string(entity.OwnerRole))
	require.NoError(t, h.ListParking(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestParkingHandler_ListOwnerParkingsFull_WithLimitOffset(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t)
	ownerID := uuid.New()
	svc := newParkingMock(t)
	svc.EXPECT().
		ListSpotsDetails(gomock.Any(), ownerID, uint64(10), uint64(5)).
		Return([]*dto.Parking{validParkingDTO(ownerID)}, nil)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodGet, "/parkings/owner/full?limit=10&offset=5", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	withAuth(c, ownerID, string(entity.OwnerRole))
	require.NoError(t, h.ListOwnerParkingsFull(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

// ---------------------------------------------------------------------------
// PARKING – ListExploreParking bind error (parking.go:95)
// ---------------------------------------------------------------------------

func TestParkingHandler_ListExploreParking_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/parkings/explore", "")
	require.NoError(t, h.ListExploreParking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// PARKING – ListExploreParking ToApplicationFilter error (parking.go:103)
// end_time before start_time triggers errEndBeforeStart.
func TestParkingHandler_ListExploreParking_TimeRangeError(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t)
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodGet,
		"/parkings/explore?latitude=1.0&longitude=1.0&start_time=2026-01-02T00:00:00Z&end_time=2026-01-01T00:00:00Z",
		nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	require.NoError(t, h.ListExploreParking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// PARKING – GetSpot bind error (parking.go:131)
func TestParkingHandler_GetSpot_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/parkings/"+uuid.New().String(), "")
	require.NoError(t, h.GetSpot(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// PARKING – ListParking bind error (parking.go:250)
func TestParkingHandler_ListParking_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	ownerID := uuid.New()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/parkings/owner", "")
	withAuth(c, ownerID, string(entity.OwnerRole))
	require.NoError(t, h.ListParking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// PARKING – ListOwnerParkingsFull bind error (parking.go:295)
func TestParkingHandler_ListOwnerParkingsFull_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	ownerID := uuid.New()
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/parkings/owner/full", "")
	withAuth(c, ownerID, string(entity.OwnerRole))
	require.NoError(t, h.ListOwnerParkingsFull(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// ---------------------------------------------------------------------------
// Parking – GetParking invalid UUID without auth (validate error first)
// ---------------------------------------------------------------------------

func TestParkingHandler_GetParking_InvalidUUID_NoValidator(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t) // has validator with uuid tag
	svc := newParkingMock(t)
	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodGet, "/parkings/owner/not-a-uuid", "")
	c.SetParamNames("parking_id")
	c.SetParamValues("not-a-uuid")
	withAuth(c, uuid.New(), string(entity.OwnerRole))
	require.NoError(t, h.GetParking(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// ---------------------------------------------------------------------------
// Parking – GetParking service error (not found)
// ---------------------------------------------------------------------------

func TestParkingHandler_GetParking_ServiceError(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t)
	parkingID := uuid.New()
	ownerID := uuid.New()

	svc := newParkingMock(t)
	svc.EXPECT().
		GetSpot(gomock.Any(), parkingID).
		Return(nil, apperrs.ErrParkingNotFound("not found"))

	h := handler.NewParkingHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodGet, "/parkings/owner/"+parkingID.String(), "")
	c.SetParamNames("parking_id")
	c.SetParamValues(parkingID.String())
	withAuth(c, ownerID, string(entity.OwnerRole))

	require.NoError(t, h.GetParking(c))
	assert.Equal(t, http.StatusNotFound, rec.Code)
}
