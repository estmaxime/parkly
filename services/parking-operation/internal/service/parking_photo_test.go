package service_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/shared/auth"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/parking-operation/internal/repository/errs"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
	repomocks "github.com/estmaxime/parkly/services/parking-operation/mocks/repository"
)

var errStorage = errors.New("bucket unreachable")

type photoDeps struct {
	events   *repomocks.MockEventPublisher
	repo     *repomocks.MockParkingPhotoRepository
	cache    *repomocks.MockParkingPhotoCache
	store    *repomocks.MockPhotoObjectStore
	objects  *repomocks.MockPhotoObjectReader
	parkings *repomocks.MockParkingReader
	listing  *aggregate.Parking
	owner    service.Caller
}

func newPhotoService(t *testing.T) (*service.ParkingPhotoService, photoDeps) {
	t.Helper()

	ctrl := gomock.NewController(t)
	ownerID := uuid.New()
	d := photoDeps{
		events:   repomocks.NewMockEventPublisher(ctrl),
		repo:     repomocks.NewMockParkingPhotoRepository(ctrl),
		cache:    repomocks.NewMockParkingPhotoCache(ctrl),
		store:    repomocks.NewMockPhotoObjectStore(ctrl),
		objects:  repomocks.NewMockPhotoObjectReader(ctrl),
		parkings: repomocks.NewMockParkingReader(ctrl),
		listing:  storedParking(ownerID),
		owner:    service.Caller{UserID: ownerID, Role: auth.RoleOwner},
	}

	// Writes refresh the cache; what they write is checked through the repository.
	d.cache.EXPECT().SetPhoto(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	d.cache.EXPECT().DeletePhotosByParkingID(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	d.cache.EXPECT().InvalidatePhoto(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	d.cache.EXPECT().GetPhotoByID(gomock.Any(), gomock.Any()).Return(nil, errCacheMiss).AnyTimes()

	return service.NewParkingPhotoService(fakeTx{}, d.events, d.repo, d.cache, d.store, d.objects, d.parkings), d
}

func (d photoDeps) parkingID() uuid.UUID { return d.listing.ID.UUID() }

func (d photoDeps) expectListing() {
	d.parkings.EXPECT().GetParkingByID(gomock.Any(), d.parkingID()).
		Return(&dto.Parking{Parking: d.listing, Stats: nil, PhotoIDs: nil}, nil)
}

// expectPublished sets up what follows every change of a listing's photos: the listing and its
// photos are read back in the same transaction and published with their cover.
func (d photoDeps) expectPublished(t *testing.T, stored []*aggregate.ParkingPhoto, cover uuid.UUID) {
	t.Helper()

	d.parkings.EXPECT().GetParkingByID(inTx(), d.parkingID()).Return(withListing(d.listing), nil)
	d.repo.EXPECT().GetByParkingID(inTx(), d.parkingID()).Return(stored, nil)
	expectListingChanged(t, d.events, d.listing, &cover)
}

func (d photoDeps) photos(n int) []*aggregate.ParkingPhoto {
	out := make([]*aggregate.ParkingPhoto, n)

	for i := range out {
		id := uuid.New()
		out[i] = &aggregate.ParkingPhoto{
			ID: id, ParkingID: d.listing.ID, IsCover: i == 0, SortOrder: i + 1,
			Photo: &entity.Photo{ID: id, ContentType: "image/png", StorageKey: "parkings/k/" + id.String() + ".png"},
		}
	}

	return out
}

func ids(photos []*aggregate.ParkingPhoto) []uuid.UUID {
	out := make([]uuid.UUID, len(photos))
	for i, p := range photos {
		out[i] = p.ID
	}

	return out
}

func TestBulkUploadPhotos(t *testing.T) {
	t.Parallel()

	t.Run("first photo of a listing becomes the cover", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		d.expectListing()
		d.repo.EXPECT().CountByParkingID(gomock.Any(), d.parkingID()).Return(0, nil)
		d.store.EXPECT().UploadFile(gomock.Any(), gomock.Any(), "image/png", gomock.Any()).Return(nil).Times(2)
		d.repo.EXPECT().BulkAdd(inTx(), gomock.Any()).Return(nil)

		stored := d.photos(2)
		d.expectPublished(t, stored, stored[0].ID)

		got, err := svc.BulkUploadPhotos(t.Context(), d.owner, d.parkingID(), []dto.PhotoUploadInput{
			{ContentType: "image/png", Body: strings.NewReader("a")},
			{ContentType: "image/png", Body: strings.NewReader("b")},
		})
		if err != nil {
			t.Fatalf("BulkUploadPhotos: %v", err)
		}

		if !got[0].IsCover || got[1].IsCover || got[0].SortOrder != 1 || got[1].SortOrder != 2 {
			t.Fatalf("unexpected cover and order: %+v %+v", got[0], got[1])
		}

		if !strings.HasPrefix(got[0].Photo.StorageKey, "parkings/"+d.parkingID().String()+"/") ||
			!strings.HasSuffix(got[0].Photo.StorageKey, ".png") {
			t.Fatalf("unexpected key %q", got[0].Photo.StorageKey)
		}
	})

	t.Run("not the owner is forbidden", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		d.expectListing()

		_, err := svc.BulkUploadPhotos(t.Context(), service.Caller{UserID: uuid.New(), Role: auth.RoleUser}, d.parkingID(),
			[]dto.PhotoUploadInput{{ContentType: "image/png", Body: strings.NewReader("a")}})
		expectAppError(t, err, errs.ErrorNotOwner)
	})

	t.Run("more than 10 in all is a conflict", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		d.expectListing()
		d.repo.EXPECT().CountByParkingID(gomock.Any(), d.parkingID()).Return(9, nil)

		_, err := svc.BulkUploadPhotos(t.Context(), d.owner, d.parkingID(), []dto.PhotoUploadInput{
			{ContentType: "image/png", Body: strings.NewReader("a")},
			{ContentType: "image/png", Body: strings.NewReader("b")},
		})
		expectAppError(t, err, errs.ErrorMaxPhotosReached)
	})

	t.Run("unsupported type is rejected before anything is read", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)

		_, err := svc.BulkUploadPhotos(t.Context(), d.owner, d.parkingID(),
			[]dto.PhotoUploadInput{{ContentType: "image/tiff", Body: strings.NewReader("a")}})
		expectAppError(t, err, errs.ErrorValidationFailed)
	})
}

func TestConfirmPhotoUpload(t *testing.T) {
	t.Parallel()

	t.Run("adds an uploaded photo", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		photoID := uuid.New()

		d.expectListing()
		d.repo.EXPECT().CountByParkingID(gomock.Any(), d.parkingID()).Return(2, nil)
		d.repo.EXPECT().GetByID(gomock.Any(), photoID).Return(nil, repoerrs.ErrParkingPhotoNotFound)
		d.objects.EXPECT().Exists(gomock.Any(), "parkings/"+d.parkingID().String()+"/"+photoID.String()+".webp").Return(true, nil)
		d.repo.EXPECT().Add(inTx(), gomock.Any()).Return(nil)

		stored := d.photos(3)
		d.expectPublished(t, stored, stored[0].ID)

		got, err := svc.ConfirmPhotoUpload(t.Context(), d.owner, d.parkingID(), photoID, "image/webp")
		if err != nil {
			t.Fatalf("ConfirmPhotoUpload: %v", err)
		}

		if got.ID != photoID || got.IsCover || got.SortOrder != 3 {
			t.Fatalf("unexpected photo %+v", got)
		}
	})

	t.Run("nothing uploaded is not found", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		d.expectListing()
		d.repo.EXPECT().CountByParkingID(gomock.Any(), gomock.Any()).Return(0, nil)
		d.repo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(nil, repoerrs.ErrParkingPhotoNotFound)
		d.objects.EXPECT().Exists(gomock.Any(), gomock.Any()).Return(false, nil)

		_, err := svc.ConfirmPhotoUpload(t.Context(), d.owner, d.parkingID(), uuid.New(), "image/png")
		expectAppError(t, err, errs.ErrorParkingPhotoNotFound)
	})

	t.Run("confirming twice is a conflict", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		existing := d.photos(1)[0]
		d.expectListing()
		d.repo.EXPECT().CountByParkingID(gomock.Any(), gomock.Any()).Return(1, nil)
		d.repo.EXPECT().GetByID(gomock.Any(), existing.ID).Return(existing, nil)

		_, err := svc.ConfirmPhotoUpload(t.Context(), d.owner, d.parkingID(), existing.ID, "image/png")
		expectAppError(t, err, errs.ErrorPhotoAlreadyExists)
	})
}

func TestUpdatePhoto(t *testing.T) {
	t.Parallel()

	t.Run("move and make cover renumbers from 1", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		photos := d.photos(4)
		moved := photos[3]

		d.expectListing()
		d.repo.EXPECT().GetByID(gomock.Any(), moved.ID).Return(moved, nil)
		d.repo.EXPECT().GetByParkingID(gomock.Any(), d.parkingID()).Return(photos, nil)
		d.repo.EXPECT().UpdateAll(inTx(), gomock.Any()).DoAndReturn(func(_ context.Context, got []*aggregate.ParkingPhoto) error {
			want := []uuid.UUID{photos[0].ID, moved.ID, photos[1].ID, photos[2].ID}
			for i, p := range got {
				if p.ID != want[i] || p.SortOrder != i+1 || p.IsCover != (p.ID == moved.ID) {
					t.Errorf("position %d: got %v (order %d, cover %v)", i, p.ID, p.SortOrder, p.IsCover)
				}
			}

			return nil
		})
		d.expectPublished(t, photos, moved.ID)

		if err := svc.UpdatePhoto(t.Context(), d.owner, d.parkingID(), moved.ID, ptr(true), ptr(2)); err != nil {
			t.Fatalf("UpdatePhoto: %v", err)
		}
	})

	t.Run("is_cover false is rejected", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)

		err := svc.UpdatePhoto(t.Context(), d.owner, d.parkingID(), uuid.New(), ptr(false), nil)
		expectAppError(t, err, errs.ErrorValidationFailed)
	})

	t.Run("photo of another listing is not found", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		other := d.photos(1)[0]
		other.ParkingID = entity.ParkingID(uuid.New())

		d.expectListing()
		d.repo.EXPECT().GetByID(gomock.Any(), other.ID).Return(other, nil)

		err := svc.UpdatePhoto(t.Context(), d.owner, d.parkingID(), other.ID, nil, ptr(1))
		expectAppError(t, err, errs.ErrorParkingPhotoNotFound)
	})
}

func TestReorderPhotos(t *testing.T) {
	t.Parallel()

	t.Run("first becomes the cover", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		photos := d.photos(3)
		order := []uuid.UUID{photos[2].ID, photos[0].ID, photos[1].ID}

		d.expectListing()
		d.repo.EXPECT().GetByParkingID(gomock.Any(), d.parkingID()).Return(photos, nil)
		d.repo.EXPECT().UpdateAll(inTx(), gomock.Any()).DoAndReturn(func(_ context.Context, got []*aggregate.ParkingPhoto) error {
			if gotIDs := ids(got); gotIDs[0] != order[0] || !got[0].IsCover || got[1].IsCover || got[2].SortOrder != 3 {
				t.Errorf("unexpected order %v", gotIDs)
			}

			return nil
		})
		d.expectPublished(t, photos, order[0])

		if err := svc.ReorderPhotos(t.Context(), d.owner, d.parkingID(), order); err != nil {
			t.Fatalf("ReorderPhotos: %v", err)
		}
	})

	t.Run("a list missing a photo is rejected", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		photos := d.photos(3)
		d.expectListing()
		d.repo.EXPECT().GetByParkingID(gomock.Any(), d.parkingID()).Return(photos, nil)

		err := svc.ReorderPhotos(t.Context(), d.owner, d.parkingID(), ids(photos[:2]))
		expectAppError(t, err, errs.ErrorValidationFailed)
	})

	t.Run("a photo of another listing is rejected", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		photos := d.photos(2)
		d.expectListing()
		d.repo.EXPECT().GetByParkingID(gomock.Any(), d.parkingID()).Return(photos, nil)

		err := svc.ReorderPhotos(t.Context(), d.owner, d.parkingID(), []uuid.UUID{photos[0].ID, uuid.New()})
		expectAppError(t, err, errs.ErrorPhotoNotBelonging)
	})
}

func TestDeletePhoto(t *testing.T) {
	t.Parallel()

	t.Run("the next photo becomes the cover", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		photos := d.photos(3)
		d.expectListing()
		d.repo.EXPECT().GetByID(gomock.Any(), photos[0].ID).Return(photos[0], nil)
		d.repo.EXPECT().Delete(inTx(), photos[0].ID).Return(nil)
		d.repo.EXPECT().GetByParkingID(inTx(), d.parkingID()).Return(photos[1:], nil)
		d.repo.EXPECT().UpdateAll(inTx(), gomock.Any()).DoAndReturn(func(_ context.Context, got []*aggregate.ParkingPhoto) error {
			if !got[0].IsCover || got[0].SortOrder != 1 || got[1].SortOrder != 2 || got[1].IsCover {
				t.Errorf("unexpected renumbering %+v %+v", got[0], got[1])
			}

			return nil
		})
		d.expectPublished(t, photos[1:], photos[1].ID)

		if err := svc.DeletePhoto(t.Context(), d.owner, d.parkingID(), photos[0].ID); err != nil {
			t.Fatalf("DeletePhoto: %v", err)
		}
	})

	t.Run("without the last photo there is no cover", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		photo := d.photos(1)[0]
		d.expectListing()
		d.repo.EXPECT().GetByID(gomock.Any(), photo.ID).Return(photo, nil)
		d.repo.EXPECT().Delete(inTx(), photo.ID).Return(nil)
		d.repo.EXPECT().GetByParkingID(inTx(), d.parkingID()).Return(nil, nil).Times(2)
		d.repo.EXPECT().UpdateAll(inTx(), gomock.Len(0)).Return(nil)
		d.parkings.EXPECT().GetParkingByID(inTx(), d.parkingID()).Return(withListing(d.listing), nil)
		expectListingChanged(t, d.events, d.listing, nil)

		if err := svc.DeletePhoto(t.Context(), d.owner, d.parkingID(), photo.ID); err != nil {
			t.Fatalf("DeletePhoto: %v", err)
		}
	})

	t.Run("a failed renumbering fails the deletion", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		photos := d.photos(2)
		d.expectListing()
		d.repo.EXPECT().GetByID(gomock.Any(), photos[0].ID).Return(photos[0], nil)
		d.repo.EXPECT().Delete(inTx(), photos[0].ID).Return(nil)
		d.repo.EXPECT().GetByParkingID(inTx(), d.parkingID()).Return(photos[1:], nil)
		d.repo.EXPECT().UpdateAll(inTx(), gomock.Any()).Return(repoerrs.ErrDeadlockDetected)

		err := svc.DeletePhoto(t.Context(), d.owner, d.parkingID(), photos[0].ID)
		expectAppError(t, err, errs.ErrorConcurrentUpdate)
	})
}

func TestDownloadPhotoURL(t *testing.T) {
	t.Parallel()

	t.Run("signs the photo's key", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		photo := d.photos(1)[0]
		d.repo.EXPECT().GetByID(gomock.Any(), photo.ID).Return(photo, nil)
		d.store.EXPECT().CreateDownloadLink(gomock.Any(), photo.Photo.StorageKey).Return("https://signed", nil)

		got, err := svc.DownloadPhotoURL(t.Context(), d.parkingID(), photo.ID)
		if err != nil || got != "https://signed" {
			t.Fatalf("DownloadPhotoURL: %q, %v", got, err)
		}
	})

	t.Run("photo under another listing's URL is not found", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		photo := d.photos(1)[0]
		d.repo.EXPECT().GetByID(gomock.Any(), photo.ID).Return(photo, nil)

		_, err := svc.DownloadPhotoURL(t.Context(), uuid.New(), photo.ID)
		expectAppError(t, err, errs.ErrorParkingPhotoNotFound)
	})
}

func TestDownloadPhotoFile(t *testing.T) {
	t.Parallel()

	t.Run("streams the photo's object", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		photo := d.photos(1)[0]
		d.repo.EXPECT().GetByID(gomock.Any(), photo.ID).Return(photo, nil)
		d.objects.EXPECT().Open(gomock.Any(), photo.Photo.StorageKey).
			Return(io.NopCloser(strings.NewReader("image")), int64(len("image")), nil)

		file, err := svc.DownloadPhotoFile(t.Context(), d.parkingID(), photo.ID)
		if err != nil {
			t.Fatalf("DownloadPhotoFile: %v", err)
		}

		defer func() {
			if closeErr := file.Body.Close(); closeErr != nil {
				t.Errorf("close: %v", closeErr)
			}
		}()

		got, err := io.ReadAll(file.Body)
		if err != nil || string(got) != "image" || file.Size != 5 || file.ContentType != photo.Photo.ContentType {
			t.Fatalf("DownloadPhotoFile: %q (size %d, %s), %v", got, file.Size, file.ContentType, err)
		}
	})

	t.Run("storage failure is internal", func(t *testing.T) {
		t.Parallel()

		svc, d := newPhotoService(t)
		photo := d.photos(1)[0]
		d.repo.EXPECT().GetByID(gomock.Any(), photo.ID).Return(photo, nil)
		d.objects.EXPECT().Open(gomock.Any(), gomock.Any()).Return(nil, int64(0), errStorage)

		_, err := svc.DownloadPhotoFile(t.Context(), d.parkingID(), photo.ID)
		expectAppError(t, err, errs.ErrorInternal)
	})
}
