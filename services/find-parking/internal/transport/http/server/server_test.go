package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/httpserver/httpservertest"

	"github.com/estmaxime/parkly/services/find-parking/internal/api"
	"github.com/estmaxime/parkly/services/find-parking/internal/domain/entity"
	"github.com/estmaxime/parkly/services/find-parking/internal/service"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/dto"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/errs"
	"github.com/estmaxime/parkly/services/find-parking/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/find-parking/internal/transport/http/oapi"
	"github.com/estmaxime/parkly/services/find-parking/internal/transport/http/server"
	handlermocks "github.com/estmaxime/parkly/services/find-parking/mocks/handler"
	repomocks "github.com/estmaxime/parkly/services/find-parking/mocks/repository"
)

const (
	searchPath = "/v1/search/parkings"
	// point is the only query a search needs.
	point = "latitude=50.4501&longitude=30.5234"
	// window is a valid availability window.
	window = "&start_time=2026-12-20T09:00:00%2B02:00&end_time=2026-12-20T18:00:00%2B02:00"
)

func testConfig() httpserver.Config {
	return httpserver.Config{
		Host: "127.0.0.1", Port: "0", RWTimeout: time.Second, IdleTimeout: time.Second, BodyLimit: "64K",
		CORS: httpserver.CORSConfig{
			AllowedOrigins: []string{"*"}, AllowedMethods: []string{"GET"}, AllowedHeaders: []string{"Content-Type"},
			ExposedHeaders: []string{"X-Request-ID"}, AllowCredentials: false, MaxAgeSeconds: 0,
		},
	}
}

func newServer(t *testing.T, h oapi.StrictServerInterface) *echo.Echo {
	t.Helper()

	e, err := server.New(testConfig(), zap.NewNop(), h)
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	return e
}

type fixture struct {
	e      *echo.Echo
	search *handlermocks.MockSearchService
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	search := handlermocks.NewMockSearchService(gomock.NewController(t))

	return fixture{e: newServer(t, handler.New(search)), search: search}
}

func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	return rec
}

func expectProblem(t *testing.T, rec *httptest.ResponseRecorder, status int) string {
	t.Helper()

	if rec.Code != status {
		t.Fatalf("expected %d, got %d: %s", status, rec.Code, rec.Body.String())
	}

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

func ptr[T any](v T) *T { return &v }

// defaultQuery is what a search with only a point asks the service for: the
// spec's defaults filled in.
func defaultQuery() dto.SearchQuery {
	return dto.SearchQuery{
		Latitude: 50.4501, Longitude: 30.5234, RadiusM: 1200,
		Text: nil, SpotTypes: nil, VehicleSizes: nil, MinHourlyPrice: nil, MaxHourlyPrice: nil,
		StartTime: nil, EndTime: nil,
		SortBy: dto.SortByDistance, Desc: false, Limit: 20, Offset: 0,
	}
}

// TestAccess pins the operations that run without an access token: all of
// them, since search is public.
func TestAccess(t *testing.T) {
	t.Parallel()

	spec, err := oapi.GetSpec()
	if err != nil {
		t.Fatalf("GetSpec: %v", err)
	}

	httpservertest.AssertAccess(t, newFixture(t).e, spec, []string{"searchParkings"})
}

// TestValidatorFillsDefaults checks that the request validator writes the
// spec's query defaults into the request before the generated binder reads
// it, so the handler's own fallbacks (convert.go) aren't what applies them.
func TestValidatorFillsDefaults(t *testing.T) {
	t.Parallel()

	spec, err := oapi.GetSpec()
	if err != nil {
		t.Fatalf("GetSpec: %v", err)
	}

	middlewares, err := httpserver.OperationMiddlewares(spec, nil)
	if err != nil {
		t.Fatalf("OperationMiddlewares: %v", err)
	}

	var seen url.Values

	e := echo.New()
	e.GET(searchPath, func(c echo.Context) error {
		seen = c.QueryParams()

		return c.NoContent(http.StatusNoContent)
	}, middlewares["searchParkings"]...)

	if rec := get(t, e, searchPath+"?"+point); rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", rec.Code, rec.Body.String())
	}

	for name, want := range map[string]string{
		"radius_m": "1200", "sort_by": "distance", "desc": "false", "limit": "20", "offset": "0",
	} {
		if got := seen.Get(name); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

func TestSearchParkings(t *testing.T) {
	t.Parallel()

	t.Run("applies the spec's defaults", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.search.EXPECT().Search(gomock.Any(), defaultQuery()).Return(nil, nil)

		rec := get(t, f.e, searchPath+"?"+point)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}

		if got := strings.TrimSpace(rec.Body.String()); got != `{"items":[]}` {
			t.Fatalf("an empty page must be an empty list, got %s", got)
		}
	})

	t.Run("passes every parameter on", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)

		want := dto.SearchQuery{
			Latitude: -33.8688, Longitude: 151.2093, RadiusM: 5000,
			Text:           ptr("covered garage"),
			SpotTypes:      []entity.SpotType{entity.SpotTypeGarage, entity.SpotTypeElectricVehicle},
			VehicleSizes:   []entity.VehicleSize{entity.VehicleSizeCompact, entity.VehicleSizeSUV},
			MinHourlyPrice: ptr(1.5), MaxHourlyPrice: ptr(4.0),
			StartTime: ptr(time.Date(2026, 12, 20, 9, 0, 0, 0, time.FixedZone("", 2*3600))),
			EndTime:   ptr(time.Date(2026, 12, 20, 18, 0, 0, 0, time.FixedZone("", 2*3600))),
			SortBy:    dto.SortByPrice, Desc: true, Limit: 5, Offset: 10,
		}

		f.search.EXPECT().Search(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ any, got dto.SearchQuery) ([]dto.ParkingSummary, error) {
				if !got.StartTime.Equal(*want.StartTime) || !got.EndTime.Equal(*want.EndTime) {
					t.Errorf("window: got %v..%v, want %v..%v", got.StartTime, got.EndTime, want.StartTime, want.EndTime)
				}

				got.StartTime, got.EndTime = want.StartTime, want.EndTime
				if !gomock.Eq(want).Matches(got) {
					t.Errorf("query:\n got %+v\nwant %+v", got, want)
				}

				return nil, nil
			})

		rec := get(t, f.e, searchPath+"?latitude=-33.8688&longitude=151.2093&radius_m=5000&q=covered%20garage"+
			"&spot_type=garage,electric_vehicle&vehicle_size=compact,suv&min_hourly_price=1.5&max_hourly_price=4"+
			window+"&sort_by=price&desc=true&limit=5&offset=10")
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("answers in the spec's shape", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)

		id, secondID, photoID := uuid.New(), uuid.New(), uuid.New()
		f.search.EXPECT().Search(gomock.Any(), gomock.Any()).Return([]dto.ParkingSummary{{
			ID: id, Title: "Khreshchatyk garage",
			Location:       entity.Location{Address: "22 Khreshchatyk St, Kyiv", Latitude: 50.4505, Longitude: 30.524},
			SpotType:       entity.SpotTypeGarage,
			MaxVehicleSize: entity.VehicleSizeSUV,
			Rate:           entity.ParkingRate{HourlyRate: ptr(3.5), DailyRate: nil, MinimumBookingDurationHours: 2},
			RatingAverage:  ptr(4.6), RatingCount: 12,
			Perks:         entity.ParkingPerks{EasyAccess: true, Safe: false, AccurateListing: false, GreatHost: true, Clean: false},
			TotalBookings: 37, CoverPhotoID: &photoID, DistanceM: 60,
		}, {
			ID: secondID, Title: "Opera street spot",
			Location:       entity.Location{Address: "50 Volodymyrska St", Latitude: 50.4467, Longitude: 30.5135},
			SpotType:       entity.SpotTypeStreet,
			MaxVehicleSize: entity.VehicleSizeCompact,
			Rate:           entity.ParkingRate{HourlyRate: nil, DailyRate: ptr(24.0), MinimumBookingDurationHours: 1},
			RatingAverage:  nil, RatingCount: 0, Perks: entity.ParkingPerks{},
			TotalBookings: 0, CoverPhotoID: nil, DistanceM: 797,
		}}, nil)

		rec := get(t, f.e, searchPath+"?"+point)
		if rec.Code != http.StatusOK || rec.Header().Get(echo.HeaderContentType) != echo.MIMEApplicationJSON {
			t.Fatalf("expected 200 JSON, got %d %q: %s", rec.Code, rec.Header().Get(echo.HeaderContentType), rec.Body.String())
		}

		want := `{"items":[` +
			`{"cover_photo_id":"` + photoID.String() + `","distance_m":60,"id":"` + id.String() + `",` +
			`"location":{"address":"22 Khreshchatyk St, Kyiv","latitude":50.4505,"longitude":30.524},` +
			`"max_vehicle_size":"suv","pricing":{"daily_rate":null,"hourly_rate":3.5,"minimum_booking_duration_hours":2},` +
			`"rating":{"average":4.6,"count":12},` +
			`"review_tags":{"accurate_listing":false,"clean":false,"easy_access":true,"great_host":true,"safe":false},` +
			`"spot_type":"garage","title":"Khreshchatyk garage","total_bookings":37},` +
			`{"cover_photo_id":null,"distance_m":797,"id":"` + secondID.String() + `",` +
			`"location":{"address":"50 Volodymyrska St","latitude":50.4467,"longitude":30.5135},` +
			`"max_vehicle_size":"compact","pricing":{"daily_rate":24,"hourly_rate":null,"minimum_booking_duration_hours":1},` +
			`"rating":{"average":null,"count":0},` +
			`"review_tags":{"accurate_listing":false,"clean":false,"easy_access":false,"great_host":false,"safe":false},` +
			`"spot_type":"street","title":"Opera street spot","total_bookings":0}]}`

		if got := strings.TrimSpace(rec.Body.String()); got != want {
			t.Fatalf("body:\n got %s\nwant %s", got, want)
		}
	})

	for name, query := range map[string]string{
		"missing latitude":       "longitude=30.5234",
		"latitude out of range":  "latitude=91&longitude=30.5234",
		"radius of zero":         point + "&radius_m=0",
		"radius over 50 km":      point + "&radius_m=50001",
		"limit over 100":         point + "&limit=101",
		"limit of zero":          point + "&limit=0",
		"negative offset":        point + "&offset=-1",
		"unknown vehicle size":   point + "&vehicle_size=compact,bus",
		"unknown spot type":      point + "&spot_type=garage,roof",
		"repeated spot type":     point + "&spot_type=garage,garage",
		"text over 100 chars":    point + "&q=" + strings.Repeat("a", 101),
		"negative price":         point + "&min_hourly_price=-1",
		"unknown sort":           point + "&sort_by=nearest",
		"start time not RFC3339": point + "&start_time=tomorrow&end_time=2026-12-20T18:00:00Z",
	} {
		t.Run(name+" is rejected before the service", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			expectProblem(t, get(t, f.e, searchPath+"?"+query), http.StatusBadRequest)
		})
	}

	t.Run("service rejection is a 400 with its message", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.search.EXPECT().Search(gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrInvalidInput("Send start_time and end_time together, or neither.", nil))

		detail := expectProblem(t, get(t, f.e, searchPath+"?"+point+"&start_time=2026-12-20T09:00:00Z"), http.StatusBadRequest)
		if detail != "Send start_time and end_time together, or neither." {
			t.Fatalf("unexpected detail %q", detail)
		}
	})

	t.Run("unavailable dependency is a 503 with its message", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.search.EXPECT().Search(gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrDependencyUnavailable("Try again later.", errors.New("dial 10.0.0.7: refused")))

		detail := expectProblem(t, get(t, f.e, searchPath+"?"+point+window), http.StatusServiceUnavailable)
		if detail != "Try again later." {
			t.Fatalf("unexpected detail %q", detail)
		}
	})

	t.Run("internal error hides the cause", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.search.EXPECT().Search(gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrInternal("an unexpected error occurred", errors.New("connection refused 10.0.0.7")))

		detail := expectProblem(t, get(t, f.e, searchPath+"?"+point), http.StatusInternalServerError)
		if strings.Contains(detail, "10.0.0.7") {
			t.Fatalf("internal cause leaked: %q", detail)
		}
	})

	t.Run("unknown route is a 404 problem", func(t *testing.T) {
		t.Parallel()

		expectProblem(t, get(t, newFixture(t).e, "/v1/search/nothing"), http.StatusNotFound)
	})
}

// unavailableConn is a connection to a service that is down.
type unavailableConn struct {
	grpc.ClientConnInterface
}

func (unavailableConn) Invoke(context.Context, string, any, any, ...grpc.CallOption) error {
	return status.Error(codes.Unavailable, "connection refused")
}

// TestSearchParkingsWithoutBookingPayment runs the real service and gRPC client
// while booking-payment is down.
func TestSearchParkingsWithoutBookingPayment(t *testing.T) {
	t.Parallel()

	newServerWithService := func(t *testing.T) (*echo.Echo, *repomocks.MockSearchRepository) {
		t.Helper()

		repo := repomocks.NewMockSearchRepository(gomock.NewController(t))
		bookingPayment := api.NewBookingPaymentClient(unavailableConn{})
		search := service.NewSearchService(repo, bookingPayment, nil)

		return newServer(t, handler.New(search)), repo
	}

	t.Run("a time window is a 503", func(t *testing.T) {
		t.Parallel()

		e, _ := newServerWithService(t) // the repository is never called
		expectProblem(t, get(t, e, searchPath+"?"+point+window), http.StatusServiceUnavailable)
	})

	t.Run("a search without a window still answers", func(t *testing.T) {
		t.Parallel()

		e, repo := newServerWithService(t)
		repo.EXPECT().Search(gomock.Any(), defaultQuery(), gomock.Nil()).Return(nil, nil)

		if rec := get(t, e, searchPath+"?"+point); rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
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
