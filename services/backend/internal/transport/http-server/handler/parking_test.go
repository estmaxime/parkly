package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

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

func newParkingFixture(t *testing.T, parkingID, ownerID uuid.UUID) *aggregate.Parking {
	t.Helper()
	description := "covered garage"
	hourly := 4.5
	location, err := entity.NewLocation("1 Market St", 37.79, -122.39)
	if err != nil {
		t.Fatalf("create location: %v", err)
	}
	rate, err := entity.NewParkingRates(1, &hourly, nil)
	if err != nil {
		t.Fatalf("create rate: %v", err)
	}
	rules, err := entity.NewAccessRules(false, false, false, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("create rules: %v", err)
	}
	parking, err := aggregate.NewParking(entity.UserID(ownerID), "Garage", &description, entity.SpotTypeGarage, entity.VehicleSizeSUV, &location, rules, rate)
	if err != nil {
		t.Fatalf("create parking fixture: %v", err)
	}
	parking.ID = entity.ParkingID(parkingID)
	return parking
}

func TestParkingHandlerServiceErrors(t *testing.T) {
	t.Parallel()
	ownerID := uuid.New()
	parkingID := uuid.New()
	serviceErr := apperrs.ErrInvalidInput("parking service failed", nil)
	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		paramName  string
		paramValue string
		auth       bool
		role       string
		run        func(*ParkingHandler, echo.Context) error
		setup      func(*handlermocks.MockParkingService)
	}{
		{
			name:   "count",
			method: http.MethodGet,
			target: "/admin/parkings/count",
			run:    (*ParkingHandler).CountParkings,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().CountParkings(gomock.Any()).Return(int64(0), serviceErr)
			},
		},
		{
			name:   "explore",
			method: http.MethodGet,
			target: "/parkings?latitude=37.79&longitude=-122.39",
			run:    (*ParkingHandler).ListExploreParking,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().ExploreList(gomock.Any(), gomock.Any(), uint64(50), uint64(0)).Return(nil, serviceErr)
			},
		},
		{
			name:       "get spot",
			method:     http.MethodGet,
			target:     "/parkings/" + parkingID.String(),
			paramName:  "id",
			paramValue: parkingID.String(),
			run:        (*ParkingHandler).GetSpot,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().GetSpot(gomock.Any(), parkingID).Return(nil, serviceErr)
			},
		},
		{
			name:   "create",
			method: http.MethodPost,
			target: "/parkings",
			body:   `{"title":"Garage","address":"1 Market St","latitude":37.79,"longitude":-122.39,"spot_type":"garage","max_vehicle_size":"suv","hourly_rate":4.5,"minimum_booking_duration_hours":1}`,
			auth:   true,
			role:   string(entity.OwnerRole),
			run:    (*ParkingHandler).CreateParkingListing,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().CreateListing(gomock.Any(), ownerID, gomock.Any()).Return(nil, serviceErr)
			},
		},
		{
			name:   "list owner",
			method: http.MethodGet,
			target: "/parkings/owner",
			auth:   true,
			role:   string(entity.OwnerRole),
			run:    (*ParkingHandler).ListParking,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().ListSpots(gomock.Any(), ownerID, uint64(10), uint64(0)).Return(nil, serviceErr)
			},
		},
		{
			name:   "list owner full",
			method: http.MethodGet,
			target: "/parkings/owner/full",
			auth:   true,
			role:   string(entity.OwnerRole),
			run:    (*ParkingHandler).ListOwnerParkingsFull,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().ListSpotsDetails(gomock.Any(), ownerID, uint64(10), uint64(0)).Return(nil, serviceErr)
			},
		},
		{
			name:       "get owner parking",
			method:     http.MethodGet,
			target:     "/parkings/owner/" + parkingID.String(),
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			auth:       true,
			role:       string(entity.OwnerRole),
			run:        (*ParkingHandler).GetParking,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().GetSpot(gomock.Any(), parkingID).Return(nil, serviceErr)
			},
		},
		{
			name:       "update details",
			method:     http.MethodPatch,
			target:     "/parkings/owner/" + parkingID.String() + "/details",
			body:       `{"title":"Updated Garage"}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			auth:       true,
			role:       string(entity.OwnerRole),
			run:        (*ParkingHandler).UpdateParkingDetails,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().UpdateSpotDetails(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole), gomock.Any()).Return(serviceErr)
			},
		},
		{
			name:       "update location",
			method:     http.MethodPatch,
			target:     "/parkings/owner/" + parkingID.String() + "/location",
			body:       `{"address":"2 Market St","latitude":37.8,"longitude":-122.4}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			auth:       true,
			role:       string(entity.OwnerRole),
			run:        (*ParkingHandler).UpdateParkingLocation,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().UpdateLocation(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole), gomock.Any()).Return(serviceErr)
			},
		},
		{
			name:       "update pricing",
			method:     http.MethodPatch,
			target:     "/parkings/owner/" + parkingID.String() + "/pricing",
			body:       `{"hourly_rate":5.5}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			auth:       true,
			role:       string(entity.OwnerRole),
			run:        (*ParkingHandler).UpdateParkingPricing,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().UpdatePricing(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole), gomock.Any()).Return(serviceErr)
			},
		},
		{
			name:       "update rules",
			method:     http.MethodPatch,
			target:     "/parkings/owner/" + parkingID.String() + "/rules",
			body:       `{"requires_entry_code":true,"entry_code":"1234"}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			auth:       true,
			role:       string(entity.OwnerRole),
			run:        (*ParkingHandler).UpdateParkingRules,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().UpdateRules(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole), gomock.Any()).Return(serviceErr)
			},
		},
		{
			name:       "delete",
			method:     http.MethodDelete,
			target:     "/parkings/owner/" + parkingID.String(),
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			auth:       true,
			role:       string(entity.OwnerRole),
			run:        (*ParkingHandler).DeleteParking,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().DeleteParking(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole)).Return(serviceErr)
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockParkingService(ctrl)
			testCase.setup(svc)
			_, c, rec := newJSONContext(t, testCase.method, testCase.target, testCase.body)
			if testCase.paramName != "" {
				setPathParam(c, testCase.paramName, testCase.paramValue)
			}
			if testCase.auth {
				withUser(c, ownerID, testCase.role)
			}
			h := NewParkingHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != "parking service failed" {
				t.Fatalf("expected service error message, got %q", got.Message)
			}
		})
	}
}

func newParkingDTOFixture(t *testing.T, parkingID, ownerID uuid.UUID) *appdto.Parking {
	t.Helper()
	return &appdto.Parking{
		Parking: newParkingFixture(t, parkingID, ownerID),
		Owner:   &appdto.ParkingOwner{ID: ownerID, Firstname: "Owner", Lastname: "One"},
		Stats:   appdto.NewParkingStats(4.8, 9, 12),
	}
}

func newExploreParkingFixture(t *testing.T, parkingID uuid.UUID) *appdto.ExploreParking {
	t.Helper()
	hourly := 4.5
	rate, err := entity.NewParkingRates(1, &hourly, nil)
	if err != nil {
		t.Fatalf("create rate: %v", err)
	}
	perks := entity.NewParkingPerks(true, true, true, false, true)
	item, err := appdto.NewExploreParking(parkingID.String(), "Garage", "1 Market St", 37.79, -122.39, rate, perks, appdto.NewParkingStats(4.8, 9, 12))
	if err != nil {
		t.Fatalf("create explore fixture: %v", err)
	}
	return item
}

func TestParkingHandlerSuccess(t *testing.T) {
	t.Parallel()
	ownerID := uuid.New()
	parkingID := uuid.New()
	parking := newParkingFixture(t, parkingID, ownerID)
	parkingDTO := newParkingDTOFixture(t, parkingID, ownerID)
	exploreParking := newExploreParkingFixture(t, parkingID)
	title := "Updated Garage"
	description := "updated"
	spotType := string(entity.SpotTypeGarage)
	maxVehicle := string(entity.VehicleSizeSUV)
	hourly := 5.5
	minDuration := 2
	noOvernight := true
	entryCode := "1234"

	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		paramName  string
		paramValue string
		auth       bool
		role       string
		run        func(*ParkingHandler, echo.Context) error
		setup      func(*handlermocks.MockParkingService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:   "count parkings",
			method: http.MethodGet,
			target: "/admin/parkings/count",
			run:    (*ParkingHandler).CountParkings,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().CountParkings(gomock.Any()).Return(int64(42), nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "Parkings count fetched",
		},
		{
			name:   "explore list",
			method: http.MethodGet,
			target: "/parkings?latitude=37.79&longitude=-122.39",
			run:    (*ParkingHandler).ListExploreParking,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().
					ExploreList(gomock.Any(), gomock.Any(), uint64(50), uint64(0)).
					Return([]*appdto.ExploreParking{exploreParking}, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "explore parkings fetched",
		},
		{
			name:       "get public spot",
			method:     http.MethodGet,
			target:     "/parkings/" + parkingID.String(),
			paramName:  "id",
			paramValue: parkingID.String(),
			run:        (*ParkingHandler).GetSpot,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().GetSpot(gomock.Any(), parkingID).Return(parkingDTO, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "public parking details fetched",
		},
		{
			name:   "create listing",
			method: http.MethodPost,
			target: "/parkings",
			body:   `{"title":"Garage","description":"covered garage","address":"1 Market St","latitude":37.79,"longitude":-122.39,"spot_type":"garage","max_vehicle_size":"suv","hourly_rate":4.5,"minimum_booking_duration_hours":1}`,
			auth:   true,
			role:   string(entity.OwnerRole),
			run:    (*ParkingHandler).CreateParkingListing,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().
					CreateListing(gomock.Any(), ownerID, gomock.Any()).
					Return(parking, nil)
			},
			wantStatus: http.StatusCreated,
			wantMsg:    "parking created",
		},
		{
			name:   "list owner parkings",
			method: http.MethodGet,
			target: "/parkings/owner",
			auth:   true,
			role:   string(entity.OwnerRole),
			run:    (*ParkingHandler).ListParking,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().
					ListSpots(gomock.Any(), ownerID, uint64(10), uint64(0)).
					Return([]*appdto.ExploreParking{exploreParking}, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "owner parkings fetched",
		},
		{
			name:   "list owner parkings with pagination",
			method: http.MethodGet,
			target: "/parkings/owner?limit=3&offset=2",
			auth:   true,
			role:   string(entity.OwnerRole),
			run:    (*ParkingHandler).ListParking,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().
					ListSpots(gomock.Any(), ownerID, uint64(3), uint64(2)).
					Return([]*appdto.ExploreParking{exploreParking}, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "owner parkings fetched",
		},
		{
			name:   "list owner full",
			method: http.MethodGet,
			target: "/parkings/owner/full",
			auth:   true,
			role:   string(entity.OwnerRole),
			run:    (*ParkingHandler).ListOwnerParkingsFull,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().
					ListSpotsDetails(gomock.Any(), ownerID, uint64(10), uint64(0)).
					Return([]*appdto.Parking{parkingDTO}, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "owner full parkings fetched",
		},
		{
			name:   "list owner full with pagination",
			method: http.MethodGet,
			target: "/parkings/owner/full?limit=3&offset=2",
			auth:   true,
			role:   string(entity.OwnerRole),
			run:    (*ParkingHandler).ListOwnerParkingsFull,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().
					ListSpotsDetails(gomock.Any(), ownerID, uint64(3), uint64(2)).
					Return([]*appdto.Parking{parkingDTO}, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "owner full parkings fetched",
		},
		{
			name:       "get owner parking",
			method:     http.MethodGet,
			target:     "/parkings/owner/" + parkingID.String(),
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			auth:       true,
			role:       string(entity.OwnerRole),
			run:        (*ParkingHandler).GetParking,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().GetSpot(gomock.Any(), parkingID).Return(parkingDTO, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "owner parking details fetched",
		},
		{
			name:       "get owner parking forbidden",
			method:     http.MethodGet,
			target:     "/parkings/owner/" + parkingID.String(),
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			auth:       true,
			role:       string(entity.OwnerRole),
			run:        (*ParkingHandler).GetParking,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().GetSpot(gomock.Any(), parkingID).Return(newParkingDTOFixture(t, parkingID, uuid.New()), nil)
			},
			wantStatus: http.StatusForbidden,
			wantMsg:    "you do not own this parking listing",
		},
		{
			name:       "update details",
			method:     http.MethodPatch,
			target:     "/parkings/owner/" + parkingID.String() + "/details",
			body:       `{"title":"Updated Garage","description":"updated","spot_type":"garage","max_vehicle_size":"suv"}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			auth:       true,
			role:       string(entity.OwnerRole),
			run:        (*ParkingHandler).UpdateParkingDetails,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().
					UpdateSpotDetails(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole), appdto.UpdateDetailsInput{
						Title:          &title,
						Description:    &description,
						SpotType:       &spotType,
						MaxVehicleSize: &maxVehicle,
					}).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "parking details updated",
		},
		{
			name:       "update location",
			method:     http.MethodPatch,
			target:     "/parkings/owner/" + parkingID.String() + "/location",
			body:       `{"address":"2 Market St","latitude":37.8,"longitude":-122.4}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			auth:       true,
			role:       string(entity.OwnerRole),
			run:        (*ParkingHandler).UpdateParkingLocation,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().
					UpdateLocation(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole), appdto.LocationInput{Address: "2 Market St", Latitude: 37.8, Longitude: -122.4}).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "parking location updated",
		},
		{
			name:       "update pricing",
			method:     http.MethodPatch,
			target:     "/parkings/owner/" + parkingID.String() + "/pricing",
			body:       `{"hourly_rate":5.5,"minimum_booking_duration_hours":2}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			auth:       true,
			role:       string(entity.OwnerRole),
			run:        (*ParkingHandler).UpdateParkingPricing,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().
					UpdatePricing(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole), appdto.UpdatePricingInput{HourlyRate: &hourly, MinimumBookingDurationHours: &minDuration}).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "parking pricing updated",
		},
		{
			name:       "update rules",
			method:     http.MethodPatch,
			target:     "/parkings/owner/" + parkingID.String() + "/rules",
			body:       `{"no_overnight_parking":true,"requires_entry_code":true,"entry_code":"1234"}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			auth:       true,
			role:       string(entity.OwnerRole),
			run:        (*ParkingHandler).UpdateParkingRules,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().
					UpdateRules(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole), appdto.UpdateRulesInput{NoOvernightParking: &noOvernight, RequiresEntryCode: &noOvernight, EntryCode: &entryCode}).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "parking rules updated",
		},
		{
			name:       "delete parking",
			method:     http.MethodDelete,
			target:     "/parkings/owner/" + parkingID.String(),
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			auth:       true,
			role:       string(entity.OwnerRole),
			run:        (*ParkingHandler).DeleteParking,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().
					DeleteParking(gomock.Any(), ownerID, parkingID, string(entity.OwnerRole)).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "parking deleted",
		},
		{
			name:       "admin delete parking",
			method:     http.MethodDelete,
			target:     "/admin/parkings/" + parkingID.String(),
			paramName:  "id",
			paramValue: parkingID.String(),
			auth:       true,
			role:       string(entity.AdminRole),
			run:        (*ParkingHandler).AdminDeleteParking,
			setup: func(svc *handlermocks.MockParkingService) {
				svc.EXPECT().
					DeleteParking(gomock.Any(), ownerID, parkingID, string(entity.AdminRole)).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "parking deleted",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockParkingService(ctrl)
			testCase.setup(svc)
			_, c, rec := newJSONContext(t, testCase.method, testCase.target, testCase.body)
			if testCase.paramName != "" {
				setPathParam(c, testCase.paramName, testCase.paramValue)
			}
			if testCase.auth {
				withUser(c, ownerID, testCase.role)
			}
			h := NewParkingHandler(svc, zap.NewNop())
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

func newParkingDTOWithEntryCodeFixture(t *testing.T, parkingID, ownerID uuid.UUID, entryCode string) *appdto.Parking {
	t.Helper()

	parkingDTO := newParkingDTOFixture(t, parkingID, ownerID)

	rules, err := entity.NewAccessRules(false, false, true, nil, nil, &entryCode, nil)
	if err != nil {
		t.Fatalf("create rules: %v", err)
	}

	parkingDTO.Parking.Rules = rules

	return parkingDTO
}

func decodeAttachedObject(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var body struct {
		Attached map[string]any `json:"attached"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v; body=%s", err, rec.Body.String())
	}

	if body.Attached == nil {
		t.Fatalf("expected an attached object, body=%s", rec.Body.String())
	}

	return body.Attached
}

func TestParkingHandlerEntryCodeVisibility(t *testing.T) {
	t.Parallel()

	const entryCode = "4821"

	ownerID := uuid.New()
	parkingID := uuid.New()

	testCases := []struct {
		name          string
		target        string
		paramName     string
		auth          bool
		run           func(*ParkingHandler, echo.Context) error
		wantEntryCode bool
	}{
		{
			name:          "public detail omits entry code",
			target:        "/parkings/" + parkingID.String(),
			paramName:     "id",
			run:           (*ParkingHandler).GetSpot,
			wantEntryCode: false,
		},
		{
			name:          "owner detail keeps entry code",
			target:        "/parkings/owner/" + parkingID.String(),
			paramName:     "parking_id",
			auth:          true,
			run:           (*ParkingHandler).GetParking,
			wantEntryCode: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockParkingService(ctrl)
			svc.EXPECT().
				GetSpot(gomock.Any(), parkingID).
				Return(newParkingDTOWithEntryCodeFixture(t, parkingID, ownerID, entryCode), nil)

			_, c, rec := newJSONContext(t, http.MethodGet, testCase.target, "")
			setPathParam(c, testCase.paramName, parkingID.String())

			if testCase.auth {
				withUser(c, ownerID, string(entity.OwnerRole))
			}

			h := NewParkingHandler(svc, zap.NewNop())

			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}

			if rec.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d body=%s", http.StatusOK, rec.Code, rec.Body.String())
			}

			attached := decodeAttachedObject(t, rec)
			if attached["requires_entry_code"] != true {
				t.Fatalf("expected requires_entry_code true, got %v", attached["requires_entry_code"])
			}

			got, present := attached["entry_code"]
			if !testCase.wantEntryCode {
				if present {
					t.Fatalf("expected no entry_code in the response, got %v", got)
				}

				return
			}

			if got != entryCode {
				t.Fatalf("expected entry_code %q, got %v", entryCode, got)
			}
		})
	}
}

func TestParkingHandlerUnauthorized(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
		run  func(*ParkingHandler, echo.Context) error
		body string
	}{
		{name: "create", run: (*ParkingHandler).CreateParkingListing, body: `{"title":"Garage","address":"1 Market St","latitude":37.79,"longitude":-122.39,"spot_type":"garage","max_vehicle_size":"suv","hourly_rate":4.5,"minimum_booking_duration_hours":1}`},
		{name: "list owner", run: (*ParkingHandler).ListParking},
		{name: "list owner full", run: (*ParkingHandler).ListOwnerParkingsFull},
		{name: "update details", run: (*ParkingHandler).UpdateParkingDetails, body: `{}`},
		{name: "update location", run: (*ParkingHandler).UpdateParkingLocation, body: `{}`},
		{name: "update pricing", run: (*ParkingHandler).UpdateParkingPricing, body: `{}`},
		{name: "update rules", run: (*ParkingHandler).UpdateParkingRules, body: `{}`},
		{name: "delete", run: (*ParkingHandler).DeleteParking},
		{name: "admin delete", run: (*ParkingHandler).AdminDeleteParking},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockParkingService(ctrl)
			_, c, rec := newJSONContext(t, http.MethodPost, "/parkings", testCase.body)
			h := NewParkingHandler(svc, zap.NewNop())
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

func TestParkingHandlerValidationErrors(t *testing.T) {
	t.Parallel()
	ownerID := uuid.New()
	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		paramName  string
		paramValue string
		auth       bool
		run        func(*ParkingHandler, echo.Context) error
	}{
		{name: "explore missing coordinates", method: http.MethodGet, target: "/parkings", run: (*ParkingHandler).ListExploreParking},
		{name: "get spot invalid id", method: http.MethodGet, target: "/parkings/bad", paramName: "id", paramValue: "bad", run: (*ParkingHandler).GetSpot},
		{name: "create invalid body", method: http.MethodPost, target: "/parkings", body: `{}`, run: (*ParkingHandler).CreateParkingListing},
		{name: "list owner invalid query", method: http.MethodGet, target: "/parkings/owner?limit=0", auth: true, run: (*ParkingHandler).ListParking},
		{name: "list owner full invalid query", method: http.MethodGet, target: "/parkings/owner/full?limit=0", auth: true, run: (*ParkingHandler).ListOwnerParkingsFull},
		{name: "get owner invalid id", method: http.MethodGet, target: "/parkings/owner/bad", paramName: "parking_id", paramValue: "bad", run: (*ParkingHandler).GetParking},
		{name: "update details invalid body", method: http.MethodPatch, target: "/parkings/owner/bad/details", body: `{}`, paramName: "parking_id", paramValue: "bad", auth: true, run: (*ParkingHandler).UpdateParkingDetails},
		{name: "update location invalid body", method: http.MethodPatch, target: "/parkings/owner/bad/location", body: `{}`, paramName: "parking_id", paramValue: "bad", auth: true, run: (*ParkingHandler).UpdateParkingLocation},
		{name: "update pricing invalid body", method: http.MethodPatch, target: "/parkings/owner/bad/pricing", body: `{"hourly_rate":0}`, paramName: "parking_id", paramValue: "bad", auth: true, run: (*ParkingHandler).UpdateParkingPricing},
		{name: "update rules invalid body", method: http.MethodPatch, target: "/parkings/owner/bad/rules", body: `{"entry_code":""}`, paramName: "parking_id", paramValue: "bad", auth: true, run: (*ParkingHandler).UpdateParkingRules},
		{name: "delete invalid id", method: http.MethodDelete, target: "/parkings/owner/bad", paramName: "parking_id", paramValue: "bad", auth: true, run: (*ParkingHandler).DeleteParking},
		{name: "admin delete invalid id", method: http.MethodDelete, target: "/admin/parkings/bad", paramName: "id", paramValue: "bad", auth: true, run: (*ParkingHandler).AdminDeleteParking},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockParkingService(ctrl)
			_, c, rec := newJSONContext(t, testCase.method, testCase.target, testCase.body)
			if testCase.paramName != "" {
				setPathParam(c, testCase.paramName, testCase.paramValue)
			}
			if testCase.auth {
				withUser(c, ownerID, string(entity.OwnerRole))
			}
			h := NewParkingHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
			}
		})
	}
}
