package server_test

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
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

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/http/oapi"
	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/http/server"
	handlermocks "github.com/estmaxime/parkly/services/parking-operation/mocks/handler"
)

const createBody = `{
	"title": "Garage on Khreshchatyk",
	"location": {"address": "12 Khreshchatyk St", "latitude": 50.45, "longitude": 30.52},
	"spot_type": "garage",
	"max_vehicle_size": "suv",
	"pricing": {"hourly_rate": 3.5, "minimum_booking_duration_hours": 2},
	"rules": {"no_overnight_parking": false, "requires_call_before_arrival": false, "requires_entry_code": true, "entry_code": "1234"}
}`

type user struct {
	id    uuid.UUID
	token string
}

type fixture struct {
	e        *echo.Echo
	listings *handlermocks.MockListingService
	photos   *handlermocks.MockPhotoService
	reviews  *handlermocks.MockReviewService
	owner    user
	driver   user
	admin    user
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

	newUser := func(role auth.Role) user {
		id := uuid.New()

		token, signErr := signer.Sign(id, role)
		if signErr != nil {
			t.Fatalf("Sign: %v", signErr)
		}

		return user{id: id, token: token}
	}

	ctrl := gomock.NewController(t)
	f := fixture{
		e:        nil,
		listings: handlermocks.NewMockListingService(ctrl),
		photos:   handlermocks.NewMockPhotoService(ctrl),
		reviews:  handlermocks.NewMockReviewService(ctrl),
		owner:    newUser(auth.RoleOwner),
		driver:   newUser(auth.RoleUser),
		admin:    newUser(auth.RoleAdmin),
	}

	cfg := httpserver.Config{
		Host: "127.0.0.1", Port: "0", RWTimeout: time.Second, IdleTimeout: time.Second, BodyLimit: "2M",
		CORS: httpserver.CORSConfig{
			AllowedOrigins: []string{"*"}, AllowedMethods: []string{"GET"}, AllowedHeaders: []string{"Authorization"},
			ExposedHeaders: []string{"X-Request-ID"}, AllowCredentials: false, MaxAgeSeconds: 0,
		},
	}

	f.e, err = server.New(cfg, zap.NewNop(), verifier, handler.New(f.listings, f.photos, f.reviews))
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	return f
}

func (f fixture) do(t *testing.T, method, target, token, body string) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequestWithContext(t.Context(), method, target, reader)
	if body != "" {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}

	return f.serve(req, token)
}

func (f fixture) serve(req *http.Request, token string) *httptest.ResponseRecorder {
	if token != "" {
		req.Header.Set(echo.HeaderAuthorization, "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	f.e.ServeHTTP(rec, req)

	return rec
}

// image is one part of a multipart upload; an empty contentType leaves the header out.
type image struct {
	contentType string
	data        string
}

func (f fixture) upload(t *testing.T, target, token string, images ...image) *httptest.ResponseRecorder {
	t.Helper()

	var buf bytes.Buffer

	w := multipart.NewWriter(&buf)

	for i, img := range images {
		header := textproto.MIMEHeader{}
		header.Set("Content-Disposition", `form-data; name="images"; filename="p`+string(rune('a'+i))+`.png"`)

		if img.contentType != "" {
			header.Set("Content-Type", img.contentType)
		}

		part, err := w.CreatePart(header)
		if err != nil {
			t.Fatalf("CreatePart: %v", err)
		}

		if _, err := part.Write([]byte(img.data)); err != nil {
			t.Fatalf("write part: %v", err)
		}
	}

	if err := w.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, target, &buf)
	req.Header.Set(echo.HeaderContentType, w.FormDataContentType())

	return f.serve(req, token)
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

func newParking(ownerID uuid.UUID, withCode bool) *dto.Parking {
	hourly := 3.5
	rules := &entity.AccessRules{RequiresEntryCode: true}

	if withCode {
		code := "1234"
		rules.EntryCode = &code
	}

	return &dto.Parking{
		Parking: &aggregate.Parking{
			ID:             entity.ParkingID(uuid.New()),
			OwnerID:        entity.UserID(ownerID),
			Title:          "Garage on Khreshchatyk",
			Location:       &entity.Location{Address: "12 Khreshchatyk St", Latitude: 50.45, Longitude: 30.52},
			SpotType:       entity.SpotTypeGarage,
			MaxVehicleSize: entity.VehicleSizeSUV,
			Rate:           entity.ParkingRate{HourlyRate: &hourly, MinimumBookingDurationHours: 2},
			Rules:          rules,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
		Stats:    &dto.ParkingStats{RatingAvg: nil, RatingCount: 0, TotalBookings: 0},
		PhotoIDs: nil,
	}
}

func newPhoto(parkingID uuid.UUID, sortOrder int) *aggregate.ParkingPhoto {
	id := uuid.New()

	return &aggregate.ParkingPhoto{
		ID:        id,
		ParkingID: entity.ParkingID(parkingID),
		Photo:     &entity.Photo{ID: id, ContentType: "image/png", StorageKey: "parkings/x/y.png"},
		IsCover:   sortOrder == 1,
		SortOrder: sortOrder,
	}
}

func newReview(parkingID, userID uuid.UUID) *aggregate.Review {
	return &aggregate.Review{
		ID:        entity.ReviewID(uuid.New()),
		ParkingID: entity.ParkingID(parkingID),
		UserID:    entity.UserID(userID),
		Rating:    5,
		Perks:     entity.ParkingPerks{Safe: true},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func parkingPath(id uuid.UUID) string { return "/v1/parkings/" + id.String() }

func photoPath(parkingID, photoID uuid.UUID) string {
	return parkingPath(parkingID) + "/photos/" + photoID.String()
}

// TestAccess pins the operations that run without an access token (only
// getParking, whose token is optional) and checks that every other route
// answers 401 without one.
func TestAccess(t *testing.T) {
	t.Parallel()

	spec, err := oapi.GetSpec()
	if err != nil {
		t.Fatalf("GetSpec: %v", err)
	}

	f := newFixture(t)
	f.listings.EXPECT().GetParking(gomock.Any(), gomock.Any(), nil).
		Return(nil, errs.ErrParkingNotFound("not found")).AnyTimes()

	httpservertest.AssertAccess(t, f.e, spec, []string{"getParking"})
}

func TestUnknownRouteIsProblem(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	expectProblem(t, f.do(t, http.MethodGet, "/v1/nothing-here", "", ""), http.StatusNotFound)
}

func TestCreateParking(t *testing.T) {
	t.Parallel()

	t.Run("creates the caller's listing", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.listings.EXPECT().CreateListing(gomock.Any(), f.owner.id, gomock.Any()).
			DoAndReturn(func(_ any, ownerID uuid.UUID, in dto.CreateListingInput) (*dto.Parking, error) {
				if in.Title != "Garage on Khreshchatyk" || in.SpotType != "garage" || *in.Pricing.HourlyRate != 3.5 ||
					in.Pricing.DailyRate != nil || in.Rules.EntryCode == nil || *in.Rules.EntryCode != "1234" {
					t.Errorf("unexpected input %+v", in)
				}

				return newParking(ownerID, true), nil
			})

		rec := f.do(t, http.MethodPost, "/v1/parkings", f.owner.token, createBody)
		expectStatus(t, rec, http.StatusCreated)

		got := decode[oapi.Parking](t, rec)
		if got.OwnerId != f.owner.id || got.Rating.Average != nil || got.PhotoIds == nil || len(got.PhotoIds) != 0 {
			t.Fatalf("unexpected listing %+v", got)
		}

		if !strings.Contains(rec.Body.String(), `"average":null`) || !strings.Contains(rec.Body.String(), `"photo_ids":[]`) {
			t.Fatalf("null average and empty photo list must be explicit: %s", rec.Body.String())
		}
	})

	t.Run("needs a token", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodPost, "/v1/parkings", "", createBody), http.StatusUnauthorized)
	})

	for name, body := range map[string]string{
		"latitude out of range": strings.Replace(createBody, `"latitude": 50.45`, `"latitude": 91`, 1),
		"unknown spot type":     strings.Replace(createBody, `"garage"`, `"roof"`, 1),
		"zero hourly rate":      strings.Replace(createBody, `"hourly_rate": 3.5`, `"hourly_rate": 0`, 1),
		"missing title":         strings.Replace(createBody, `"title": "Garage on Khreshchatyk",`, ``, 1),
		"not json":              `{"title":`,
	} {
		t.Run(name+" is rejected before the service", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			expectProblem(t, f.do(t, http.MethodPost, "/v1/parkings", f.owner.token, body), http.StatusBadRequest)
		})
	}

	t.Run("domain rejection is a 400 with its message", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.listings.EXPECT().CreateListing(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrInvalidParkingPricing("invalid pricing: daily rate too low", errors.New("x")))

		detail := expectProblem(t, f.do(t, http.MethodPost, "/v1/parkings", f.owner.token, createBody), http.StatusBadRequest)
		if detail != "invalid pricing: daily rate too low" {
			t.Fatalf("unexpected detail %q", detail)
		}
	})
}

func TestListMyParkings(t *testing.T) {
	t.Parallel()

	t.Run("lists the caller's listings with the default page", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.listings.EXPECT().ListOwnerParkings(gomock.Any(), f.owner.id, uint64(20), uint64(0)).
			Return([]*dto.Parking{newParking(f.owner.id, true)}, nil)

		rec := f.do(t, http.MethodGet, "/v1/parkings/mine", f.owner.token, "")
		expectStatus(t, rec, http.StatusOK)

		if got := decode[oapi.ParkingList](t, rec); len(got.Items) != 1 || got.Items[0].OwnerId != f.owner.id {
			t.Fatalf("unexpected list %+v", got)
		}
	})

	t.Run("passes the page through", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.listings.EXPECT().ListOwnerParkings(gomock.Any(), f.owner.id, uint64(5), uint64(10)).Return(nil, nil)

		rec := f.do(t, http.MethodGet, "/v1/parkings/mine?limit=5&offset=10", f.owner.token, "")
		expectStatus(t, rec, http.StatusOK)

		if !strings.Contains(rec.Body.String(), `"items":[]`) {
			t.Fatalf("expected an empty items array, got %s", rec.Body.String())
		}
	})

	t.Run("limit above 100 is rejected", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodGet, "/v1/parkings/mine?limit=101", f.owner.token, ""), http.StatusBadRequest)
	})
}

func TestGetParking(t *testing.T) {
	t.Parallel()

	t.Run("anonymous caller is nil and gets a null entry code", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		p := newParking(f.owner.id, false)
		f.listings.EXPECT().GetParking(gomock.Any(), p.Parking.ID.UUID(), nil).Return(p, nil)

		rec := f.do(t, http.MethodGet, parkingPath(p.Parking.ID.UUID()), "", "")
		expectStatus(t, rec, http.StatusOK)

		if !strings.Contains(rec.Body.String(), `"entry_code":null`) {
			t.Fatalf("expected a null entry code, got %s", rec.Body.String())
		}
	})

	t.Run("signed-in caller is passed with id and role", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		p := newParking(f.owner.id, true)
		f.listings.EXPECT().GetParking(gomock.Any(), p.Parking.ID.UUID(), &service.Caller{UserID: f.owner.id, Role: auth.RoleOwner}).
			Return(p, nil)

		rec := f.do(t, http.MethodGet, parkingPath(p.Parking.ID.UUID()), f.owner.token, "")
		expectStatus(t, rec, http.StatusOK)

		if got := decode[oapi.Parking](t, rec); got.Rules.EntryCode == nil || *got.Rules.EntryCode != "1234" {
			t.Fatalf("expected the entry code, got %+v", got.Rules)
		}
	})

	t.Run("invalid token is 401 even though the token is optional", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodGet, parkingPath(uuid.New()), "not-a-jwt", ""), http.StatusUnauthorized)
	})

	t.Run("bad id is 400", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodGet, "/v1/parkings/42", "", ""), http.StatusBadRequest)
	})

	t.Run("missing listing is 404", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.listings.EXPECT().GetParking(gomock.Any(), gomock.Any(), nil).Return(nil, errs.ErrParkingNotFound("not found"))

		expectProblem(t, f.do(t, http.MethodGet, parkingPath(uuid.New()), "", ""), http.StatusNotFound)
	})
}

func TestUpdateParking(t *testing.T) {
	t.Parallel()

	const body = `{"pricing": {"daily_rate": 20}, "rules": {"entry_code": "9999"}}`

	t.Run("passes only the sent fields", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		p := newParking(f.owner.id, true)
		caller := service.Caller{UserID: f.owner.id, Role: auth.RoleOwner}
		f.listings.EXPECT().UpdateParking(gomock.Any(), caller, p.Parking.ID.UUID(), gomock.Any()).
			DoAndReturn(func(_ any, _ service.Caller, _ uuid.UUID, in dto.UpdateListingInput) (*dto.Parking, error) {
				if in.Title != nil || in.Location != nil || in.Description != nil || in.SpotType != nil {
					t.Errorf("unsent fields were set: %+v", in)
				}

				if in.Pricing == nil || in.Pricing.DailyRate == nil || *in.Pricing.DailyRate != 20 ||
					in.Pricing.HourlyRate != nil || in.Pricing.MinimumBookingDurationHours != nil {
					t.Errorf("unexpected pricing %+v", in.Pricing)
				}

				if in.Rules == nil || in.Rules.EntryCode == nil || *in.Rules.EntryCode != "9999" || in.Rules.RequiresEntryCode != nil {
					t.Errorf("unexpected rules %+v", in.Rules)
				}

				return p, nil
			})

		expectStatus(t, f.do(t, http.MethodPatch, parkingPath(p.Parking.ID.UUID()), f.owner.token, body), http.StatusOK)
	})

	t.Run("someone else's listing is 403", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.listings.EXPECT().UpdateParking(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrNotOwner("only the listing's owner or an admin can change it"))

		expectProblem(t, f.do(t, http.MethodPatch, parkingPath(uuid.New()), f.driver.token, body), http.StatusForbidden)
	})

	for name, bad := range map[string]string{
		"empty body":          `{}`,
		"empty pricing":       `{"pricing": {}}`,
		"minimum hours zero":  `{"pricing": {"minimum_booking_duration_hours": 0}}`,
		"bad removal time":    `{"rules": {"overnight_removal_time": "25:00"}}`,
		"entry code too long": `{"rules": {"entry_code": "` + strings.Repeat("1", 65) + `"}}`,
	} {
		t.Run(name+" is rejected before the service", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			expectProblem(t, f.do(t, http.MethodPatch, parkingPath(uuid.New()), f.owner.token, bad), http.StatusBadRequest)
		})
	}

	t.Run("needs a token", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodPatch, parkingPath(uuid.New()), "", body), http.StatusUnauthorized)
	})

	t.Run("concurrent update is 409", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.listings.EXPECT().UpdateParking(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrConcurrentUpdate("try again", errors.New("40P01")))

		expectProblem(t, f.do(t, http.MethodPatch, parkingPath(uuid.New()), f.owner.token, body), http.StatusConflict)
	})
}

func TestDeleteParking(t *testing.T) {
	t.Parallel()

	t.Run("deletes", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		id := uuid.New()
		f.listings.EXPECT().DeleteParking(gomock.Any(), service.Caller{UserID: f.owner.id, Role: auth.RoleOwner}, id).Return(nil)

		expectStatus(t, f.do(t, http.MethodDelete, parkingPath(id), f.owner.token, ""), http.StatusNoContent)
	})

	t.Run("not the owner is 403", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.listings.EXPECT().DeleteParking(gomock.Any(), gomock.Any(), gomock.Any()).Return(errs.ErrNotOwner("no"))

		expectProblem(t, f.do(t, http.MethodDelete, parkingPath(uuid.New()), f.driver.token, ""), http.StatusForbidden)
	})
}

func TestAdmin(t *testing.T) {
	t.Parallel()

	t.Run("admin counts listings", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.listings.EXPECT().CountParkings(gomock.Any()).Return(int64(7), nil)

		rec := f.do(t, http.MethodGet, "/v1/admin/parkings/count", f.admin.token, "")
		expectStatus(t, rec, http.StatusOK)

		if got := decode[oapi.Count](t, rec); got.Count != 7 {
			t.Fatalf("expected 7, got %d", got.Count)
		}
	})

	t.Run("admin deletes any listing", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		id := uuid.New()
		f.listings.EXPECT().DeleteParking(gomock.Any(), service.Caller{UserID: f.admin.id, Role: auth.RoleAdmin}, id).Return(nil)

		expectStatus(t, f.do(t, http.MethodDelete, "/v1/admin/parkings/"+id.String(), f.admin.token, ""), http.StatusNoContent)
	})

	for name, u := range map[string]func(f fixture) user{
		"driver": func(f fixture) user { return f.driver },
		"owner":  func(f fixture) user { return f.owner },
	} {
		t.Run(name+" is 403 on admin operations", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			expectProblem(t, f.do(t, http.MethodGet, "/v1/admin/parkings/count", u(f).token, ""), http.StatusForbidden)
			expectProblem(t, f.do(t, http.MethodDelete, "/v1/admin/parkings/"+uuid.NewString(), u(f).token, ""), http.StatusForbidden)
		})
	}
}

func TestUploadParkingPhotos(t *testing.T) {
	t.Parallel()

	target := func(id uuid.UUID) string { return parkingPath(id) + "/photos" }

	t.Run("uploads every image with its content type", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		id := uuid.New()
		f.photos.EXPECT().BulkUploadPhotos(gomock.Any(), service.Caller{UserID: f.owner.id, Role: auth.RoleOwner}, id, gomock.Any()).
			DoAndReturn(func(_ any, _ service.Caller, _ uuid.UUID, in []dto.PhotoUploadInput) ([]*aggregate.ParkingPhoto, error) {
				if len(in) != 2 || in[0].ContentType != "image/png" || in[1].ContentType != "image/jpeg" {
					t.Errorf("unexpected inputs %+v", in)
				}

				if data, err := io.ReadAll(in[0].Body); err != nil || string(data) != "png-bytes" {
					t.Errorf("unexpected body %q: %v", data, err)
				}

				return []*aggregate.ParkingPhoto{newPhoto(id, 1), newPhoto(id, 2)}, nil
			})

		rec := f.upload(t, target(id), f.owner.token, image{"image/png", "png-bytes"}, image{"image/jpeg", "jpg"})
		expectStatus(t, rec, http.StatusCreated)

		if got := decode[oapi.ParkingPhotoList](t, rec); len(got.Items) != 2 || !got.Items[0].IsCover || got.Items[1].SortOrder != 2 {
			t.Fatalf("unexpected photos %+v", got)
		}
	})

	t.Run("no images is 400", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.upload(t, target(uuid.New()), f.owner.token), http.StatusBadRequest)
	})

	t.Run("more than 10 images is 400", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)

		images := make([]image, 11)
		for i := range images {
			images[i] = image{"image/png", "x"}
		}

		expectProblem(t, f.upload(t, target(uuid.New()), f.owner.token, images...), http.StatusBadRequest)
	})

	t.Run("image without a content type is 400", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.upload(t, target(uuid.New()), f.owner.token, image{"", "x"}), http.StatusBadRequest)
	})

	t.Run("full listing is 409", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.photos.EXPECT().BulkUploadPhotos(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrMaxPhotosReached("a parking holds at most 10 photos"))

		expectProblem(t, f.upload(t, target(uuid.New()), f.owner.token, image{"image/png", "x"}), http.StatusConflict)
	})

	t.Run("not the owner is 403", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.photos.EXPECT().BulkUploadPhotos(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrNotOwner("no"))

		expectProblem(t, f.upload(t, target(uuid.New()), f.driver.token, image{"image/png", "x"}), http.StatusForbidden)
	})
}

func TestPhotoUploadURLAndConfirm(t *testing.T) {
	t.Parallel()

	t.Run("returns an upload url", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		parkingID, photoID := uuid.New(), uuid.New()
		f.photos.EXPECT().UploadPhotoURL(gomock.Any(), gomock.Any(), parkingID, "image/webp").Return("https://s3/upload", photoID, nil)

		rec := f.do(t, http.MethodPost, parkingPath(parkingID)+"/photos/upload-url", f.owner.token, `{"content_type":"image/webp"}`)
		expectStatus(t, rec, http.StatusOK)

		if got := decode[oapi.PhotoUploadUrl](t, rec); got.PhotoId != photoID || got.UploadUrl != "https://s3/upload" {
			t.Fatalf("unexpected body %+v", got)
		}
	})

	t.Run("unsupported content type is 400", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodPost, parkingPath(uuid.New())+"/photos/upload-url", f.owner.token,
			`{"content_type":"image/tiff"}`), http.StatusBadRequest)
	})

	t.Run("confirm returns the photo", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		parkingID := uuid.New()
		photo := newPhoto(parkingID, 1)
		f.photos.EXPECT().ConfirmPhotoUpload(gomock.Any(), gomock.Any(), parkingID, photo.ID, "image/png").Return(photo, nil)

		rec := f.do(t, http.MethodPost, photoPath(parkingID, photo.ID)+"/confirm", f.owner.token, `{"content_type":"image/png"}`)
		expectStatus(t, rec, http.StatusOK)

		if got := decode[oapi.ParkingPhoto](t, rec); got.Id != photo.ID || got.ParkingId != parkingID {
			t.Fatalf("unexpected photo %+v", got)
		}
	})

	for name, err := range map[string]struct {
		err    error
		status int
	}{
		"nothing uploaded":  {errs.NewAppError("nothing uploaded", errs.ErrorParkingPhotoNotFound, nil), http.StatusNotFound},
		"already confirmed": {errs.ErrPhotoAlreadyExists("already confirmed", nil), http.StatusConflict},
	} {
		t.Run("confirm "+name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			f.photos.EXPECT().ConfirmPhotoUpload(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, err.err)

			expectProblem(t, f.do(t, http.MethodPost, photoPath(uuid.New(), uuid.New())+"/confirm", f.owner.token,
				`{"content_type":"image/png"}`), err.status)
		})
	}
}

func TestEditPhotos(t *testing.T) {
	t.Parallel()

	t.Run("reorders", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		parkingID, a, b := uuid.New(), uuid.New(), uuid.New()
		f.photos.EXPECT().ReorderPhotos(gomock.Any(), gomock.Any(), parkingID, []uuid.UUID{b, a}).Return(nil)

		rec := f.do(t, http.MethodPut, parkingPath(parkingID)+"/photos/order", f.owner.token,
			`{"photo_ids":["`+b.String()+`","`+a.String()+`"]}`)
		expectStatus(t, rec, http.StatusNoContent)
	})

	t.Run("duplicate ids in an order are 400", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		a := uuid.NewString()
		expectProblem(t, f.do(t, http.MethodPut, parkingPath(uuid.New())+"/photos/order", f.owner.token,
			`{"photo_ids":["`+a+`","`+a+`"]}`), http.StatusBadRequest)
	})

	t.Run("updates cover and position", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		parkingID, photoID := uuid.New(), uuid.New()
		isCover, sortOrder := true, 3
		f.photos.EXPECT().UpdatePhoto(gomock.Any(), gomock.Any(), parkingID, photoID, &isCover, &sortOrder).Return(nil)

		rec := f.do(t, http.MethodPatch, photoPath(parkingID, photoID), f.owner.token, `{"is_cover":true,"sort_order":3}`)
		expectStatus(t, rec, http.StatusNoContent)
	})

	for name, bad := range map[string]string{"empty body": `{}`, "position zero": `{"sort_order":0}`} {
		t.Run(name+" is rejected before the service", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			expectProblem(t, f.do(t, http.MethodPatch, photoPath(uuid.New(), uuid.New()), f.owner.token, bad), http.StatusBadRequest)
		})
	}

	t.Run("deletes", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		parkingID, photoID := uuid.New(), uuid.New()
		f.photos.EXPECT().DeletePhoto(gomock.Any(), gomock.Any(), parkingID, photoID).Return(nil)

		expectStatus(t, f.do(t, http.MethodDelete, photoPath(parkingID, photoID), f.owner.token, ""), http.StatusNoContent)
	})

	t.Run("photo of another listing is 404", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.photos.EXPECT().DeletePhoto(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(errs.ErrParkingPhotoNotFound("the parking has no photo with the specified ID"))

		expectProblem(t, f.do(t, http.MethodDelete, photoPath(uuid.New(), uuid.New()), f.owner.token, ""), http.StatusNotFound)
	})
}

func TestDownloadPhoto(t *testing.T) {
	t.Parallel()

	t.Run("download url", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		parkingID, photoID := uuid.New(), uuid.New()
		f.photos.EXPECT().DownloadPhotoURL(gomock.Any(), parkingID, photoID).Return("https://s3/get", nil)

		rec := f.do(t, http.MethodGet, photoPath(parkingID, photoID)+"/url", f.driver.token, "")
		expectStatus(t, rec, http.StatusOK)

		if got := decode[oapi.PhotoDownloadUrl](t, rec); got.PhotoId != photoID || got.DownloadUrl != "https://s3/get" {
			t.Fatalf("unexpected body %+v", got)
		}
	})

	t.Run("file is streamed with its content type", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		parkingID, photoID := uuid.New(), uuid.New()
		f.photos.EXPECT().DownloadPhotoFile(gomock.Any(), parkingID, photoID).
			Return(&dto.PhotoFile{Body: io.NopCloser(strings.NewReader("png-bytes")), ContentType: "image/png", Size: 9}, nil)

		rec := f.do(t, http.MethodGet, photoPath(parkingID, photoID)+"/file", f.driver.token, "")
		expectStatus(t, rec, http.StatusOK)

		if rec.Header().Get(echo.HeaderContentType) != "image/png" || rec.Body.String() != "png-bytes" {
			t.Fatalf("unexpected file %q (%s)", rec.Body.String(), rec.Header().Get(echo.HeaderContentType))
		}
	})
}

func TestReviews(t *testing.T) {
	t.Parallel()

	t.Run("lists a listing's reviews", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		parkingID := uuid.New()
		f.reviews.EXPECT().ListParkingReviews(gomock.Any(), parkingID, uint64(20), uint64(0)).
			Return([]*aggregate.Review{newReview(parkingID, f.driver.id)}, nil)

		rec := f.do(t, http.MethodGet, parkingPath(parkingID)+"/reviews", f.driver.token, "")
		expectStatus(t, rec, http.StatusOK)

		got := decode[oapi.ReviewList](t, rec)
		if len(got.Items) != 1 || got.Items[0].Tags.Safe == nil || !*got.Items[0].Tags.Safe || *got.Items[0].Tags.Clean {
			t.Fatalf("unexpected reviews %+v", got)
		}
	})

	t.Run("reviews of a missing listing are 404", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.reviews.EXPECT().ListParkingReviews(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrParkingNotFound("not found"))

		expectProblem(t, f.do(t, http.MethodGet, parkingPath(uuid.New())+"/reviews", f.driver.token, ""), http.StatusNotFound)
	})

	t.Run("creates the caller's review", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		parkingID := uuid.New()
		f.reviews.EXPECT().CreateReview(gomock.Any(), f.driver.id, parkingID, gomock.Any()).
			DoAndReturn(func(_ any, userID, parkingID uuid.UUID, in dto.CreateReviewInput) (*aggregate.Review, error) {
				if in.Rating != 4 || !in.Perks.Clean || in.Perks.Safe || in.Text == nil || *in.Text != "ok" {
					t.Errorf("unexpected input %+v", in)
				}

				return newReview(parkingID, userID), nil
			})

		rec := f.do(t, http.MethodPost, parkingPath(parkingID)+"/reviews", f.driver.token,
			`{"rating":4,"review_text":"ok","tags":{"clean":true}}`)
		expectStatus(t, rec, http.StatusCreated)
	})

	for name, bad := range map[string]string{
		"rating 6":         `{"rating":6}`,
		"text over 2000":   `{"rating":5,"review_text":"` + strings.Repeat("a", 2001) + `"}`,
		"rating is needed": `{"review_text":"ok"}`,
	} {
		t.Run(name+" is rejected before the service", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			expectProblem(t, f.do(t, http.MethodPost, parkingPath(uuid.New())+"/reviews", f.driver.token, bad), http.StatusBadRequest)
		})
	}

	t.Run("second review is 409", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.reviews.EXPECT().CreateReview(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrReviewAlreadyExists("you have already reviewed this parking", nil))

		expectProblem(t, f.do(t, http.MethodPost, parkingPath(uuid.New())+"/reviews", f.driver.token, `{"rating":5}`),
			http.StatusConflict)
	})

	t.Run("gets one review", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		r := newReview(uuid.New(), f.driver.id)
		f.reviews.EXPECT().GetReview(gomock.Any(), r.ID.UUID()).Return(r, nil)

		rec := f.do(t, http.MethodGet, "/v1/reviews/"+r.ID.String(), f.owner.token, "")
		expectStatus(t, rec, http.StatusOK)

		if got := decode[oapi.Review](t, rec); got.UserId != f.driver.id || got.ReviewText != nil {
			t.Fatalf("unexpected review %+v", got)
		}
	})

	t.Run("deletes with the caller's role", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		id := uuid.New()
		f.reviews.EXPECT().DeleteReview(gomock.Any(), service.Caller{UserID: f.admin.id, Role: auth.RoleAdmin}, id).Return(nil)

		expectStatus(t, f.do(t, http.MethodDelete, "/v1/reviews/"+id.String(), f.admin.token, ""), http.StatusNoContent)
	})

	t.Run("someone else's review is 403", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.reviews.EXPECT().DeleteReview(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(errs.ErrNotOwner("only the review's author or an admin can delete it"))

		expectProblem(t, f.do(t, http.MethodDelete, "/v1/reviews/"+uuid.NewString(), f.owner.token, ""), http.StatusForbidden)
	})
}

func TestErrorMapping(t *testing.T) {
	t.Parallel()

	t.Run("unavailable dependency is 503", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.listings.EXPECT().CountParkings(gomock.Any()).
			Return(int64(0), errs.ErrDependencyUnavailable("booking-payment is unavailable", errors.New("dial")))

		expectProblem(t, f.do(t, http.MethodGet, "/v1/admin/parkings/count", f.admin.token, ""), http.StatusServiceUnavailable)
	})

	t.Run("internal error hides the cause", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.listings.EXPECT().CountParkings(gomock.Any()).
			Return(int64(0), errs.ErrInternal("an unexpected error occurred", errors.New("connection refused 10.0.0.7")))

		detail := expectProblem(t, f.do(t, http.MethodGet, "/v1/admin/parkings/count", f.admin.token, ""),
			http.StatusInternalServerError)
		if strings.Contains(detail, "10.0.0.7") {
			t.Fatalf("internal cause leaked: %q", detail)
		}
	})

	t.Run("plain error is 500", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.listings.EXPECT().CountParkings(gomock.Any()).Return(int64(0), errors.New("boom"))

		expectProblem(t, f.do(t, http.MethodGet, "/v1/admin/parkings/count", f.admin.token, ""), http.StatusInternalServerError)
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
