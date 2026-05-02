package application_test

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/application/dto"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/application/mocks"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func validParkingPhotoAggregate(t *testing.T, parkingID uuid.UUID, isCover bool, sortOrder int) *aggregate.ParkingPhoto {
	t.Helper()
	photo, err := entity.NewPhoto("image/png", "parkings/"+parkingID.String()+"/photo.png")
	require.NoError(t, err)
	photo.ID = uuid.New()
	pp, err := aggregate.NewParkingPhoto(entity.ParkingID(parkingID), photo, isCover, sortOrder)
	require.NoError(t, err)
	return pp
}

type photoDeps struct {
	repo        *mocks.MockParkingPhotoRepository
	cache       *mocks.MockParkingPhotoCache
	objectStore *mocks.MockObjectStore
	svc         *application.ParkingPhotoService
}

func newPhotoDeps(t *testing.T) *photoDeps {
	t.Helper()
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockParkingPhotoRepository(ctrl)
	cache := mocks.NewMockParkingPhotoCache(ctrl)
	objectStore := mocks.NewMockObjectStore(ctrl)
	return &photoDeps{
		repo:        repo,
		cache:       cache,
		objectStore: objectStore,
		svc:         application.NewParkingPhotoService(repo, cache, objectStore),
	}
}

var errPhotoCacheMiss = errors.New("cache miss")

func TestParkingPhotoService_UploadPhotoWithFile(t *testing.T) {
	t.Parallel()

	t.Run("success uploads photo, stores metadata, and invalidates list cache", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		parkingID := uuid.New()

		d.repo.EXPECT().CountByParkingID(gomock.Any(), parkingID).Return(0, nil)
		d.objectStore.EXPECT().
			UploadFile(gomock.Any(), gomock.Any(), "image/png", gomock.Cond(func(key string) bool {
				return strings.HasPrefix(key, "parkings/"+parkingID.String()+"/") &&
					strings.HasSuffix(key, ".png")
			})).
			DoAndReturn(func(_ context.Context, body io.Reader, _, _ string) error {
				bytes, err := io.ReadAll(body)
				require.NoError(t, err)
				assert.Equal(t, "photo-bytes", string(bytes))
				return nil
			})
		d.repo.EXPECT().
			Add(gomock.Any(), gomock.Cond(func(p *aggregate.ParkingPhoto) bool {
				return p.ParkingID == entity.ParkingID(parkingID) &&
					p.IsCover &&
					p.SortOrder == 1 &&
					p.Photo.ContentType == "image/png"
			})).
			Return(nil)
		d.cache.EXPECT().SetPhoto(gomock.Any(), gomock.Any()).Return(nil)
		d.cache.EXPECT().DeletePhotosByParkingID(gomock.Any(), parkingID).Return(nil)

		photo, err := d.svc.UploadPhotoWithFile(context.Background(), parkingID, "image/png", strings.NewReader("photo-bytes"))
		require.NoError(t, err)
		require.NotNil(t, photo)
	})

	t.Run("max photos reached returns validation error and skips upload", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		d.repo.EXPECT().CountByParkingID(gomock.Any(), gomock.Any()).Return(10, nil)
		// no UploadFile / Add expectations

		_, err := d.svc.UploadPhotoWithFile(context.Background(), uuid.New(), "image/png", strings.NewReader("x"))
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorMaxPhotosReached)
	})

	t.Run("unsupported content type returns validation error before counting", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)

		_, err := d.svc.UploadPhotoWithFile(context.Background(), uuid.New(), "application/pdf", strings.NewReader("x"))
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})
}

func TestParkingPhotoService_UploadPhotoURL(t *testing.T) {
	t.Parallel()

	d := newPhotoDeps(t)
	parkingID := uuid.New()

	d.repo.EXPECT().CountByParkingID(gomock.Any(), parkingID).Return(1, nil)
	d.objectStore.EXPECT().
		CreateUploadLink(gomock.Any(), "image/jpeg", gomock.Cond(func(key string) bool {
			return strings.HasPrefix(key, "parkings/"+parkingID.String()+"/") &&
				strings.HasSuffix(key, ".jpg")
		})).
		Return("https://upload.example.com/photo", nil)

	url, photoID, err := d.svc.UploadPhotoURL(context.Background(), parkingID, "image/jpeg")
	require.NoError(t, err)
	assert.Equal(t, "https://upload.example.com/photo", url)
	assert.NotEqual(t, uuid.Nil, photoID)
}

func TestParkingPhotoService_ConfirmPhotoUpload(t *testing.T) {
	t.Parallel()

	d := newPhotoDeps(t)
	parkingID := uuid.New()
	photoID := uuid.New()

	d.repo.EXPECT().CountByParkingID(gomock.Any(), gomock.Any()).Return(1, nil)
	d.repo.EXPECT().
		Add(gomock.Any(), gomock.Cond(func(p *aggregate.ParkingPhoto) bool {
			return p.ParkingID == entity.ParkingID(parkingID) &&
				!p.IsCover &&
				p.SortOrder == 2 &&
				p.Photo.ID == photoID
		})).
		Return(nil)
	d.cache.EXPECT().SetPhoto(gomock.Any(), gomock.Any()).Return(nil)
	d.cache.EXPECT().DeletePhotosByParkingID(gomock.Any(), parkingID).Return(nil)

	photo, err := d.svc.ConfirmPhotoUpload(context.Background(), parkingID, photoID, "image/webp")
	require.NoError(t, err)
	require.NotNil(t, photo)
}

func TestParkingPhotoService_DownloadPhotoURL(t *testing.T) {
	t.Parallel()

	t.Run("success uses cache hit and returns presigned URL", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		parkingID := uuid.New()
		photo := validParkingPhotoAggregate(t, parkingID, false, 1)

		d.cache.EXPECT().GetPhotoByID(gomock.Any(), photo.ID).Return(photo, nil)
		d.objectStore.EXPECT().
			CreateDownloadLink(gomock.Any(), photo.Photo.StorageKey).
			Return("https://download.example.com/photo", nil)

		url, err := d.svc.DownloadPhotoURL(context.Background(), photo.ID)
		require.NoError(t, err)
		assert.Equal(t, "https://download.example.com/photo", url)
	})

	t.Run("not found returns mapped app error", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		photoID := uuid.New()

		d.cache.EXPECT().GetPhotoByID(gomock.Any(), photoID).Return(nil, errPhotoCacheMiss)
		d.repo.EXPECT().GetByID(gomock.Any(), photoID).Return(nil, repoerrs.ErrParkingPhotoNotFound)

		_, err := d.svc.DownloadPhotoURL(context.Background(), photoID)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorParkingPhotoNotFound)
	})
}

func TestParkingPhotoService_DownloadPhotoFile(t *testing.T) {
	t.Parallel()

	d := newPhotoDeps(t)
	parkingID := uuid.New()
	photo := validParkingPhotoAggregate(t, parkingID, false, 1)

	d.cache.EXPECT().GetPhotoByID(gomock.Any(), photo.ID).Return(nil, errPhotoCacheMiss)
	d.repo.EXPECT().GetByID(gomock.Any(), photo.ID).Return(photo, nil)
	d.cache.EXPECT().SetPhoto(gomock.Any(), photo).Return(nil)
	d.objectStore.EXPECT().
		DownloadFile(gomock.Any(), photo.Photo.StorageKey, gomock.Any()).
		DoAndReturn(func(_ context.Context, _, downloadTo string) error {
			return os.WriteFile(downloadTo, []byte("photo-data"), 0o600)
		})

	body, contentType, err := d.svc.DownloadPhotoFile(context.Background(), photo.ID)
	require.NoError(t, err)
	require.NotNil(t, body)
	assert.Equal(t, "image/png", contentType)

	data, err := io.ReadAll(body)
	require.NoError(t, err)
	assert.Equal(t, "photo-data", string(data))

	namedBody, ok := body.(interface{ Name() string })
	require.True(t, ok)
	path := namedBody.Name()
	require.FileExists(t, path)
	require.NoError(t, body.Close())
	_, err = os.Stat(path)
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestParkingPhotoService_UpdatePhoto(t *testing.T) {
	t.Parallel()

	t.Run("promoting photo to cover updates all affected photos", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		parkingID := uuid.New()
		currentCover := validParkingPhotoAggregate(t, parkingID, true, 1)
		target := validParkingPhotoAggregate(t, parkingID, false, 2)

		d.cache.EXPECT().GetPhotoByID(gomock.Any(), target.ID).Return(target, nil)
		d.cache.EXPECT().
			GetPhotosByParkingID(gomock.Any(), parkingID).
			Return([]*aggregate.ParkingPhoto{currentCover, target}, nil)
		d.repo.EXPECT().
			UpdateAll(gomock.Any(), gomock.Cond(func(photos []*aggregate.ParkingPhoto) bool {
				if len(photos) != 2 {
					return false
				}
				return !currentCover.IsCover && target.IsCover
			})).
			Return(nil)
		d.cache.EXPECT().SetPhoto(gomock.Any(), gomock.Any()).Times(2).Return(nil)
		d.cache.EXPECT().DeletePhotosByParkingID(gomock.Any(), parkingID).Return(nil)

		isCover := true
		err := d.svc.UpdatePhoto(context.Background(), parkingID, target.ID, &isCover, nil)
		require.NoError(t, err)
	})

	t.Run("photo belonging mismatch returns validation error", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		parkingID := uuid.New()
		otherParkingID := uuid.New()
		photo := validParkingPhotoAggregate(t, otherParkingID, false, 1)

		d.cache.EXPECT().GetPhotoByID(gomock.Any(), photo.ID).Return(photo, nil)

		err := d.svc.UpdatePhoto(context.Background(), parkingID, photo.ID, nil, nil)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorPhotoNotBelonging)
	})

	t.Run("sort order only update calls Update not UpdateAll", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		parkingID := uuid.New()
		photo := validParkingPhotoAggregate(t, parkingID, false, 1)

		d.cache.EXPECT().GetPhotoByID(gomock.Any(), photo.ID).Return(photo, nil)
		d.repo.EXPECT().
			Update(gomock.Any(), gomock.Cond(func(p *aggregate.ParkingPhoto) bool {
				return p.SortOrder == 5
			})).
			Return(nil)
		d.cache.EXPECT().SetPhoto(gomock.Any(), photo).Return(nil)
		d.cache.EXPECT().DeletePhotosByParkingID(gomock.Any(), parkingID).Return(nil)

		newOrder := 5
		err := d.svc.UpdatePhoto(context.Background(), parkingID, photo.ID, nil, &newOrder)
		require.NoError(t, err)
	})
}

func TestParkingPhotoService_DeletePhoto(t *testing.T) {
	t.Parallel()

	t.Run("deleting cover photo promotes next remaining photo", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		parkingID := uuid.New()
		photo := validParkingPhotoAggregate(t, parkingID, true, 1)
		next := validParkingPhotoAggregate(t, parkingID, false, 2)

		d.cache.EXPECT().GetPhotoByID(gomock.Any(), photo.ID).Return(photo, nil)
		d.repo.EXPECT().Delete(gomock.Any(), photo.ID).Return(nil)
		d.cache.EXPECT().InvalidatePhoto(gomock.Any(), photo.ID, parkingID).Return(nil)
		d.repo.EXPECT().
			GetByParkingID(gomock.Any(), parkingID).
			Return([]*aggregate.ParkingPhoto{next}, nil)
		d.repo.EXPECT().
			Update(gomock.Any(), gomock.Cond(func(p *aggregate.ParkingPhoto) bool {
				return p.ID == next.ID && p.IsCover
			})).
			Return(nil)
		d.cache.EXPECT().SetPhoto(gomock.Any(), gomock.Any()).Return(nil)

		err := d.svc.DeletePhoto(context.Background(), parkingID, photo.ID)
		require.NoError(t, err)
	})

	t.Run("non-cover delete does not promote anything", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		parkingID := uuid.New()
		photo := validParkingPhotoAggregate(t, parkingID, false, 2)

		d.cache.EXPECT().GetPhotoByID(gomock.Any(), photo.ID).Return(photo, nil)
		d.repo.EXPECT().Delete(gomock.Any(), photo.ID).Return(nil)
		d.cache.EXPECT().InvalidatePhoto(gomock.Any(), photo.ID, parkingID).Return(nil)
		// no GetByParkingID / Update expected

		err := d.svc.DeletePhoto(context.Background(), parkingID, photo.ID)
		require.NoError(t, err)
	})

	t.Run("not found returns mapped error", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		photoID := uuid.New()

		d.cache.EXPECT().GetPhotoByID(gomock.Any(), photoID).Return(nil, errPhotoCacheMiss)
		d.repo.EXPECT().GetByID(gomock.Any(), photoID).Return(nil, repoerrs.ErrParkingPhotoNotFound)

		err := d.svc.DeletePhoto(context.Background(), uuid.New(), photoID)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorParkingPhotoNotFound)
	})
}

func TestParkingPhotoService_ReorderPhotos(t *testing.T) {
	t.Parallel()

	t.Run("success reorders photos and updates cover", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		parkingID := uuid.New()
		p1 := validParkingPhotoAggregate(t, parkingID, true, 1)
		p2 := validParkingPhotoAggregate(t, parkingID, false, 2)

		d.cache.EXPECT().
			GetPhotosByParkingID(gomock.Any(), parkingID).
			Return([]*aggregate.ParkingPhoto{p1, p2}, nil)
		d.repo.EXPECT().
			UpdateAll(gomock.Any(), gomock.Cond(func(photos []*aggregate.ParkingPhoto) bool {
				return len(photos) == 2 &&
					photos[0].ID == p2.ID && photos[0].IsCover && photos[0].SortOrder == 1 &&
					photos[1].ID == p1.ID && !photos[1].IsCover && photos[1].SortOrder == 2
			})).
			Return(nil)
		d.cache.EXPECT().SetPhoto(gomock.Any(), gomock.Any()).Times(2).Return(nil)
		d.cache.EXPECT().DeletePhotosByParkingID(gomock.Any(), parkingID).Return(nil)

		err := d.svc.ReorderPhotos(context.Background(), parkingID, []uuid.UUID{p2.ID, p1.ID})
		require.NoError(t, err)
	})

	t.Run("count mismatch returns validation error", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		parkingID := uuid.New()
		p1 := validParkingPhotoAggregate(t, parkingID, true, 1)

		d.cache.EXPECT().
			GetPhotosByParkingID(gomock.Any(), parkingID).
			Return([]*aggregate.ParkingPhoto{p1}, nil)

		err := d.svc.ReorderPhotos(context.Background(), parkingID, []uuid.UUID{})
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})

	t.Run("unknown id returns photo-not-belonging error", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		parkingID := uuid.New()
		p1 := validParkingPhotoAggregate(t, parkingID, true, 1)
		stranger := uuid.New()

		d.cache.EXPECT().
			GetPhotosByParkingID(gomock.Any(), parkingID).
			Return([]*aggregate.ParkingPhoto{p1}, nil)

		err := d.svc.ReorderPhotos(context.Background(), parkingID, []uuid.UUID{stranger})
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorPhotoNotBelonging)
	})
}

func TestParkingPhotoService_BulkUploadPhotos(t *testing.T) {
	t.Parallel()

	t.Run("success uploads two photos and persists metadata", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		parkingID := uuid.New()

		d.repo.EXPECT().CountByParkingID(gomock.Any(), parkingID).Return(0, nil)
		d.objectStore.EXPECT().
			UploadFile(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Times(2).
			DoAndReturn(func(_ context.Context, body io.Reader, contentType, _ string) error {
				assert.True(t, contentType == "image/png" || contentType == "image/jpeg")
				_, err := io.ReadAll(body)
				return err
			})
		d.repo.EXPECT().
			BulkAdd(gomock.Any(), gomock.Cond(func(photos []*aggregate.ParkingPhoto) bool {
				return len(photos) == 2 &&
					photos[0].IsCover && photos[0].SortOrder == 1 &&
					!photos[1].IsCover && photos[1].SortOrder == 2
			})).
			Return(nil)
		d.cache.EXPECT().SetPhoto(gomock.Any(), gomock.Any()).Times(2).Return(nil)
		d.cache.EXPECT().DeletePhotosByParkingID(gomock.Any(), parkingID).Return(nil)

		photos, err := d.svc.BulkUploadPhotos(context.Background(), parkingID, []dto.PhotoUploadInput{
			{ContentType: "image/png", Body: strings.NewReader("one")},
			{ContentType: "image/jpeg", Body: strings.NewReader("two")},
		})
		require.NoError(t, err)
		require.Len(t, photos, 2)
	})

	t.Run("empty inputs returns validation error", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)

		_, err := d.svc.BulkUploadPhotos(context.Background(), uuid.New(), nil)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})

	t.Run("would exceed max photos returns validation error", func(t *testing.T) {
		t.Parallel()
		d := newPhotoDeps(t)
		parkingID := uuid.New()

		d.repo.EXPECT().CountByParkingID(gomock.Any(), parkingID).Return(9, nil)

		_, err := d.svc.BulkUploadPhotos(context.Background(), parkingID, []dto.PhotoUploadInput{
			{ContentType: "image/png", Body: strings.NewReader("a")},
			{ContentType: "image/png", Body: strings.NewReader("b")},
		})
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorMaxPhotosReached)
	})
}
