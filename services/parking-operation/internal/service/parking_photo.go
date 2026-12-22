package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/parking-operation/internal/repository/errs"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
)

const (
	// MaxPhotosPerParking is how many photos a listing may hold.
	MaxPhotosPerParking = 10
	// ParkingStorageKeyPrefix starts the object storage key of every parking photo.
	ParkingStorageKeyPrefix = "parkings"
)

var (
	errUnsupportedContentType = errors.New("allowed: image/jpeg, image/png, image/gif, image/webp")
	errCoverCannotBeUnset     = errors.New("is_cover can only be set to true")
	errNotUploaded            = errors.New("no object at the photo's storage key")
	errNoImages               = errors.New("no images in the upload")
	errIncompleteOrder        = errors.New("photo_ids does not list every photo once")
)

// ParkingPhotoRepository stores the photos attached to listings.
type ParkingPhotoRepository interface {
	Add(ctx context.Context, photo *aggregate.ParkingPhoto) error
	BulkAdd(ctx context.Context, photos []*aggregate.ParkingPhoto) error
	GetByID(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error)
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error)
	// UpdateAll stores the cover flag and sort order of photos of one listing in one transaction.
	UpdateAll(ctx context.Context, photos []*aggregate.ParkingPhoto) error
	Delete(ctx context.Context, id uuid.UUID) error
	CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error)
}

// ParkingPhotoCache caches single photos and each listing's photo list.
type ParkingPhotoCache interface {
	SetPhoto(ctx context.Context, photo *aggregate.ParkingPhoto) error
	GetPhotoByID(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error)
	SetPhotosByParkingID(ctx context.Context, parkingID uuid.UUID, photos []*aggregate.ParkingPhoto) error
	GetPhotosByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error)
	DeletePhotosByParkingID(ctx context.Context, parkingID uuid.UUID) error
	// InvalidatePhoto evicts the single-photo entry and the listing's photo list.
	InvalidatePhoto(ctx context.Context, photoID, parkingID uuid.UUID) error
}

// PhotoObjectStore writes the image files to object storage and pre-signs
// links to them. *s3.S3Client from shared/storage/s3 is the implementation.
type PhotoObjectStore interface {
	UploadFile(ctx context.Context, body io.Reader, contentType, key string) error
	// CreateUploadLink returns a pre-signed URL to PUT the object with contentType.
	CreateUploadLink(ctx context.Context, contentType, key string) (string, error)
	// CreateDownloadLink returns a pre-signed URL to GET the object.
	CreateDownloadLink(ctx context.Context, key string) (string, error)
}

// PhotoObjectReader reads the image files back from object storage, which
// shared/storage/s3 can't do.
type PhotoObjectReader interface {
	// Open returns the object's content and its size (0 if unknown). The caller closes it.
	Open(ctx context.Context, key string) (io.ReadCloser, int64, error)
	Exists(ctx context.Context, key string) (bool, error)
}

// ParkingPhotoService manages listings' photos. Every write is for the
// listing's owner or an admin only.
type ParkingPhotoService struct {
	tx          Transactor
	listing     listingPublisher
	photos      ParkingPhotoRepository
	cache       ParkingPhotoCache
	objectStore PhotoObjectStore
	objects     PhotoObjectReader
	parkings    ParkingReader
}

// NewParkingPhotoService returns a ParkingPhotoService. parkings is used to
// check that a listing exists and that the caller may change it.
func NewParkingPhotoService(
	tx Transactor,
	events EventPublisher,
	photos ParkingPhotoRepository,
	cache ParkingPhotoCache,
	objectStore PhotoObjectStore,
	objects PhotoObjectReader,
	parkings ParkingReader,
) *ParkingPhotoService {
	return &ParkingPhotoService{
		tx:          tx,
		listing:     listingPublisher{parkings: parkings, photos: photos, events: events},
		photos:      photos,
		cache:       cache,
		objectStore: objectStore,
		objects:     objects,
		parkings:    parkings,
	}
}

// BulkUploadPhotos uploads the files to object storage, then stores them all
// with one BulkAdd. If an upload fails nothing is stored; the objects already
// uploaded are left for the bucket's lifecycle rules. The first photo of a
// listing becomes its cover.
func (s *ParkingPhotoService) BulkUploadPhotos(
	ctx context.Context,
	caller Caller,
	parkingID uuid.UUID,
	inputs []dto.PhotoUploadInput,
) ([]*aggregate.ParkingPhoto, error) {
	if len(inputs) == 0 {
		return nil, errs.ErrValidationFailed("at least one image is required", errNoImages)
	}

	exts := make([]string, len(inputs))

	for i, in := range inputs {
		ext, err := photoExtension(in.ContentType)
		if err != nil {
			return nil, err
		}

		exts[i] = ext
	}

	count, err := s.authorizeAndCountPhotos(ctx, caller, parkingID)
	if err != nil {
		return nil, err
	}

	if count+len(inputs) > MaxPhotosPerParking {
		return nil, errs.ErrMaxPhotosReached(fmt.Sprintf("a parking holds at most %d photos (it has %d, adding %d)",
			MaxPhotosPerParking, count, len(inputs)))
	}

	photos := make([]*aggregate.ParkingPhoto, 0, len(inputs))

	for i, in := range inputs {
		photoID := uuid.Must(uuid.NewV7())
		key := parkingPhotoKey(parkingID, photoID, exts[i])

		if err := s.objectStore.UploadFile(ctx, in.Body, in.ContentType, key); err != nil {
			return nil, errs.ErrInternal("upload photo", fmt.Errorf("upload file %d: %w", i, err))
		}

		photo, err := newParkingPhoto(parkingID, photoID, in.ContentType, key, count+i)
		if err != nil {
			return nil, err
		}

		photos = append(photos, photo)
	}

	if err := s.changePhotos(ctx, parkingID, func(ctx context.Context) error {
		return s.photos.BulkAdd(ctx, photos) //nolint:wrapcheck // changePhotos maps it
	}); err != nil {
		return nil, err
	}

	s.refreshCache(ctx, parkingID, photos)

	return photos, nil
}

// UploadPhotoURL reserves a photo id and returns a pre-signed URL to upload
// it straight to object storage. ConfirmPhotoUpload adds it to the listing.
func (s *ParkingPhotoService) UploadPhotoURL(
	ctx context.Context,
	caller Caller,
	parkingID uuid.UUID,
	contentType string,
) (string, uuid.UUID, error) {
	ext, err := photoExtension(contentType)
	if err != nil {
		return "", uuid.Nil, err
	}

	count, err := s.authorizeAndCountPhotos(ctx, caller, parkingID)
	if err != nil {
		return "", uuid.Nil, err
	}

	if count >= MaxPhotosPerParking {
		return "", uuid.Nil, errs.ErrMaxPhotosReached(fmt.Sprintf("a parking holds at most %d photos", MaxPhotosPerParking))
	}

	photoID := uuid.Must(uuid.NewV7())

	uploadURL, err := s.objectStore.CreateUploadLink(ctx, contentType, parkingPhotoKey(parkingID, photoID, ext))
	if err != nil {
		return "", uuid.Nil, errs.ErrInternal("create upload link", err)
	}

	return uploadURL, photoID, nil
}

// ConfirmPhotoUpload adds a photo uploaded through UploadPhotoURL to the
// listing. contentType must be the one the upload URL was made for.
func (s *ParkingPhotoService) ConfirmPhotoUpload(
	ctx context.Context,
	caller Caller,
	parkingID, photoID uuid.UUID,
	contentType string,
) (*aggregate.ParkingPhoto, error) {
	ext, err := photoExtension(contentType)
	if err != nil {
		return nil, err
	}

	count, err := s.authorizeAndCountPhotos(ctx, caller, parkingID)
	if err != nil {
		return nil, err
	}

	_, err = s.photos.GetByID(ctx, photoID)

	switch {
	case err == nil:
		return nil, errs.ErrPhotoAlreadyExists("this photo is already confirmed", repoerrs.ErrPhotoAlreadyExists)
	case !errors.Is(err, repoerrs.ErrParkingPhotoNotFound):
		return nil, errs.MapRepoError(err)
	}

	if count >= MaxPhotosPerParking {
		return nil, errs.ErrMaxPhotosReached(fmt.Sprintf("a parking holds at most %d photos", MaxPhotosPerParking))
	}

	key := parkingPhotoKey(parkingID, photoID, ext)

	uploaded, err := s.objects.Exists(ctx, key)
	if err != nil {
		return nil, errs.ErrInternal("check uploaded photo", err)
	}

	if !uploaded {
		return nil, errs.NewAppError("nothing was uploaded for this photo id and content type",
			errs.ErrorParkingPhotoNotFound, errNotUploaded)
	}

	photo, err := newParkingPhoto(parkingID, photoID, contentType, key, count)
	if err != nil {
		return nil, err
	}

	err = s.changePhotos(ctx, parkingID, func(ctx context.Context) error {
		return s.photos.Add(ctx, photo) //nolint:wrapcheck // changePhotos maps it
	})
	if err != nil {
		return nil, err
	}

	s.refreshCache(ctx, parkingID, []*aggregate.ParkingPhoto{photo})

	return photo, nil
}

// DownloadPhotoFile returns the photo's image. The caller must close its Body.
func (s *ParkingPhotoService) DownloadPhotoFile(ctx context.Context, parkingID, photoID uuid.UUID) (*dto.PhotoFile, error) {
	photo, err := s.parkingPhoto(ctx, parkingID, photoID)
	if err != nil {
		return nil, err
	}

	body, size, err := s.objects.Open(ctx, photo.Photo.StorageKey)
	if err != nil {
		return nil, errs.ErrInternal("download photo", err)
	}

	return &dto.PhotoFile{Body: body, ContentType: photo.Photo.ContentType, Size: size}, nil
}

// DownloadPhotoURL returns a short-lived pre-signed URL to download the photo.
func (s *ParkingPhotoService) DownloadPhotoURL(ctx context.Context, parkingID, photoID uuid.UUID) (string, error) {
	photo, err := s.parkingPhoto(ctx, parkingID, photoID)
	if err != nil {
		return "", err
	}

	downloadURL, err := s.objectStore.CreateDownloadLink(ctx, photo.Photo.StorageKey)
	if err != nil {
		return "", errs.ErrInternal("create download link", err)
	}

	return downloadURL, nil
}

// UpdatePhoto makes the photo the cover (isCover can only be true) and/or
// moves it to sortOrder, shifting the photos in between. Positions are
// renumbered from 1, and a sortOrder past the end moves it last.
func (s *ParkingPhotoService) UpdatePhoto(
	ctx context.Context,
	caller Caller,
	parkingID, photoID uuid.UUID,
	isCover *bool,
	sortOrder *int,
) error {
	if isCover != nil && !*isCover {
		return errs.ErrValidationFailed("is_cover can only be set to true: a parking always has a cover", errCoverCannotBeUnset)
	}

	if err := s.authorizePhoto(ctx, caller, parkingID, photoID); err != nil {
		return err
	}

	photos, err := s.photos.GetByParkingID(ctx, parkingID)
	if err != nil {
		return errs.MapRepoError(err)
	}

	if sortOrder != nil {
		photos = movePhoto(photos, photoID, *sortOrder)
	}

	for i, photo := range photos {
		photo.SortOrder = i + 1

		if isCover != nil {
			photo.IsCover = photo.ID == photoID
		}
	}

	return s.storeOrder(ctx, parkingID, photos)
}

// DeletePhoto removes the photo from the listing. Its object is left for the
// bucket's lifecycle rules. The remaining photos are renumbered, and if the
// cover was deleted the first one becomes the cover.
func (s *ParkingPhotoService) DeletePhoto(ctx context.Context, caller Caller, parkingID, photoID uuid.UUID) error {
	if err := s.authorizePhoto(ctx, caller, parkingID, photoID); err != nil {
		return err
	}

	var remaining []*aggregate.ParkingPhoto

	err := s.changePhotos(ctx, parkingID, func(ctx context.Context) error {
		if err := s.photos.Delete(ctx, photoID); err != nil {
			return err //nolint:wrapcheck // changePhotos maps it
		}

		var err error

		remaining, err = s.photos.GetByParkingID(ctx, parkingID)
		if err != nil {
			return err //nolint:wrapcheck // changePhotos maps it
		}

		renumberAfterDelete(remaining)

		return s.photos.UpdateAll(ctx, remaining) //nolint:wrapcheck // changePhotos maps it
	})
	if err != nil {
		return err
	}

	bestEffort(ctx, "invalidate photo", s.cache.InvalidatePhoto(ctx, photoID, parkingID))
	s.refreshCache(ctx, parkingID, remaining)

	return nil
}

// renumberAfterDelete closes the gap a deleted photo left. If the cover was deleted, the first
// photo becomes the cover.
func renumberAfterDelete(photos []*aggregate.ParkingPhoto) {
	hasCover := slices.ContainsFunc(photos, func(photo *aggregate.ParkingPhoto) bool { return photo.IsCover })

	for i, photo := range photos {
		photo.SortOrder = i + 1

		if !hasCover {
			photo.IsCover = i == 0
		}
	}
}

// ReorderPhotos sets the order of all the listing's photos; the first one
// becomes the cover. Every photo must be listed exactly once.
func (s *ParkingPhotoService) ReorderPhotos(ctx context.Context, caller Caller, parkingID uuid.UUID, photoIDs []uuid.UUID) error {
	if err := authorizeParking(ctx, s.parkings, caller, parkingID); err != nil {
		return err
	}

	existing, err := s.photos.GetByParkingID(ctx, parkingID)
	if err != nil {
		return errs.MapRepoError(err)
	}

	if len(photoIDs) != len(existing) {
		return errs.ErrValidationFailed(
			fmt.Sprintf("photo_ids must list all %d photos of the parking exactly once", len(existing)), errIncompleteOrder)
	}

	byID := make(map[uuid.UUID]*aggregate.ParkingPhoto, len(existing))
	for _, photo := range existing {
		byID[photo.ID] = photo
	}

	ordered := make([]*aggregate.ParkingPhoto, 0, len(photoIDs))

	for i, id := range photoIDs {
		photo, ok := byID[id]
		if !ok {
			return errs.ErrPhotoNotBelonging(fmt.Sprintf("photo %s does not belong to parking %s", id, parkingID))
		}

		photo.SortOrder = i + 1
		photo.IsCover = i == 0
		ordered = append(ordered, photo)
	}

	return s.storeOrder(ctx, parkingID, ordered)
}

// changePhotos runs write, which changes the listing's photos, and publishes the listing, in one
// transaction. write uses only the repository, and returns its errors as they are.
func (s *ParkingPhotoService) changePhotos(
	ctx context.Context, parkingID uuid.UUID, write func(ctx context.Context) error,
) error {
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := write(ctx); err != nil {
			return err
		}

		return s.listing.changed(ctx, parkingID)
	})
	if err != nil {
		return errs.MapRepoError(err)
	}

	return nil
}

// storeOrder saves the photos' cover flags and positions and refreshes the cache.
func (s *ParkingPhotoService) storeOrder(ctx context.Context, parkingID uuid.UUID, photos []*aggregate.ParkingPhoto) error {
	err := s.changePhotos(ctx, parkingID, func(ctx context.Context) error {
		return s.photos.UpdateAll(ctx, photos) //nolint:wrapcheck // changePhotos maps it
	})
	if err != nil {
		return err
	}

	s.refreshCache(ctx, parkingID, photos)

	return nil
}

// refreshCache caches the changed photos and drops the listing's cached photo list.
func (s *ParkingPhotoService) refreshCache(ctx context.Context, parkingID uuid.UUID, photos []*aggregate.ParkingPhoto) {
	for _, photo := range photos {
		bestEffort(ctx, "set photo", s.cache.SetPhoto(ctx, photo))
	}

	bestEffort(ctx, "delete photo list", s.cache.DeletePhotosByParkingID(ctx, parkingID))
}

// authorizeAndCountPhotos checks that the caller may add photos to the
// listing, then returns how many it already has.
func (s *ParkingPhotoService) authorizeAndCountPhotos(ctx context.Context, caller Caller, parkingID uuid.UUID) (int, error) {
	if err := authorizeParking(ctx, s.parkings, caller, parkingID); err != nil {
		return 0, err
	}

	count, err := s.photos.CountByParkingID(ctx, parkingID)
	if err != nil {
		return 0, errs.MapRepoError(err)
	}

	return count, nil
}

// authorizePhoto checks that the caller may change the listing's photos and
// that the photo belongs to that listing.
func (s *ParkingPhotoService) authorizePhoto(ctx context.Context, caller Caller, parkingID, photoID uuid.UUID) error {
	if err := authorizeParking(ctx, s.parkings, caller, parkingID); err != nil {
		return err
	}

	_, err := s.parkingPhoto(ctx, parkingID, photoID)

	return err
}

// parkingPhoto returns the photo if it belongs to the listing; a photo of
// another listing is not found, as the URL names both.
func (s *ParkingPhotoService) parkingPhoto(ctx context.Context, parkingID, photoID uuid.UUID) (*aggregate.ParkingPhoto, error) {
	photo, err := s.cachedPhoto(ctx, photoID)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if photo.ParkingID.UUID() != parkingID {
		return nil, errs.ErrParkingPhotoNotFound("the parking has no photo with the specified ID")
	}

	return photo, nil
}

// cachedPhoto reads one photo from the cache first, then the database.
func (s *ParkingPhotoService) cachedPhoto(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error) {
	if cached, err := s.cache.GetPhotoByID(ctx, id); err == nil {
		return cached, nil
	}

	photo, err := s.photos.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get parking photo: %w", err)
	}

	bestEffort(ctx, "set photo", s.cache.SetPhoto(ctx, photo))

	return photo, nil
}

// movePhoto returns photos with photoID moved to the 1-based position,
// clamped to the list.
func movePhoto(photos []*aggregate.ParkingPhoto, photoID uuid.UUID, position int) []*aggregate.ParkingPhoto {
	var moved *aggregate.ParkingPhoto

	rest := make([]*aggregate.ParkingPhoto, 0, len(photos))

	for _, photo := range photos {
		if photo.ID == photoID {
			moved = photo

			continue
		}

		rest = append(rest, photo)
	}

	if moved == nil {
		return photos
	}

	index := min(max(position, 1), len(photos)) - 1

	out := make([]*aggregate.ParkingPhoto, 0, len(photos))
	out = append(out, rest[:index]...)
	out = append(out, moved)

	return append(out, rest[index:]...)
}

// newParkingPhoto builds the photo stored at key; existing is how many photos
// the listing already has, so the first one becomes the cover.
func newParkingPhoto(parkingID, photoID uuid.UUID, contentType, key string, existing int) (*aggregate.ParkingPhoto, error) {
	photo, err := entity.NewPhoto(contentType, key)
	if err != nil {
		return nil, errs.ErrValidationFailed("invalid photo: "+innermost(err), err)
	}

	photo.ID = photoID

	parkingPhoto, err := aggregate.NewParkingPhoto(entity.ParkingID(parkingID), photo, existing == 0, existing+1)
	if err != nil {
		return nil, errs.ErrValidationFailed("invalid photo: "+innermost(err), err)
	}

	parkingPhoto.ID = photoID

	return parkingPhoto, nil
}

// photoExtension returns the file extension stored for an image content type.
func photoExtension(contentType string) (string, error) {
	switch contentType {
	case "image/jpeg", "image/jpg":
		return "jpg", nil
	case "image/png":
		return "png", nil
	case "image/gif":
		return "gif", nil
	case "image/webp":
		return "webp", nil
	default:
		return "", errs.ErrValidationFailed("unsupported image content type: "+contentType, errUnsupportedContentType)
	}
}

func parkingPhotoKey(parkingID, photoID uuid.UUID, ext string) string {
	return fmt.Sprintf("%s/%s/%s.%s", ParkingStorageKeyPrefix, parkingID, photoID, ext)
}
