package application_test

import (
	"context"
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

func newParkingPhotoService(repo *mocks.FakeParkingPhotoRepo, cache *mocks.FakeParkingPhotoCache, objectStore *mocks.FakeObjectStore) *application.ParkingPhotoService {
	return application.NewParkingPhotoService(repo, cache, objectStore)
}

func TestParkingPhotoService_UploadPhotoWithFile(t *testing.T) {
	t.Parallel()

	t.Run("success uploads photo stores metadata and invalidates list cache", func(t *testing.T) {
		t.Parallel()
		parkingID := uuid.New()
		var uploadedKey string
		var uploadedBody string
		setCalled := false
		deleteListCalled := false

		repo := &mocks.FakeParkingPhotoRepo{
			CountByParkingIDFn: func(_ context.Context, id uuid.UUID) (int, error) {
				assert.Equal(t, parkingID, id)
				return 0, nil
			},
			AddFn: func(_ context.Context, photo *aggregate.ParkingPhoto) error {
				require.NotNil(t, photo)
				assert.Equal(t, entity.ParkingID(parkingID), photo.ParkingID)
				assert.True(t, photo.IsCover)
				assert.Equal(t, 1, photo.SortOrder)
				assert.Equal(t, "image/png", photo.Photo.ContentType)
				assert.Equal(t, uploadedKey, photo.Photo.StorageKey)
				return nil
			},
		}
		cache := &mocks.FakeParkingPhotoCache{
			SetPhotoFn: func(_ context.Context, photo *aggregate.ParkingPhoto) error {
				setCalled = true
				require.NotNil(t, photo)
				return nil
			},
			DeletePhotosByParkingIDFn: func(_ context.Context, id uuid.UUID) error {
				deleteListCalled = true
				assert.Equal(t, parkingID, id)
				return nil
			},
		}
		objectStore := &mocks.FakeObjectStore{
			UploadFileFn: func(_ context.Context, body io.Reader, contentType, key string) error {
				bytes, err := io.ReadAll(body)
				require.NoError(t, err)
				uploadedBody = string(bytes)
				uploadedKey = key
				assert.Equal(t, "image/png", contentType)
				assert.Contains(t, key, "parkings/"+parkingID.String()+"/")
				assert.True(t, strings.HasSuffix(key, ".png"))
				return nil
			},
		}

		photo, err := newParkingPhotoService(repo, cache, objectStore).
			UploadPhotoWithFile(context.Background(), parkingID, "image/png", strings.NewReader("photo-bytes"))
		require.NoError(t, err)
		require.NotNil(t, photo)
		assert.Equal(t, "photo-bytes", uploadedBody)
		assert.True(t, setCalled)
		assert.True(t, deleteListCalled)
	})

	t.Run("max photos reached returns validation error", func(t *testing.T) {
		t.Parallel()
		repo := &mocks.FakeParkingPhotoRepo{
			CountByParkingIDFn: func(_ context.Context, _ uuid.UUID) (int, error) {
				return 10, nil
			},
		}

		_, err := newParkingPhotoService(repo, &mocks.FakeParkingPhotoCache{}, &mocks.FakeObjectStore{}).
			UploadPhotoWithFile(context.Background(), uuid.New(), "image/png", strings.NewReader("x"))
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorMaxPhotosReached)
	})
}

func TestParkingPhotoService_UploadPhotoURL(t *testing.T) {
	t.Parallel()

	parkingID := uuid.New()
	repo := &mocks.FakeParkingPhotoRepo{
		CountByParkingIDFn: func(_ context.Context, id uuid.UUID) (int, error) {
			assert.Equal(t, parkingID, id)
			return 1, nil
		},
	}
	objectStore := &mocks.FakeObjectStore{
		CreateUploadLinkFn: func(_ context.Context, contentType, key string) (string, error) {
			assert.Equal(t, "image/jpeg", contentType)
			assert.Contains(t, key, "parkings/"+parkingID.String()+"/")
			assert.True(t, strings.HasSuffix(key, ".jpg"))
			return "https://upload.example.com/photo", nil
		},
	}

	url, photoID, err := newParkingPhotoService(repo, &mocks.FakeParkingPhotoCache{}, objectStore).
		UploadPhotoURL(context.Background(), parkingID, "image/jpeg")
	require.NoError(t, err)
	assert.Equal(t, "https://upload.example.com/photo", url)
	assert.NotEqual(t, uuid.Nil, photoID)
}

func TestParkingPhotoService_ConfirmPhotoUpload(t *testing.T) {
	t.Parallel()

	parkingID := uuid.New()
	photoID := uuid.New()
	setCalled := false
	deleteListCalled := false

	repo := &mocks.FakeParkingPhotoRepo{
		CountByParkingIDFn: func(_ context.Context, _ uuid.UUID) (int, error) {
			return 1, nil
		},
		AddFn: func(_ context.Context, photo *aggregate.ParkingPhoto) error {
			assert.Equal(t, entity.ParkingID(parkingID), photo.ParkingID)
			assert.False(t, photo.IsCover)
			assert.Equal(t, 2, photo.SortOrder)
			assert.Equal(t, photoID, photo.Photo.ID)
			return nil
		},
	}
	cache := &mocks.FakeParkingPhotoCache{
		SetPhotoFn: func(_ context.Context, photo *aggregate.ParkingPhoto) error {
			setCalled = true
			assert.Equal(t, photoID, photo.Photo.ID)
			return nil
		},
		DeletePhotosByParkingIDFn: func(_ context.Context, id uuid.UUID) error {
			deleteListCalled = true
			assert.Equal(t, parkingID, id)
			return nil
		},
	}

	photo, err := newParkingPhotoService(repo, cache, &mocks.FakeObjectStore{}).
		ConfirmPhotoUpload(context.Background(), parkingID, photoID, "image/webp")
	require.NoError(t, err)
	require.NotNil(t, photo)
	assert.True(t, setCalled)
	assert.True(t, deleteListCalled)
}

func TestParkingPhotoService_DownloadPhotoURL(t *testing.T) {
	t.Parallel()

	parkingID := uuid.New()
	photo := validParkingPhotoAggregate(t, parkingID, false, 1)
	downloaded := false

	cache := &mocks.FakeParkingPhotoCache{
		GetPhotoByIDFn: func(_ context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error) {
			assert.Equal(t, photo.ID, id)
			return photo, nil
		},
	}
	objectStore := &mocks.FakeObjectStore{
		CreateDownloadLinkFn: func(_ context.Context, key string) (string, error) {
			downloaded = true
			assert.Equal(t, photo.Photo.StorageKey, key)
			return "https://download.example.com/photo", nil
		},
	}

	url, err := newParkingPhotoService(&mocks.FakeParkingPhotoRepo{}, cache, objectStore).
		DownloadPhotoURL(context.Background(), photo.ID)
	require.NoError(t, err)
	assert.True(t, downloaded)
	assert.Equal(t, "https://download.example.com/photo", url)
}

func TestParkingPhotoService_DownloadPhotoFile(t *testing.T) {
	t.Parallel()

	parkingID := uuid.New()
	photo := validParkingPhotoAggregate(t, parkingID, false, 1)
	repo := &mocks.FakeParkingPhotoRepo{
		GetByIDFn: func(_ context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error) {
			assert.Equal(t, photo.ID, id)
			return photo, nil
		},
	}
	objectStore := &mocks.FakeObjectStore{
		DownloadFileFn: func(_ context.Context, key, downloadTo string) error {
			assert.Equal(t, photo.Photo.StorageKey, key)
			return os.WriteFile(downloadTo, []byte("photo-data"), 0o600)
		},
	}

	body, contentType, err := newParkingPhotoService(repo, &mocks.FakeParkingPhotoCache{}, objectStore).
		DownloadPhotoFile(context.Background(), photo.ID)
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
		parkingID := uuid.New()
		currentCover := validParkingPhotoAggregate(t, parkingID, true, 1)
		target := validParkingPhotoAggregate(t, parkingID, false, 2)
		updateAllCalled := false
		cacheSetCount := 0
		deleteListCalled := false

		cache := &mocks.FakeParkingPhotoCache{
			GetPhotoByIDFn: func(_ context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error) {
				assert.Equal(t, target.ID, id)
				return target, nil
			},
			GetPhotosByParkingIDFn: func(_ context.Context, id uuid.UUID) ([]*aggregate.ParkingPhoto, error) {
				assert.Equal(t, parkingID, id)
				return []*aggregate.ParkingPhoto{currentCover, target}, nil
			},
			SetPhotoFn: func(_ context.Context, photo *aggregate.ParkingPhoto) error {
				cacheSetCount++
				return nil
			},
			DeletePhotosByParkingIDFn: func(_ context.Context, id uuid.UUID) error {
				deleteListCalled = true
				assert.Equal(t, parkingID, id)
				return nil
			},
		}
		repo := &mocks.FakeParkingPhotoRepo{
			UpdateAllFn: func(_ context.Context, photos []*aggregate.ParkingPhoto) error {
				updateAllCalled = true
				require.Len(t, photos, 2)
				assert.False(t, currentCover.IsCover)
				assert.True(t, target.IsCover)
				return nil
			},
		}
		isCover := true

		err := newParkingPhotoService(repo, cache, &mocks.FakeObjectStore{}).
			UpdatePhoto(context.Background(), parkingID, target.ID, &isCover, nil)
		require.NoError(t, err)
		assert.True(t, updateAllCalled)
		assert.Equal(t, 2, cacheSetCount)
		assert.True(t, deleteListCalled)
	})

	t.Run("photo belonging mismatch returns validation error", func(t *testing.T) {
		t.Parallel()
		parkingID := uuid.New()
		otherParkingID := uuid.New()
		photo := validParkingPhotoAggregate(t, otherParkingID, false, 1)
		cache := &mocks.FakeParkingPhotoCache{
			GetPhotoByIDFn: func(_ context.Context, _ uuid.UUID) (*aggregate.ParkingPhoto, error) {
				return photo, nil
			},
		}

		err := newParkingPhotoService(&mocks.FakeParkingPhotoRepo{}, cache, &mocks.FakeObjectStore{}).
			UpdatePhoto(context.Background(), parkingID, photo.ID, nil, nil)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorPhotoNotBelonging)
	})
}

func TestParkingPhotoService_DeletePhoto(t *testing.T) {
	t.Parallel()

	t.Run("deleting cover photo promotes next remaining photo", func(t *testing.T) {
		t.Parallel()
		parkingID := uuid.New()
		photo := validParkingPhotoAggregate(t, parkingID, true, 1)
		next := validParkingPhotoAggregate(t, parkingID, false, 2)
		deleteCalled := false
		invalidateCalled := false
		updateCalled := false
		cacheSetCalled := false

		cache := &mocks.FakeParkingPhotoCache{
			GetPhotoByIDFn: func(_ context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error) {
				assert.Equal(t, photo.ID, id)
				return photo, nil
			},
			InvalidatePhotoFn: func(_ context.Context, photoID, id uuid.UUID) error {
				invalidateCalled = true
				assert.Equal(t, photo.ID, photoID)
				assert.Equal(t, parkingID, id)
				return nil
			},
			SetPhotoFn: func(_ context.Context, photo *aggregate.ParkingPhoto) error {
				cacheSetCalled = true
				assert.True(t, photo.IsCover)
				assert.Equal(t, next.ID, photo.ID)
				return nil
			},
		}
		repo := &mocks.FakeParkingPhotoRepo{
			DeleteFn: func(_ context.Context, id uuid.UUID) error {
				deleteCalled = true
				assert.Equal(t, photo.ID, id)
				return nil
			},
			GetByParkingIDFn: func(_ context.Context, id uuid.UUID) ([]*aggregate.ParkingPhoto, error) {
				assert.Equal(t, parkingID, id)
				return []*aggregate.ParkingPhoto{next}, nil
			},
			UpdateFn: func(_ context.Context, photo *aggregate.ParkingPhoto) error {
				updateCalled = true
				assert.Equal(t, next.ID, photo.ID)
				assert.True(t, photo.IsCover)
				return nil
			},
		}

		err := newParkingPhotoService(repo, cache, &mocks.FakeObjectStore{}).
			DeletePhoto(context.Background(), parkingID, photo.ID)
		require.NoError(t, err)
		assert.True(t, deleteCalled)
		assert.True(t, invalidateCalled)
		assert.True(t, updateCalled)
		assert.True(t, cacheSetCalled)
	})

	t.Run("not found returns mapped error", func(t *testing.T) {
		t.Parallel()
		repo := &mocks.FakeParkingPhotoRepo{
			GetByIDFn: func(_ context.Context, _ uuid.UUID) (*aggregate.ParkingPhoto, error) {
				return nil, repoerrs.ErrParkingPhotoNotFound
			},
		}

		err := newParkingPhotoService(repo, &mocks.FakeParkingPhotoCache{}, &mocks.FakeObjectStore{}).
			DeletePhoto(context.Background(), uuid.New(), uuid.New())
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
		parkingID := uuid.New()
		p1 := validParkingPhotoAggregate(t, parkingID, true, 1)
		p2 := validParkingPhotoAggregate(t, parkingID, false, 2)
		updateAllCalled := false
		deleteListCalled := false
		cacheSetCount := 0

		cache := &mocks.FakeParkingPhotoCache{
			GetPhotosByParkingIDFn: func(_ context.Context, id uuid.UUID) ([]*aggregate.ParkingPhoto, error) {
				assert.Equal(t, parkingID, id)
				return []*aggregate.ParkingPhoto{p1, p2}, nil
			},
			SetPhotoFn: func(_ context.Context, photo *aggregate.ParkingPhoto) error {
				cacheSetCount++
				return nil
			},
			DeletePhotosByParkingIDFn: func(_ context.Context, id uuid.UUID) error {
				deleteListCalled = true
				assert.Equal(t, parkingID, id)
				return nil
			},
		}
		repo := &mocks.FakeParkingPhotoRepo{
			UpdateAllFn: func(_ context.Context, photos []*aggregate.ParkingPhoto) error {
				updateAllCalled = true
				require.Len(t, photos, 2)
				assert.Equal(t, p2.ID, photos[0].ID)
				assert.True(t, photos[0].IsCover)
				assert.Equal(t, 1, photos[0].SortOrder)
				assert.Equal(t, p1.ID, photos[1].ID)
				assert.False(t, photos[1].IsCover)
				assert.Equal(t, 2, photos[1].SortOrder)
				return nil
			},
		}

		err := newParkingPhotoService(repo, cache, &mocks.FakeObjectStore{}).
			ReorderPhotos(context.Background(), parkingID, []uuid.UUID{p2.ID, p1.ID})
		require.NoError(t, err)
		assert.True(t, updateAllCalled)
		assert.Equal(t, 2, cacheSetCount)
		assert.True(t, deleteListCalled)
	})

	t.Run("count mismatch returns validation error", func(t *testing.T) {
		t.Parallel()
		parkingID := uuid.New()
		p1 := validParkingPhotoAggregate(t, parkingID, true, 1)
		cache := &mocks.FakeParkingPhotoCache{
			GetPhotosByParkingIDFn: func(_ context.Context, _ uuid.UUID) ([]*aggregate.ParkingPhoto, error) {
				return []*aggregate.ParkingPhoto{p1}, nil
			},
		}

		err := newParkingPhotoService(&mocks.FakeParkingPhotoRepo{}, cache, &mocks.FakeObjectStore{}).
			ReorderPhotos(context.Background(), parkingID, []uuid.UUID{})
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})
}

func TestParkingPhotoService_BulkUploadPhotos(t *testing.T) {
	t.Parallel()

	parkingID := uuid.New()
	setCount := 0
	deleteListCalled := false
	uploadedKeys := make([]string, 0, 2)

	repo := &mocks.FakeParkingPhotoRepo{
		CountByParkingIDFn: func(_ context.Context, id uuid.UUID) (int, error) {
			assert.Equal(t, parkingID, id)
			return 0, nil
		},
		BulkAddFn: func(_ context.Context, photos []*aggregate.ParkingPhoto) error {
			require.Len(t, photos, 2)
			assert.True(t, photos[0].IsCover)
			assert.False(t, photos[1].IsCover)
			assert.Equal(t, 1, photos[0].SortOrder)
			assert.Equal(t, 2, photos[1].SortOrder)
			return nil
		},
	}
	cache := &mocks.FakeParkingPhotoCache{
		SetPhotoFn: func(_ context.Context, photo *aggregate.ParkingPhoto) error {
			setCount++
			return nil
		},
		DeletePhotosByParkingIDFn: func(_ context.Context, id uuid.UUID) error {
			deleteListCalled = true
			assert.Equal(t, parkingID, id)
			return nil
		},
	}
	objectStore := &mocks.FakeObjectStore{
		UploadFileFn: func(_ context.Context, body io.Reader, contentType, key string) error {
			uploadedKeys = append(uploadedKeys, key)
			assert.True(t, contentType == "image/png" || contentType == "image/jpeg")
			_, err := io.ReadAll(body)
			require.NoError(t, err)
			return nil
		},
	}

	photos, err := newParkingPhotoService(repo, cache, objectStore).
		BulkUploadPhotos(context.Background(), parkingID, []dto.PhotoUploadInput{
			{ContentType: "image/png", Body: strings.NewReader("one")},
			{ContentType: "image/jpeg", Body: strings.NewReader("two")},
		})
	require.NoError(t, err)
	require.Len(t, photos, 2)
	assert.Len(t, uploadedKeys, 2)
	assert.Equal(t, 2, setCount)
	assert.True(t, deleteListCalled)
}
