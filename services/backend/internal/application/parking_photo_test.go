package application_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"

	"github.com/estmaxime/parkly/internal/application"
	"github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	repomocks "github.com/estmaxime/parkly/mocks/repository"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

// photoOwnerRole is the role of the caller in tests where that caller owns the parking.
const photoOwnerRole = string(entity.OwnerRole)

// expectOwnedParking makes parkingID resolve to a listing owned by a new user and returns that user's ID.
func expectOwnedParking(parkings *repomocks.MockParkingReader, parkingID uuid.UUID) uuid.UUID {
	ownerID := uuid.New()
	parkings.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(testParkingDTO(parkingID, ownerID), nil)

	return ownerID
}

// ── UploadPhotoWithFile ───────────────────────────────────────────────────────

func TestParkingPhoto_UploadWithFilePersistsMetadata(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	objectStore := repomocks.NewMockPhotoObjectStore(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, objectStore, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, nil)
	objectStore.EXPECT().UploadFile(ctx, gomock.Any(), "image/png", gomock.Any()).Return(nil)
	photos.EXPECT().
		Add(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, photo *aggregate.ParkingPhoto) error {
			if photo.ID == uuid.Nil || photo.ParkingID.UUID() != parkingID || !photo.IsCover || photo.SortOrder != 1 {
				t.Fatalf("unexpected uploaded photo: %+v", photo)
			}
			return nil
		})
	cache.EXPECT().SetPhoto(ctx, gomock.Any()).Return(nil)
	cache.EXPECT().DeletePhotosByParkingID(ctx, parkingID).Return(nil)

	photo, err := service.UploadPhotoWithFile(ctx, ownerID, parkingID, photoOwnerRole, "image/png", bytes.NewBufferString("png"))
	if err != nil {
		t.Fatalf("UploadPhotoWithFile returned error: %v", err)
	}
	if photo.ID == uuid.Nil {
		t.Fatal("expected generated photo id")
	}
}

func TestParkingPhoto_UploadWithFileUnsupportedContentType(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	service := application.NewParkingPhotoService(repomocks.NewMockParkingPhotoRepository(ctrl), nil, nil, nil)

	_, err := service.UploadPhotoWithFile(ctx, uuid.New(), uuid.New(), photoOwnerRole, "image/tiff", bytes.NewBufferString("tiff"))
	if !errors.Is(err, errs.ErrorValidationFailed) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestParkingPhoto_UploadWithFileCountError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, errors.New("db error"))

	_, err := service.UploadPhotoWithFile(ctx, ownerID, parkingID, photoOwnerRole, "image/jpeg", bytes.NewBufferString("jpg"))
	if err == nil {
		t.Fatal("expected error from CountByParkingID")
	}
}

func TestParkingPhoto_UploadWithFileMaxPhotosReached(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(10, nil)

	_, err := service.UploadPhotoWithFile(ctx, ownerID, parkingID, photoOwnerRole, "image/jpeg", bytes.NewBufferString("jpg"))
	if err == nil {
		t.Fatal("expected max-photos error")
	}
}

func TestParkingPhoto_UploadWithFileObjectStoreError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	objectStore := repomocks.NewMockPhotoObjectStore(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, objectStore, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, nil)
	objectStore.EXPECT().UploadFile(ctx, gomock.Any(), "image/jpeg", gomock.Any()).Return(errors.New("s3 error"))

	_, err := service.UploadPhotoWithFile(ctx, ownerID, parkingID, photoOwnerRole, "image/jpeg", bytes.NewBufferString("jpg"))
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected internal error, got %v", err)
	}
}

func TestParkingPhoto_UploadWithFileRepoAddError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	objectStore := repomocks.NewMockPhotoObjectStore(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, objectStore, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, nil)
	objectStore.EXPECT().UploadFile(ctx, gomock.Any(), "image/jpeg", gomock.Any()).Return(nil)
	photos.EXPECT().Add(ctx, gomock.Any()).Return(errors.New("db error"))

	_, err := service.UploadPhotoWithFile(ctx, ownerID, parkingID, photoOwnerRole, "image/jpeg", bytes.NewBufferString("jpg"))
	if err == nil {
		t.Fatal("expected error from repo.Add")
	}
}

// ── UploadPhotoURL ────────────────────────────────────────────────────────────

func TestParkingPhoto_UploadURLReservesPhotoIDAndUploadLink(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	objectStore := repomocks.NewMockPhotoObjectStore(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, objectStore, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, nil)
	objectStore.EXPECT().
		CreateUploadLink(ctx, "image/jpeg", gomock.Any()).
		Return("https://upload.parkly.test", nil)

	url, photoID, err := service.UploadPhotoURL(ctx, ownerID, parkingID, photoOwnerRole, "image/jpeg")
	if err != nil {
		t.Fatalf("UploadPhotoURL returned error: %v", err)
	}
	if url == "" || photoID == uuid.Nil {
		t.Fatalf("expected upload URL and reserved photo ID, got url=%q photoID=%s", url, photoID)
	}
}

func TestParkingPhoto_UploadURLRejectsUnsupportedContentType(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	service := application.NewParkingPhotoService(repomocks.NewMockParkingPhotoRepository(ctrl), nil, nil, nil)

	_, _, err := service.UploadPhotoURL(ctx, uuid.New(), uuid.New(), photoOwnerRole, "image/tiff")
	if !errors.Is(err, errs.ErrorValidationFailed) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestParkingPhoto_UploadURLCountError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, errors.New("db error"))

	_, _, err := service.UploadPhotoURL(ctx, ownerID, parkingID, photoOwnerRole, "image/jpeg")
	if err == nil {
		t.Fatal("expected error from CountByParkingID")
	}
}

func TestParkingPhoto_UploadURLMaxPhotosReached(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(10, nil)

	_, _, err := service.UploadPhotoURL(ctx, ownerID, parkingID, photoOwnerRole, "image/jpeg")
	if err == nil {
		t.Fatal("expected max-photos error")
	}
}

func TestParkingPhoto_UploadURLObjectStoreError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	objectStore := repomocks.NewMockPhotoObjectStore(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, objectStore, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, nil)
	objectStore.EXPECT().CreateUploadLink(ctx, "image/jpeg", gomock.Any()).Return("", errors.New("s3 error"))

	_, _, err := service.UploadPhotoURL(ctx, ownerID, parkingID, photoOwnerRole, "image/jpeg")
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected internal error, got %v", err)
	}
}

// ── ConfirmPhotoUpload ────────────────────────────────────────────────────────

func TestParkingPhoto_ConfirmPhotoUploadPersistsMetadataAndWarmsCache(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)
	photoID := uuid.New()

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, nil)
	photos.EXPECT().
		Add(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, photo *aggregate.ParkingPhoto) error {
			if photo.ID != photoID || photo.ParkingID.UUID() != parkingID || !photo.IsCover {
				t.Fatalf("unexpected photo metadata: %+v", photo)
			}
			return nil
		})
	cache.EXPECT().SetPhoto(ctx, gomock.Any()).Return(nil)
	cache.EXPECT().DeletePhotosByParkingID(ctx, parkingID).Return(nil)

	photo, err := service.ConfirmPhotoUpload(ctx, ownerID, parkingID, photoID, photoOwnerRole, "image/jpeg")
	if err != nil {
		t.Fatalf("ConfirmPhotoUpload returned error: %v", err)
	}
	if photo.ID != photoID {
		t.Fatalf("expected photo id %s, got %s", photoID, photo.ID)
	}
}

func TestParkingPhoto_ConfirmPhotoUploadUnsupportedContentType(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	service := application.NewParkingPhotoService(repomocks.NewMockParkingPhotoRepository(ctrl), nil, nil, nil)

	_, err := service.ConfirmPhotoUpload(ctx, uuid.New(), uuid.New(), uuid.New(), photoOwnerRole, "image/tiff")
	if !errors.Is(err, errs.ErrorValidationFailed) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestParkingPhoto_ConfirmPhotoUploadCountError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, errors.New("db error"))

	_, err := service.ConfirmPhotoUpload(ctx, ownerID, parkingID, uuid.New(), photoOwnerRole, "image/jpeg")
	if err == nil {
		t.Fatal("expected error from CountByParkingID")
	}
}

func TestParkingPhoto_ConfirmPhotoUploadMaxPhotosReached(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(10, nil)

	_, err := service.ConfirmPhotoUpload(ctx, ownerID, parkingID, uuid.New(), photoOwnerRole, "image/jpeg")
	if err == nil {
		t.Fatal("expected max-photos error")
	}
}

func TestParkingPhoto_ConfirmPhotoUploadRepoAddError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, nil)
	photos.EXPECT().Add(ctx, gomock.Any()).Return(errors.New("db error"))

	_, err := service.ConfirmPhotoUpload(ctx, ownerID, parkingID, uuid.New(), photoOwnerRole, "image/jpeg")
	if err == nil {
		t.Fatal("expected error from repo.Add")
	}
}

// ── DownloadPhotoURL ──────────────────────────────────────────────────────────

func TestParkingPhoto_DownloadPhotoURLUsesCachedPhoto(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	objectStore := repomocks.NewMockPhotoObjectStore(ctrl)
	service := application.NewParkingPhotoService(nil, cache, objectStore, nil)
	photo := testParkingPhoto(uuid.New(), uuid.New(), false, 1)

	cache.EXPECT().GetPhotoByID(ctx, photo.ID).Return(photo, nil)
	objectStore.EXPECT().CreateDownloadLink(ctx, photo.Photo.StorageKey).Return("https://download.parkly.test", nil)

	url, err := service.DownloadPhotoURL(ctx, photo.ID)
	if err != nil {
		t.Fatalf("DownloadPhotoURL returned error: %v", err)
	}
	if url == "" {
		t.Fatal("expected download URL")
	}
}

func TestParkingPhoto_DownloadPhotoURLMapsMissingPhoto(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, nil)
	photoID := uuid.New()

	cache.EXPECT().GetPhotoByID(ctx, photoID).Return(nil, errors.New("cache miss"))
	photos.EXPECT().GetByID(ctx, photoID).Return(nil, repoerrs.ErrParkingPhotoNotFound)

	_, err := service.DownloadPhotoURL(ctx, photoID)
	if !errors.Is(err, errs.ErrorParkingPhotoNotFound) {
		t.Fatalf("expected parking-photo-not-found error, got %v", err)
	}
}

func TestParkingPhoto_DownloadPhotoURLObjectStoreError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	objectStore := repomocks.NewMockPhotoObjectStore(ctrl)
	service := application.NewParkingPhotoService(nil, cache, objectStore, nil)
	photo := testParkingPhoto(uuid.New(), uuid.New(), false, 1)

	cache.EXPECT().GetPhotoByID(ctx, photo.ID).Return(photo, nil)
	objectStore.EXPECT().CreateDownloadLink(ctx, photo.Photo.StorageKey).Return("", errors.New("s3 error"))

	_, err := service.DownloadPhotoURL(ctx, photo.ID)
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected internal error, got %v", err)
	}
}

func TestParkingPhoto_DownloadPhotoURLGenericRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, nil)
	photoID := uuid.New()

	cache.EXPECT().GetPhotoByID(ctx, photoID).Return(nil, errors.New("cache miss"))
	photos.EXPECT().GetByID(ctx, photoID).Return(nil, errors.New("generic error"))

	_, err := service.DownloadPhotoURL(ctx, photoID)
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── DownloadPhotoFile ─────────────────────────────────────────────────────────

func TestParkingPhoto_DownloadPhotoFileWritesAndOpensTempFile(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	objectStore := repomocks.NewMockPhotoObjectStore(ctrl)
	service := application.NewParkingPhotoService(nil, cache, objectStore, nil)
	photo := testParkingPhoto(uuid.New(), uuid.New(), false, 1)

	cache.EXPECT().GetPhotoByID(ctx, photo.ID).Return(photo, nil)
	objectStore.EXPECT().
		DownloadFile(ctx, photo.Photo.StorageKey, gomock.Any()).
		DoAndReturn(func(_ context.Context, _ string, downloadTo string) error {
			return os.WriteFile(downloadTo, []byte("image"), 0o600)
		})

	body, contentType, err := service.DownloadPhotoFile(ctx, photo.ID)
	if err != nil {
		t.Fatalf("DownloadPhotoFile returned error: %v", err)
	}
	defer body.Close()
	if contentType != photo.Photo.ContentType {
		t.Fatalf("expected content type %s, got %s", photo.Photo.ContentType, contentType)
	}
}

func TestParkingPhoto_DownloadPhotoFileMapsMissingPhoto(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, nil)
	photoID := uuid.New()

	cache.EXPECT().GetPhotoByID(ctx, photoID).Return(nil, errors.New("cache miss"))
	photos.EXPECT().GetByID(ctx, photoID).Return(nil, repoerrs.ErrParkingPhotoNotFound)

	_, _, err := service.DownloadPhotoFile(ctx, photoID)
	if !errors.Is(err, errs.ErrorParkingPhotoNotFound) {
		t.Fatalf("expected photo-not-found error, got %v", err)
	}
}

func TestParkingPhoto_DownloadPhotoFileMapsObjectStoreFailure(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	objectStore := repomocks.NewMockPhotoObjectStore(ctrl)
	service := application.NewParkingPhotoService(nil, cache, objectStore, nil)
	photo := testParkingPhoto(uuid.New(), uuid.New(), false, 1)

	cache.EXPECT().GetPhotoByID(ctx, photo.ID).Return(photo, nil)
	objectStore.EXPECT().DownloadFile(ctx, photo.Photo.StorageKey, gomock.Any()).Return(errors.New("download failed"))

	_, _, err := service.DownloadPhotoFile(ctx, photo.ID)
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected internal download error, got %v", err)
	}
}

// ── UpdatePhoto ───────────────────────────────────────────────────────────────

func TestParkingPhoto_UpdatePhotoPromotesNewCover(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)
	oldCover := testParkingPhoto(uuid.New(), parkingID, true, 1)
	newCover := testParkingPhoto(uuid.New(), parkingID, false, 2)
	isCover := true

	cache.EXPECT().GetPhotoByID(ctx, newCover.ID).Return(nil, errors.New("cache miss"))
	photos.EXPECT().GetByID(ctx, newCover.ID).Return(newCover, nil)
	cache.EXPECT().SetPhoto(ctx, newCover).Return(nil)
	cache.EXPECT().GetPhotosByParkingID(ctx, parkingID).Return([]*aggregate.ParkingPhoto{oldCover, newCover}, nil)
	photos.EXPECT().
		UpdateAll(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, updated []*aggregate.ParkingPhoto) error {
			if len(updated) != 2 {
				t.Fatalf("expected two updated cover records, got %d", len(updated))
			}
			for _, photo := range updated {
				if photo.ID == newCover.ID && !photo.IsCover {
					t.Fatal("expected new cover to be promoted")
				}
				if photo.ID == oldCover.ID && photo.IsCover {
					t.Fatal("expected old cover to be demoted")
				}
			}
			return nil
		})
	cache.EXPECT().SetPhoto(ctx, gomock.Any()).Return(nil).Times(2)
	cache.EXPECT().DeletePhotosByParkingID(ctx, parkingID).Return(nil)

	if err := service.UpdatePhoto(ctx, ownerID, parkingID, newCover.ID, photoOwnerRole, &isCover, nil); err != nil {
		t.Fatalf("UpdatePhoto returned error: %v", err)
	}
}

func TestParkingPhoto_UpdatePhotoChangesSortOrder(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)
	photo := testParkingPhoto(uuid.New(), parkingID, false, 1)
	sortOrder := 4

	cache.EXPECT().GetPhotoByID(ctx, photo.ID).Return(photo, nil)
	photos.EXPECT().
		Update(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, updated *aggregate.ParkingPhoto) error {
			if updated.SortOrder != sortOrder {
				t.Fatalf("expected sort order %d, got %d", sortOrder, updated.SortOrder)
			}
			return nil
		})
	cache.EXPECT().SetPhoto(ctx, photo).Return(nil)
	cache.EXPECT().DeletePhotosByParkingID(ctx, parkingID).Return(nil)

	if err := service.UpdatePhoto(ctx, ownerID, parkingID, photo.ID, photoOwnerRole, nil, &sortOrder); err != nil {
		t.Fatalf("UpdatePhoto returned error: %v", err)
	}
}

func TestParkingPhoto_UpdatePhotoRejectsWrongParking(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)
	photo := testParkingPhoto(uuid.New(), uuid.New(), false, 1)
	sortOrder := 3

	cache.EXPECT().GetPhotoByID(ctx, photo.ID).Return(photo, nil)

	err := service.UpdatePhoto(ctx, ownerID, parkingID, photo.ID, photoOwnerRole, nil, &sortOrder)
	if !errors.Is(err, errs.ErrorPhotoNotBelonging) {
		t.Fatalf("expected photo-not-belonging error, got %v", err)
	}
}

func TestParkingPhoto_UpdatePhotoNotFound(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)
	photoID := uuid.New()

	cache.EXPECT().GetPhotoByID(ctx, photoID).Return(nil, errors.New("cache miss"))
	photos.EXPECT().GetByID(ctx, photoID).Return(nil, repoerrs.ErrParkingPhotoNotFound)

	err := service.UpdatePhoto(ctx, ownerID, parkingID, photoID, photoOwnerRole, nil, nil)
	if !errors.Is(err, errs.ErrorParkingPhotoNotFound) {
		t.Fatalf("expected photo-not-found error, got %v", err)
	}
}

func TestParkingPhoto_UpdatePhotoUpdateError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)
	photo := testParkingPhoto(uuid.New(), parkingID, false, 1)
	sortOrder := 2

	cache.EXPECT().GetPhotoByID(ctx, photo.ID).Return(photo, nil)
	photos.EXPECT().Update(ctx, gomock.Any()).Return(errors.New("db error"))

	err := service.UpdatePhoto(ctx, ownerID, parkingID, photo.ID, photoOwnerRole, nil, &sortOrder)
	if err == nil {
		t.Fatal("expected error from repo.Update")
	}
}

// ── DeletePhoto ───────────────────────────────────────────────────────────────

func TestParkingPhoto_DeletePhotoPromotesRemainingPhoto(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)
	deleted := testParkingPhoto(uuid.New(), parkingID, true, 1)
	remaining := testParkingPhoto(uuid.New(), parkingID, false, 2)

	cache.EXPECT().GetPhotoByID(ctx, deleted.ID).Return(deleted, nil)
	photos.EXPECT().Delete(ctx, deleted.ID).Return(nil)
	cache.EXPECT().InvalidatePhoto(ctx, deleted.ID, parkingID).Return(nil)
	photos.EXPECT().GetByParkingID(ctx, parkingID).Return([]*aggregate.ParkingPhoto{remaining}, nil)
	photos.EXPECT().
		UpdateAll(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, updated []*aggregate.ParkingPhoto) error {
			if len(updated) != 1 || updated[0].ID != remaining.ID || !updated[0].IsCover || updated[0].SortOrder != 1 {
				t.Fatalf("unexpected promoted photo: %+v", updated)
			}
			return nil
		})
	cache.EXPECT().SetPhoto(ctx, remaining).Return(nil)

	if err := service.DeletePhoto(ctx, ownerID, parkingID, deleted.ID, photoOwnerRole); err != nil {
		t.Fatalf("DeletePhoto returned error: %v", err)
	}
}

func TestParkingPhoto_DeletePhotoNotFound(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)
	photoID := uuid.New()

	cache.EXPECT().GetPhotoByID(ctx, photoID).Return(nil, errors.New("cache miss"))
	photos.EXPECT().GetByID(ctx, photoID).Return(nil, repoerrs.ErrParkingPhotoNotFound)

	err := service.DeletePhoto(ctx, ownerID, parkingID, photoID, photoOwnerRole)
	if !errors.Is(err, errs.ErrorParkingPhotoNotFound) {
		t.Fatalf("expected photo-not-found error, got %v", err)
	}
}

func TestParkingPhoto_DeletePhotoWrongParking(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(nil, cache, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)
	photo := testParkingPhoto(uuid.New(), uuid.New(), true, 1)

	cache.EXPECT().GetPhotoByID(ctx, photo.ID).Return(photo, nil)

	err := service.DeletePhoto(ctx, ownerID, parkingID, photo.ID, photoOwnerRole)
	if !errors.Is(err, errs.ErrorPhotoNotBelonging) {
		t.Fatalf("expected photo-not-belonging error, got %v", err)
	}
}

func TestParkingPhoto_DeletePhotoRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)
	photo := testParkingPhoto(uuid.New(), parkingID, true, 1)

	cache.EXPECT().GetPhotoByID(ctx, photo.ID).Return(photo, nil)
	photos.EXPECT().Delete(ctx, photo.ID).Return(errors.New("db error"))

	err := service.DeletePhoto(ctx, ownerID, parkingID, photo.ID, photoOwnerRole)
	if err == nil {
		t.Fatal("expected error from repo.Delete")
	}
}

// ── ReorderPhotos ─────────────────────────────────────────────────────────────

func TestParkingPhoto_ReorderPhotosUpdatesAllSortOrders(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)
	first := testParkingPhoto(uuid.New(), parkingID, true, 1)
	second := testParkingPhoto(uuid.New(), parkingID, false, 2)
	first.Photo.StorageKey = "parkings/test/first.jpg"
	second.Photo.StorageKey = "parkings/test/second.jpg"

	cache.EXPECT().GetPhotosByParkingID(ctx, parkingID).Return(nil, errors.New("cache miss"))
	photos.EXPECT().GetByParkingID(ctx, parkingID).Return([]*aggregate.ParkingPhoto{first, second}, nil)
	cache.EXPECT().SetPhotosByParkingID(ctx, parkingID, []*aggregate.ParkingPhoto{first, second}).Return(nil)
	photos.EXPECT().
		UpdateAll(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, updated []*aggregate.ParkingPhoto) error {
			if updated[0].ID != second.ID || updated[0].SortOrder != 1 || !updated[0].IsCover {
				t.Fatalf("expected second photo first and cover, got %+v", updated[0])
			}
			if updated[1].ID != first.ID || updated[1].SortOrder != 2 || updated[1].IsCover {
				t.Fatalf("expected first photo second and not cover, got %+v", updated[1])
			}
			return nil
		})
	cache.EXPECT().SetPhoto(ctx, gomock.Any()).Return(nil).Times(2)
	cache.EXPECT().DeletePhotosByParkingID(ctx, parkingID).Return(nil)

	if err := service.ReorderPhotos(ctx, ownerID, parkingID, photoOwnerRole, []uuid.UUID{second.ID, first.ID}); err != nil {
		t.Fatalf("ReorderPhotos returned error: %v", err)
	}
}

func TestParkingPhoto_ReorderPhotosRejectsMissingPhotoIDs(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)
	first := testParkingPhoto(uuid.New(), parkingID, true, 1)
	second := testParkingPhoto(uuid.New(), parkingID, false, 2)

	cache.EXPECT().GetPhotosByParkingID(ctx, parkingID).Return([]*aggregate.ParkingPhoto{first, second}, nil)

	err := service.ReorderPhotos(ctx, ownerID, parkingID, photoOwnerRole, []uuid.UUID{first.ID})
	if !errors.Is(err, errs.ErrorValidationFailed) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestParkingPhoto_ReorderPhotosUnknownPhotoID(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)
	existing := testParkingPhoto(uuid.New(), parkingID, true, 1)

	cache.EXPECT().GetPhotosByParkingID(ctx, parkingID).Return([]*aggregate.ParkingPhoto{existing}, nil)

	err := service.ReorderPhotos(ctx, ownerID, parkingID, photoOwnerRole, []uuid.UUID{uuid.New()})
	if !errors.Is(err, errs.ErrorPhotoNotBelonging) {
		t.Fatalf("expected photo-not-belonging error, got %v", err)
	}
}

func TestParkingPhoto_ReorderPhotosCacheError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	cache.EXPECT().GetPhotosByParkingID(ctx, parkingID).Return(nil, errors.New("cache miss"))
	photos.EXPECT().GetByParkingID(ctx, parkingID).Return(nil, errors.New("db error"))

	err := service.ReorderPhotos(ctx, ownerID, parkingID, photoOwnerRole, []uuid.UUID{uuid.New()})
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── BulkUploadPhotos ──────────────────────────────────────────────────────────

func TestParkingPhoto_BulkUploadPhotosPersistsAllMetadata(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	objectStore := repomocks.NewMockPhotoObjectStore(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, cache, objectStore, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, nil)
	objectStore.EXPECT().UploadFile(ctx, gomock.Any(), "image/jpeg", gomock.Any()).Return(nil)
	objectStore.EXPECT().UploadFile(ctx, gomock.Any(), "image/png", gomock.Any()).Return(nil)
	photos.EXPECT().
		BulkAdd(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, added []*aggregate.ParkingPhoto) error {
			if len(added) != 2 || !added[0].IsCover || added[0].SortOrder != 1 || added[1].SortOrder != 2 {
				t.Fatalf("unexpected bulk photos: %+v", added)
			}
			return nil
		})
	cache.EXPECT().SetPhoto(ctx, gomock.Any()).Return(nil).Times(2)
	cache.EXPECT().DeletePhotosByParkingID(ctx, parkingID).Return(nil)

	result, err := service.BulkUploadPhotos(ctx, ownerID, parkingID, photoOwnerRole, []dto.PhotoUploadInput{
		{ContentType: "image/jpeg", Body: bytes.NewBufferString("jpg")},
		{ContentType: "image/png", Body: bytes.NewBufferString("png")},
	})
	if err != nil {
		t.Fatalf("BulkUploadPhotos returned error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("expected two photos, got %+v", result)
	}
}

func TestParkingPhoto_BulkUploadPhotosRejectsEmptyInput(t *testing.T) {
	t.Parallel()

	service := application.NewParkingPhotoService(nil, nil, nil, nil)

	_, err := service.BulkUploadPhotos(context.Background(), uuid.New(), uuid.New(), photoOwnerRole, nil)
	if !errors.Is(err, errs.ErrorValidationFailed) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestParkingPhoto_BulkUploadPhotosCountError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, errors.New("db error"))

	_, err := service.BulkUploadPhotos(ctx, ownerID, parkingID, photoOwnerRole, []dto.PhotoUploadInput{
		{ContentType: "image/jpeg", Body: bytes.NewBufferString("jpg")},
	})
	if err == nil {
		t.Fatal("expected error from CountByParkingID")
	}
}

func TestParkingPhoto_BulkUploadPhotosExceedsLimit(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(9, nil)

	inputs := make([]dto.PhotoUploadInput, 2)
	for i := range inputs {
		inputs[i] = dto.PhotoUploadInput{ContentType: "image/jpeg", Body: bytes.NewBufferString("jpg")}
	}

	_, err := service.BulkUploadPhotos(ctx, ownerID, parkingID, photoOwnerRole, inputs)
	if err == nil {
		t.Fatal("expected max-photos-reached error")
	}
}

func TestParkingPhoto_BulkUploadPhotosInvalidContentType(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, nil, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, nil)

	_, err := service.BulkUploadPhotos(ctx, ownerID, parkingID, photoOwnerRole, []dto.PhotoUploadInput{
		{ContentType: "image/tiff", Body: bytes.NewBufferString("tiff")},
	})
	if !errors.Is(err, errs.ErrorValidationFailed) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestParkingPhoto_BulkUploadPhotosObjectStoreError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	objectStore := repomocks.NewMockPhotoObjectStore(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, objectStore, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, nil)
	objectStore.EXPECT().UploadFile(ctx, gomock.Any(), "image/jpeg", gomock.Any()).Return(errors.New("s3 error"))

	_, err := service.BulkUploadPhotos(ctx, ownerID, parkingID, photoOwnerRole, []dto.PhotoUploadInput{
		{ContentType: "image/jpeg", Body: bytes.NewBufferString("jpg")},
	})
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected internal error, got %v", err)
	}
}

func TestParkingPhoto_BulkUploadPhotosBulkAddError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	objectStore := repomocks.NewMockPhotoObjectStore(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewParkingPhotoService(photos, nil, objectStore, parkings)
	parkingID := uuid.New()
	ownerID := expectOwnedParking(parkings, parkingID)

	photos.EXPECT().CountByParkingID(ctx, parkingID).Return(0, nil)
	objectStore.EXPECT().UploadFile(ctx, gomock.Any(), "image/jpeg", gomock.Any()).Return(nil)
	photos.EXPECT().BulkAdd(ctx, gomock.Any()).Return(errors.New("db error"))

	_, err := service.BulkUploadPhotos(ctx, ownerID, parkingID, photoOwnerRole, []dto.PhotoUploadInput{
		{ContentType: "image/jpeg", Body: bytes.NewBufferString("jpg")},
	})
	if err == nil {
		t.Fatal("expected error from repo.BulkAdd")
	}
}

// ── BulkGetPhotosByParkingID ──────────────────────────────────────────────────

func TestParkingPhoto_BulkGetByParkingIDDownloadsInOrder(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	objectStore := repomocks.NewMockPhotoObjectStore(ctrl)
	service := application.NewParkingPhotoService(nil, cache, objectStore, nil)
	parkingID := uuid.New()
	first := testParkingPhoto(uuid.New(), parkingID, true, 1)
	second := testParkingPhoto(uuid.New(), parkingID, false, 2)

	cache.EXPECT().GetPhotosByParkingID(ctx, parkingID).Return([]*aggregate.ParkingPhoto{first, second}, nil)
	objectStore.EXPECT().
		DownloadFile(ctx, gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ string, downloadTo string) error {
			return os.WriteFile(downloadTo, []byte("image"), 0o600)
		}).
		Times(2)

	result, err := service.BulkGetPhotosByParkingID(ctx, parkingID)
	if err != nil {
		t.Fatalf("BulkGetPhotosByParkingID returned error: %v", err)
	}
	defer func() {
		for _, photo := range result {
			_ = photo.Body.Close()
		}
	}()
	if len(result) != 2 || result[0].PhotoID != first.ID || result[1].PhotoID != second.ID {
		t.Fatalf("unexpected bulk download order: %+v", result)
	}
}

func TestParkingPhoto_BulkGetByParkingIDClosesOpenedFilesOnDownloadError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	objectStore := repomocks.NewMockPhotoObjectStore(ctrl)
	service := application.NewParkingPhotoService(nil, cache, objectStore, nil)
	parkingID := uuid.New()
	first := testParkingPhoto(uuid.New(), parkingID, true, 1)
	second := testParkingPhoto(uuid.New(), parkingID, false, 2)

	cache.EXPECT().GetPhotosByParkingID(ctx, parkingID).Return([]*aggregate.ParkingPhoto{first, second}, nil)
	objectStore.EXPECT().
		DownloadFile(ctx, gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, key string, downloadTo string) error {
			if key == second.Photo.StorageKey {
				return errors.New("download failed")
			}
			return os.WriteFile(downloadTo, []byte("image"), 0o600)
		}).
		Times(2)

	result, err := service.BulkGetPhotosByParkingID(ctx, parkingID)
	if result != nil {
		for _, photo := range result {
			_ = photo.Body.Close()
		}
	}
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected internal bulk download error, got %v", err)
	}
}

func TestParkingPhoto_BulkGetByParkingIDReturnsEmptyList(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	service := application.NewParkingPhotoService(nil, cache, nil, nil)
	parkingID := uuid.New()

	cache.EXPECT().GetPhotosByParkingID(ctx, parkingID).Return([]*aggregate.ParkingPhoto{}, nil)

	result, err := service.BulkGetPhotosByParkingID(ctx, parkingID)
	if err != nil {
		t.Fatalf("BulkGetPhotosByParkingID returned error: %v", err)
	}
	if len(result) != 0 {
		t.Fatalf("expected empty result, got %+v", result)
	}
}

func TestParkingPhoto_BulkGetByParkingIDCacheError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockParkingPhotoCache(ctrl)
	photos := repomocks.NewMockParkingPhotoRepository(ctrl)
	service := application.NewParkingPhotoService(photos, cache, nil, nil)
	parkingID := uuid.New()

	cache.EXPECT().GetPhotosByParkingID(ctx, parkingID).Return(nil, errors.New("cache miss"))
	photos.EXPECT().GetByParkingID(ctx, parkingID).Return(nil, errors.New("db error"))

	_, err := service.BulkGetPhotosByParkingID(ctx, parkingID)
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── Access control ────────────────────────────────────────────────────────────

type photoWriteMocks struct {
	photos      *repomocks.MockParkingPhotoRepository
	cache       *repomocks.MockParkingPhotoCache
	objectStore *repomocks.MockPhotoObjectStore
}

func newPhotoWriteMocks(ctrl *gomock.Controller) photoWriteMocks {
	return photoWriteMocks{
		photos:      repomocks.NewMockParkingPhotoRepository(ctrl),
		cache:       repomocks.NewMockParkingPhotoCache(ctrl),
		objectStore: repomocks.NewMockPhotoObjectStore(ctrl),
	}
}

// photoWriteCase is one photo write. expectSuccess sets up the mocks for a call that goes
// through, and call runs the write as the given caller against photo's parking.
type photoWriteCase struct {
	name          string
	expectSuccess func(m photoWriteMocks, photo *aggregate.ParkingPhoto)
	call          func(s *application.ParkingPhotoService, userID uuid.UUID, role string, photo *aggregate.ParkingPhoto) error
}

func photoWriteCases() []photoWriteCase {
	return []photoWriteCase{
		{
			name: "UploadPhotoWithFile",
			expectSuccess: func(m photoWriteMocks, photo *aggregate.ParkingPhoto) {
				m.photos.EXPECT().CountByParkingID(gomock.Any(), photo.ParkingID.UUID()).Return(0, nil)
				m.objectStore.EXPECT().UploadFile(gomock.Any(), gomock.Any(), "image/jpeg", gomock.Any()).Return(nil)
				m.photos.EXPECT().Add(gomock.Any(), gomock.Any()).Return(nil)
				m.cache.EXPECT().SetPhoto(gomock.Any(), gomock.Any()).Return(nil)
				m.cache.EXPECT().DeletePhotosByParkingID(gomock.Any(), photo.ParkingID.UUID()).Return(nil)
			},
			call: func(s *application.ParkingPhotoService, userID uuid.UUID, role string, photo *aggregate.ParkingPhoto) error {
				_, err := s.UploadPhotoWithFile(
					context.Background(), userID, photo.ParkingID.UUID(), role, "image/jpeg", bytes.NewBufferString("jpg"),
				)

				return err
			},
		},
		{
			name: "UploadPhotoURL",
			expectSuccess: func(m photoWriteMocks, photo *aggregate.ParkingPhoto) {
				m.photos.EXPECT().CountByParkingID(gomock.Any(), photo.ParkingID.UUID()).Return(0, nil)
				m.objectStore.EXPECT().CreateUploadLink(gomock.Any(), "image/jpeg", gomock.Any()).Return("https://upload.parkly.test", nil)
			},
			call: func(s *application.ParkingPhotoService, userID uuid.UUID, role string, photo *aggregate.ParkingPhoto) error {
				_, _, err := s.UploadPhotoURL(context.Background(), userID, photo.ParkingID.UUID(), role, "image/jpeg")

				return err
			},
		},
		{
			name: "ConfirmPhotoUpload",
			expectSuccess: func(m photoWriteMocks, photo *aggregate.ParkingPhoto) {
				m.photos.EXPECT().CountByParkingID(gomock.Any(), photo.ParkingID.UUID()).Return(0, nil)
				m.photos.EXPECT().Add(gomock.Any(), gomock.Any()).Return(nil)
				m.cache.EXPECT().SetPhoto(gomock.Any(), gomock.Any()).Return(nil)
				m.cache.EXPECT().DeletePhotosByParkingID(gomock.Any(), photo.ParkingID.UUID()).Return(nil)
			},
			call: func(s *application.ParkingPhotoService, userID uuid.UUID, role string, photo *aggregate.ParkingPhoto) error {
				_, err := s.ConfirmPhotoUpload(context.Background(), userID, photo.ParkingID.UUID(), photo.ID, role, "image/jpeg")

				return err
			},
		},
		{
			name: "UpdatePhoto",
			expectSuccess: func(m photoWriteMocks, photo *aggregate.ParkingPhoto) {
				m.cache.EXPECT().GetPhotoByID(gomock.Any(), photo.ID).Return(photo, nil)
				m.photos.EXPECT().Update(gomock.Any(), photo).Return(nil)
				m.cache.EXPECT().SetPhoto(gomock.Any(), photo).Return(nil)
				m.cache.EXPECT().DeletePhotosByParkingID(gomock.Any(), photo.ParkingID.UUID()).Return(nil)
			},
			call: func(s *application.ParkingPhotoService, userID uuid.UUID, role string, photo *aggregate.ParkingPhoto) error {
				return s.UpdatePhoto(context.Background(), userID, photo.ParkingID.UUID(), photo.ID, role, nil, intPtr(2))
			},
		},
		{
			name: "DeletePhoto",
			expectSuccess: func(m photoWriteMocks, photo *aggregate.ParkingPhoto) {
				m.cache.EXPECT().GetPhotoByID(gomock.Any(), photo.ID).Return(photo, nil)
				m.photos.EXPECT().Delete(gomock.Any(), photo.ID).Return(nil)
				m.cache.EXPECT().InvalidatePhoto(gomock.Any(), photo.ID, photo.ParkingID.UUID()).Return(nil)
				m.photos.EXPECT().GetByParkingID(gomock.Any(), photo.ParkingID.UUID()).Return([]*aggregate.ParkingPhoto{}, nil)
			},
			call: func(s *application.ParkingPhotoService, userID uuid.UUID, role string, photo *aggregate.ParkingPhoto) error {
				return s.DeletePhoto(context.Background(), userID, photo.ParkingID.UUID(), photo.ID, role)
			},
		},
		{
			name: "ReorderPhotos",
			expectSuccess: func(m photoWriteMocks, photo *aggregate.ParkingPhoto) {
				m.cache.EXPECT().GetPhotosByParkingID(gomock.Any(), photo.ParkingID.UUID()).Return([]*aggregate.ParkingPhoto{photo}, nil)
				m.photos.EXPECT().UpdateAll(gomock.Any(), []*aggregate.ParkingPhoto{photo}).Return(nil)
				m.cache.EXPECT().SetPhoto(gomock.Any(), photo).Return(nil)
				m.cache.EXPECT().DeletePhotosByParkingID(gomock.Any(), photo.ParkingID.UUID()).Return(nil)
			},
			call: func(s *application.ParkingPhotoService, userID uuid.UUID, role string, photo *aggregate.ParkingPhoto) error {
				return s.ReorderPhotos(context.Background(), userID, photo.ParkingID.UUID(), role, []uuid.UUID{photo.ID})
			},
		},
		{
			name: "BulkUploadPhotos",
			expectSuccess: func(m photoWriteMocks, photo *aggregate.ParkingPhoto) {
				m.photos.EXPECT().CountByParkingID(gomock.Any(), photo.ParkingID.UUID()).Return(0, nil)
				m.objectStore.EXPECT().UploadFile(gomock.Any(), gomock.Any(), "image/jpeg", gomock.Any()).Return(nil)
				m.photos.EXPECT().BulkAdd(gomock.Any(), gomock.Any()).Return(nil)
				m.cache.EXPECT().SetPhoto(gomock.Any(), gomock.Any()).Return(nil)
				m.cache.EXPECT().DeletePhotosByParkingID(gomock.Any(), photo.ParkingID.UUID()).Return(nil)
			},
			call: func(s *application.ParkingPhotoService, userID uuid.UUID, role string, photo *aggregate.ParkingPhoto) error {
				_, err := s.BulkUploadPhotos(context.Background(), userID, photo.ParkingID.UUID(), role, []dto.PhotoUploadInput{
					{ContentType: "image/jpeg", Body: bytes.NewBufferString("jpg")},
				})

				return err
			},
		},
	}
}

func TestParkingPhoto_WritesAllowOwnerAndAdmin(t *testing.T) {
	t.Parallel()

	callers := []struct {
		name    string
		isOwner bool
		role    string
	}{
		{name: "owner", isOwner: true, role: string(entity.OwnerRole)},
		{name: "admin", isOwner: false, role: string(entity.AdminRole)},
	}

	for _, writeCase := range photoWriteCases() {
		for _, caller := range callers {
			t.Run(writeCase.name+"/"+caller.name, func(t *testing.T) {
				t.Parallel()
				ctrl := gomock.NewController(t)
				m := newPhotoWriteMocks(ctrl)
				parkings := repomocks.NewMockParkingReader(ctrl)
				service := application.NewParkingPhotoService(m.photos, m.cache, m.objectStore, parkings)
				parkingID := uuid.New()
				ownerID := expectOwnedParking(parkings, parkingID)
				photo := testParkingPhoto(uuid.New(), parkingID, true, 1)

				userID := uuid.New()
				if caller.isOwner {
					userID = ownerID
				}

				writeCase.expectSuccess(m, photo)

				if err := writeCase.call(service, userID, caller.role, photo); err != nil {
					t.Fatalf("%s as %s returned error: %v", writeCase.name, caller.name, err)
				}
			})
		}
	}
}

func TestParkingPhoto_WritesRejectNonOwner(t *testing.T) {
	t.Parallel()

	roles := []string{string(entity.OwnerRole), string(entity.UserRoleRegular)}

	for _, writeCase := range photoWriteCases() {
		for _, role := range roles {
			t.Run(writeCase.name+"/"+role, func(t *testing.T) {
				t.Parallel()
				ctrl := gomock.NewController(t)
				// No expectations on these mocks: a rejected caller must not touch photos, cache or storage.
				m := newPhotoWriteMocks(ctrl)
				parkings := repomocks.NewMockParkingReader(ctrl)
				service := application.NewParkingPhotoService(m.photos, m.cache, m.objectStore, parkings)
				parkingID := uuid.New()
				expectOwnedParking(parkings, parkingID)
				photo := testParkingPhoto(uuid.New(), parkingID, true, 1)

				err := writeCase.call(service, uuid.New(), role, photo)
				if !errors.Is(err, errs.ErrorNotOwner) {
					t.Fatalf("expected not-owner error, got %v", err)
				}
			})
		}
	}
}

func TestParkingPhoto_WritesMissingParking(t *testing.T) {
	t.Parallel()

	for _, writeCase := range photoWriteCases() {
		t.Run(writeCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			m := newPhotoWriteMocks(ctrl)
			parkings := repomocks.NewMockParkingReader(ctrl)
			service := application.NewParkingPhotoService(m.photos, m.cache, m.objectStore, parkings)
			photo := testParkingPhoto(uuid.New(), uuid.New(), true, 1)

			parkings.EXPECT().GetParkingByID(gomock.Any(), photo.ParkingID.UUID()).Return(nil, repoerrs.ErrParkingNotFound)

			err := writeCase.call(service, uuid.New(), string(entity.AdminRole), photo)
			if !errors.Is(err, errs.ErrorParkingNotFound) {
				t.Fatalf("expected parking-not-found error, got %v", err)
			}
		})
	}
}
