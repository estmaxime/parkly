package application

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/utils"

	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	"github.com/google/uuid"
)

const (
	maxPhotosPerParking     = 10
	ParkingStorageKeyPrefix = "parkings"
)

type ParkingPhotoRepository interface {
	Add(ctx context.Context, photo *aggregate.ParkingPhoto) error
	BulkAdd(ctx context.Context, photos []*aggregate.ParkingPhoto) error
	GetByID(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error)
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error)
	Update(ctx context.Context, photo *aggregate.ParkingPhoto) error
	UpdateAll(ctx context.Context, photos []*aggregate.ParkingPhoto) error
	Delete(ctx context.Context, id uuid.UUID) error
	CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error)
}

type ParkingPhotoCache interface {
	SetPhoto(ctx context.Context, photo *aggregate.ParkingPhoto) error
	GetPhotoByID(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error)
	DeletePhoto(ctx context.Context, id uuid.UUID) error
	SetPhotosByParkingID(ctx context.Context, parkingID uuid.UUID, photos []*aggregate.ParkingPhoto) error
	GetPhotosByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error)
	DeletePhotosByParkingID(ctx context.Context, parkingID uuid.UUID) error
	// InvalidatePhoto atomically evicts the single-photo entry and the parking's photo list.
	InvalidatePhoto(ctx context.Context, photoID uuid.UUID, parkingID uuid.UUID) error
}

type PhotoObjectStore interface {
	UploadFile(ctx context.Context, body io.Reader, contentType string, key string) error
	DownloadFile(ctx context.Context, key string, dst string) error
	CreateUploadLink(ctx context.Context, contentType string, key string) (string, error)
	CreateDownloadLink(ctx context.Context, key string) (string, error)
}

type ParkingPhotoService struct {
	photos      ParkingPhotoRepository
	cache       ParkingPhotoCache
	objectStore PhotoObjectStore
	parkings    ParkingReader
}

// NewParkingPhotoService builds the service. parkings is used to check that the caller
// owns a listing (or is an admin) before changing its photos.
func NewParkingPhotoService(
	photos ParkingPhotoRepository,
	cache ParkingPhotoCache,
	objectStore PhotoObjectStore,
	parkings ParkingReader,
) *ParkingPhotoService {
	return &ParkingPhotoService{photos: photos, cache: cache, objectStore: objectStore, parkings: parkings}
}

// UploadPhotoWithFile uploads a parking photo from a stream, persists metadata, and returns the aggregate.
// The first photo for a parking becomes the cover automatically.
// Only the listing's owner or an admin may add photos.
func (s *ParkingPhotoService) UploadPhotoWithFile(
	ctx context.Context,
	userID, parkingID uuid.UUID,
	role, contentType string,
	body io.Reader,
) (*aggregate.ParkingPhoto, error) {
	const op = "ParkingPhotoService.UploadPhotoWithFile"

	ext, ok := utils.AvatarMIMEToExt(contentType)
	if !ok {
		return nil, errs.NewAppError(
			fmt.Sprintf("unsupported content type: %s", contentType),
			errs.ErrorValidationFailed,
			fmt.Errorf("allowed: image/jpeg, image/png, image/gif, image/webp"),
		)
	}

	count, err := s.authorizeAndCountPhotos(ctx, userID, parkingID, role)
	if err != nil {
		return nil, err
	}
	if count >= maxPhotosPerParking {
		return nil, errs.ErrMaxPhotosReached(fmt.Sprintf("cannot add more than %d photos for a single parking", maxPhotosPerParking))
	}

	photoID := uuid.Must(uuid.NewV7())
	key := parkingPhotoKey(parkingID, photoID, ext)

	if err = s.objectStore.UploadFile(ctx, body, contentType, key); err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: upload to object store", op), err)
	}

	entityPhoto, err := entity.NewPhoto(contentType, key)
	if err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: create photo entity", op), err)
	}
	entityPhoto.ID = photoID

	pp, err := aggregate.NewParkingPhoto(entity.ParkingID(parkingID), entityPhoto, count == 0, count+1)
	if err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: create parking photo aggregate", op), err)
	}
	pp.ID = photoID

	if err = s.photos.Add(ctx, pp); err != nil {
		return nil, errs.MapRepoError(err)
	}

	_ = s.cache.SetPhoto(ctx, pp)
	_ = s.cache.DeletePhotosByParkingID(ctx, parkingID)
	return pp, nil
}

// UploadPhotoURL generates a presigned S3 PUT URL for a new parking photo.
// Returns the presigned URL and the reserved photo ID to pass to ConfirmPhotoUpload.
// Only the listing's owner or an admin may add photos.
func (s *ParkingPhotoService) UploadPhotoURL(
	ctx context.Context,
	userID, parkingID uuid.UUID,
	role, contentType string,
) (string, uuid.UUID, error) {
	const op = "ParkingPhotoService.UploadPhotoURL"

	ext, ok := utils.AvatarMIMEToExt(contentType)
	if !ok {
		return "", uuid.Nil, errs.NewAppError(
			fmt.Sprintf("unsupported content type: %s", contentType),
			errs.ErrorValidationFailed,
			fmt.Errorf("allowed: image/jpeg, image/png, image/gif, image/webp"),
		)
	}

	count, err := s.authorizeAndCountPhotos(ctx, userID, parkingID, role)
	if err != nil {
		return "", uuid.Nil, err
	}
	if count >= maxPhotosPerParking {
		return "", uuid.Nil, errs.ErrMaxPhotosReached(fmt.Sprintf("cannot add more than %d photos for a single parking", maxPhotosPerParking))
	}

	photoID := uuid.Must(uuid.NewV7())
	key := parkingPhotoKey(parkingID, photoID, ext)

	presignedURL, err := s.objectStore.CreateUploadLink(ctx, contentType, key)
	if err != nil {
		return "", uuid.Nil, errs.ErrInternal(fmt.Sprintf("%s: create presigned upload link", op), err)
	}

	return presignedURL, photoID, nil
}

// ConfirmPhotoUpload persists photo metadata after a client-side direct-to-S3 upload.
// photoID must be the ID returned by UploadPhotoURL.
// Only the listing's owner or an admin may add photos.
func (s *ParkingPhotoService) ConfirmPhotoUpload(
	ctx context.Context,
	userID, parkingID, photoID uuid.UUID,
	role, contentType string,
) (*aggregate.ParkingPhoto, error) {
	const op = "ParkingPhotoService.ConfirmPhotoUpload"

	ext, ok := utils.AvatarMIMEToExt(contentType)
	if !ok {
		return nil, errs.NewAppError(
			fmt.Sprintf("unsupported content type: %s", contentType),
			errs.ErrorValidationFailed,
			fmt.Errorf("allowed: image/jpeg, image/png, image/gif, image/webp"),
		)
	}

	count, err := s.authorizeAndCountPhotos(ctx, userID, parkingID, role)
	if err != nil {
		return nil, err
	}
	if count >= maxPhotosPerParking {
		return nil, errs.ErrMaxPhotosReached(fmt.Sprintf("cannot add more than %d photos for a single parking", maxPhotosPerParking))
	}

	key := parkingPhotoKey(parkingID, photoID, ext)

	entityPhoto, err := entity.NewPhoto(contentType, key)
	if err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: create photo entity", op), err)
	}
	entityPhoto.ID = photoID

	pp, err := aggregate.NewParkingPhoto(entity.ParkingID(parkingID), entityPhoto, count == 0, count+1)
	if err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: create parking photo aggregate", op), err)
	}
	pp.ID = photoID

	if err = s.photos.Add(ctx, pp); err != nil {
		return nil, errs.MapRepoError(err)
	}

	_ = s.cache.SetPhoto(ctx, pp)
	_ = s.cache.DeletePhotosByParkingID(ctx, parkingID)
	return pp, nil
}

// DownloadPhotoFile fetches a parking photo from object storage and returns it as a ReadCloser.
// Returns ErrParkingPhotoNotFound immediately if the photo is not in the repo — no S3 fallback.
// Callers MUST close the returned reader — closing also removes the temp file.
func (s *ParkingPhotoService) DownloadPhotoFile(ctx context.Context, photoID uuid.UUID) (io.ReadCloser, string, error) {
	const op = "ParkingPhotoService.DownloadPhotoFile"

	pp, err := s.cachedPhoto(ctx, photoID)
	if err != nil {
		if errors.Is(err, repoerrs.ErrParkingPhotoNotFound) {
			return nil, "", errs.ErrParkingPhotoNotFound("parking photo with the provided ID does not exist")
		}
		return nil, "", errs.MapRepoError(err)
	}

	tmp, err := os.CreateTemp("", "parkly-parking-photo-*")
	if err != nil {
		return nil, "", errs.ErrInternal(fmt.Sprintf("%s: create temp file", op), err)
	}
	tmpName := tmp.Name()
	tmp.Close()

	if err = s.objectStore.DownloadFile(ctx, pp.Photo.StorageKey, tmpName); err != nil {
		_ = os.Remove(tmpName)
		return nil, "", errs.ErrInternal(fmt.Sprintf("%s: download from object store", op), err)
	}

	f, err := os.Open(tmpName)
	if err != nil {
		_ = os.Remove(tmpName)
		return nil, "", errs.ErrInternal(fmt.Sprintf("%s: open downloaded file", op), err)
	}

	return f, pp.Photo.ContentType, nil
}

// DownloadPhotoURL returns a short-lived presigned GET URL for a parking photo.
// Returns ErrParkingPhotoNotFound immediately if the photo is not in the repo — no S3 fallback.
func (s *ParkingPhotoService) DownloadPhotoURL(ctx context.Context, photoID uuid.UUID) (string, error) {
	const op = "ParkingPhotoService.DownloadPhotoURL"

	pp, err := s.cachedPhoto(ctx, photoID)
	if err != nil {
		if errors.Is(err, repoerrs.ErrParkingPhotoNotFound) {
			return "", errs.ErrParkingPhotoNotFound("parking photo with the provided ID does not exist")
		}
		return "", errs.MapRepoError(err)
	}

	url, err := s.objectStore.CreateDownloadLink(ctx, pp.Photo.StorageKey)
	if err != nil {
		return "", errs.ErrInternal(fmt.Sprintf("%s: create presigned download link", op), err)
	}

	return url, nil
}

// UpdatePhoto updates the isCover flag and/or sortOrder of a photo.
// When promoting a photo to cover, the previous cover is demoted atomically via UpdateAll.
// Only the listing's owner or an admin may change its photos.
func (s *ParkingPhotoService) UpdatePhoto(
	ctx context.Context,
	userID, parkingID, photoID uuid.UUID,
	role string,
	isCover *bool,
	sortOrder *int,
) error {
	const op = "ParkingPhotoService.UpdatePhoto"

	photo, err := s.ownedPhoto(ctx, userID, parkingID, photoID, role)
	if err != nil {
		return err
	}

	if isCover != nil && *isCover && !photo.IsCover {
		existing, listErr := s.cachedPhotosByParkingID(ctx, parkingID)
		if listErr != nil {
			return errs.MapRepoError(listErr)
		}
		toUpdate := make([]*aggregate.ParkingPhoto, 0, len(existing))
		for _, p := range existing {
			if p.IsCover && p.ID != photoID {
				p.IsCover = false
				toUpdate = append(toUpdate, p)
			}
		}
		photo.IsCover = true
		toUpdate = append(toUpdate, photo)
		if err = s.photos.UpdateAll(ctx, toUpdate); err != nil {
			return errs.MapRepoError(err)
		}
		for _, p := range toUpdate {
			_ = s.cache.SetPhoto(ctx, p)
		}
		_ = s.cache.DeletePhotosByParkingID(ctx, parkingID)
		return nil
	}

	if sortOrder != nil {
		photo.SortOrder = *sortOrder
	}

	if err = s.photos.Update(ctx, photo); err != nil {
		return errs.MapRepoError(err)
	}
	_ = s.cache.SetPhoto(ctx, photo)
	_ = s.cache.DeletePhotosByParkingID(ctx, parkingID)
	return nil
}

// DeletePhoto removes photo metadata from the repo and busts the cache.
// The object in S3 is intentionally NOT deleted — lifecycle policies handle physical cleanup.
// If the deleted photo was the cover, the next remaining photo is promoted to cover.
// Only the listing's owner or an admin may delete its photos.
func (s *ParkingPhotoService) DeletePhoto(ctx context.Context, userID, parkingID, photoID uuid.UUID, role string) error {
	const op = "ParkingPhotoService.DeletePhoto"

	if _, err := s.ownedPhoto(ctx, userID, parkingID, photoID, role); err != nil {
		return err
	}

	if err := s.photos.Delete(ctx, photoID); err != nil {
		return errs.MapRepoError(err)
	}
	// Evict the deleted photo and the stale parking list in one call.
	_ = s.cache.InvalidatePhoto(ctx, photoID, parkingID)

	remaining, listErr := s.photos.GetByParkingID(ctx, parkingID)
	if listErr == nil && len(remaining) > 0 {
		for i, remainingPhoto := range remaining {
			remainingPhoto.SortOrder = i + 1
			remainingPhoto.IsCover = i == 0
		}
		_ = s.photos.UpdateAll(ctx, remaining)
		for _, remainingPhoto := range remaining {
			_ = s.cache.SetPhoto(ctx, remainingPhoto)
		}
	}

	return nil
}

// ReorderPhotos atomically reorders all photos for a parking listing.
// photoIDs defines the desired display order; index 0 becomes the cover.
// Every existing photo ID must appear exactly once — the count must match.
// Only the listing's owner or an admin may reorder its photos.
func (s *ParkingPhotoService) ReorderPhotos(
	ctx context.Context,
	userID, parkingID uuid.UUID,
	role string,
	photoIDs []uuid.UUID,
) error {
	const op = "ParkingPhotoService.ReorderPhotos"

	if err := s.authorizeOwner(ctx, userID, parkingID, role); err != nil {
		return err
	}

	existing, err := s.cachedPhotosByParkingID(ctx, parkingID)
	if err != nil {
		return errs.MapRepoError(err)
	}

	if len(photoIDs) != len(existing) {
		return errs.ErrValidationFailed(fmt.Sprintf("%s: photo_ids must contain all %d photos for this parking", op, len(existing)))
	}

	byID := make(map[uuid.UUID]*aggregate.ParkingPhoto, len(existing))
	for _, p := range existing {
		byID[p.ID] = p
	}

	updated := make([]*aggregate.ParkingPhoto, 0, len(photoIDs))
	for i, id := range photoIDs {
		p, ok := byID[id]
		if !ok {
			return errs.ErrPhotoNotBelonging(fmt.Sprintf("photo %s does not belong to parking %s", id, parkingID))
		}
		p.SortOrder = i + 1
		p.IsCover = i == 0
		updated = append(updated, p)
	}

	if err = s.photos.UpdateAll(ctx, updated); err != nil {
		return errs.MapRepoError(err)
	}
	for _, p := range updated {
		_ = s.cache.SetPhoto(ctx, p)
	}
	_ = s.cache.DeletePhotosByParkingID(ctx, parkingID)
	return nil
}

// BulkUploadPhotos uploads multiple photos for a single parking listing in one operation.
// All files are uploaded to S3 first; on any S3 failure the method returns immediately and
// no metadata is written to the repo (already-uploaded objects become orphans cleaned up by
// S3 lifecycle rules). On success, all metadata is persisted via a single BulkAdd call.
// Only the listing's owner or an admin may add photos.
func (s *ParkingPhotoService) BulkUploadPhotos(
	ctx context.Context,
	userID, parkingID uuid.UUID,
	role string,
	inputs []dto.PhotoUploadInput,
) ([]*aggregate.ParkingPhoto, error) {
	const op = "ParkingPhotoService.BulkUploadPhotos"

	if len(inputs) == 0 {
		return nil, errs.ErrValidationFailed(fmt.Sprintf("%s: at least one file required", op))
	}

	count, err := s.authorizeAndCountPhotos(ctx, userID, parkingID, role)
	if err != nil {
		return nil, err
	}
	if count+len(inputs) > maxPhotosPerParking {
		return nil, errs.ErrMaxPhotosReached(
			fmt.Sprintf("upload would exceed the %d-photo limit (current: %d, adding: %d)",
				maxPhotosPerParking, count, len(inputs)),
		)
	}

	// Validate all MIME types up front before touching S3.
	exts := make([]string, len(inputs))
	for i, in := range inputs {
		ext, ok := utils.AvatarMIMEToExt(in.ContentType)
		if !ok {
			return nil, errs.NewAppError(
				fmt.Sprintf("input[%d]: unsupported content type: %s", i, in.ContentType),
				errs.ErrorValidationFailed,
				fmt.Errorf("allowed: image/jpeg, image/png, image/gif, image/webp"),
			)
		}
		exts[i] = ext
	}

	// Upload all files to S3, building aggregates as we go.
	photos := make([]*aggregate.ParkingPhoto, 0, len(inputs))
	for i, in := range inputs {
		photoID := uuid.Must(uuid.NewV7())
		key := parkingPhotoKey(parkingID, photoID, exts[i])

		if err = s.objectStore.UploadFile(ctx, in.Body, in.ContentType, key); err != nil {
			return nil, errs.ErrInternal(
				fmt.Sprintf("%s: upload file %d to object store", op, i),
				err,
			)
		}

		entityPhoto, newErr := entity.NewPhoto(in.ContentType, key)
		if newErr != nil {
			return nil, errs.ErrInternal(fmt.Sprintf("%s: create photo entity %d", op, i), newErr)
		}
		entityPhoto.ID = photoID

		isCover := (count + i) == 0
		pp, newErr := aggregate.NewParkingPhoto(entity.ParkingID(parkingID), entityPhoto, isCover, count+i+1)
		if newErr != nil {
			return nil, errs.ErrInternal(fmt.Sprintf("%s: create aggregate %d", op, i), newErr)
		}
		pp.ID = photoID
		photos = append(photos, pp)
	}

	if err = s.photos.BulkAdd(ctx, photos); err != nil {
		return nil, errs.MapRepoError(err)
	}

	for _, pp := range photos {
		_ = s.cache.SetPhoto(ctx, pp)
	}
	_ = s.cache.DeletePhotosByParkingID(ctx, parkingID)
	return photos, nil
}

// BulkGetPhotosByParkingID downloads all photos for a parking listing concurrently.
// If the parking has no photos, an empty slice is returned without error.
// Each PhotoDownloadResult.Body MUST be closed by the caller — closing removes the temp file.
func (s *ParkingPhotoService) BulkGetPhotosByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*dto.PhotoDownloadResult, error) {
	const op = "ParkingPhotoService.BulkGetPhotosByParkingID"

	all, err := s.cachedPhotosByParkingID(ctx, parkingID)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	if len(all) == 0 {
		return []*dto.PhotoDownloadResult{}, nil
	}

	type result struct {
		idx int
		*dto.PhotoDownloadResult
		err error
	}

	resultCh := make(chan result, len(all))

	for i, pp := range all {
		go func(idx int, pp *aggregate.ParkingPhoto) {
			tmp, tmpErr := os.CreateTemp("", "parkly-parking-photo-bulk-*")
			if tmpErr != nil {
				resultCh <- result{idx: idx, err: errs.ErrInternal(
					fmt.Sprintf("%s: create temp file for photo %s", op, pp.ID),
					tmpErr,
				)}
				return
			}
			tmpName := tmp.Name()
			tmp.Close()

			if dlErr := s.objectStore.DownloadFile(ctx, pp.Photo.StorageKey, tmpName); dlErr != nil {
				_ = os.Remove(tmpName)
				resultCh <- result{idx: idx, err: errs.ErrInternal(
					fmt.Sprintf("%s: download photo %s from object store", op, pp.ID),
					dlErr,
				)}
				return
			}

			f, openErr := os.Open(tmpName)
			if openErr != nil {
				_ = os.Remove(tmpName)
				resultCh <- result{idx: idx, err: errs.ErrInternal(
					fmt.Sprintf("%s: open temp file for photo %s", op, pp.ID),
					openErr,
				)}
				return
			}

			resultCh <- result{
				idx: idx,
				PhotoDownloadResult: &dto.PhotoDownloadResult{
					PhotoID:     pp.ID,
					SortOrder:   pp.SortOrder,
					IsCover:     pp.IsCover,
					ContentType: pp.Photo.ContentType,
					Body:        f,
				},
			}
		}(i, pp)
	}

	ordered := make([]*dto.PhotoDownloadResult, len(all))
	var firstErr error
	var opened []io.ReadCloser

	for range all {
		r := <-resultCh
		if r.err != nil {
			if firstErr == nil {
				firstErr = r.err
			}
			continue
		}
		opened = append(opened, r.Body)
		ordered[r.idx] = r.PhotoDownloadResult
	}

	if firstErr != nil {
		for _, rc := range opened {
			_ = rc.Close()
		}
		return nil, firstErr
	}

	return ordered, nil
}

// authorizeOwner looks up the parking listing and lets only its owner or an admin through,
// with the same rule as ParkingService. A missing listing maps to ErrParkingNotFound.
func (s *ParkingPhotoService) authorizeOwner(ctx context.Context, userID, parkingID uuid.UUID, role string) error {
	p, err := s.parkings.GetParkingByID(ctx, parkingID)
	if err != nil {
		return errs.MapRepoError(err)
	}

	return authorizeParkingOwner(p, userID, role)
}

// authorizeAndCountPhotos checks that the caller may add photos to the listing, then
// returns how many photos it already has.
func (s *ParkingPhotoService) authorizeAndCountPhotos(
	ctx context.Context,
	userID, parkingID uuid.UUID,
	role string,
) (int, error) {
	if err := s.authorizeOwner(ctx, userID, parkingID, role); err != nil {
		return 0, err
	}

	count, err := s.photos.CountByParkingID(ctx, parkingID)
	if err != nil {
		return 0, errs.MapRepoError(err)
	}

	return count, nil
}

// ownedPhoto checks that the caller may change the listing's photos, then loads the photo
// and makes sure it belongs to that listing.
func (s *ParkingPhotoService) ownedPhoto(
	ctx context.Context,
	userID, parkingID, photoID uuid.UUID,
	role string,
) (*aggregate.ParkingPhoto, error) {
	if err := s.authorizeOwner(ctx, userID, parkingID, role); err != nil {
		return nil, err
	}

	photo, err := s.cachedPhoto(ctx, photoID)
	if err != nil {
		if errors.Is(err, repoerrs.ErrParkingPhotoNotFound) {
			return nil, errs.ErrParkingPhotoNotFound("parking photo with the provided ID does not exist")
		}

		return nil, errs.MapRepoError(err)
	}

	if photo.ParkingID.UUID() != parkingID {
		return nil, errs.ErrPhotoNotBelonging("photo does not belong to the specified parking")
	}

	return photo, nil
}

// cachedPhoto is the cache-aside helper for single parking-photo lookups.
// All internal reads by photo ID must go through here.
func (s *ParkingPhotoService) cachedPhoto(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error) {
	if cached, err := s.cache.GetPhotoByID(ctx, id); err == nil {
		return cached, nil
	}

	pp, err := s.photos.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	_ = s.cache.SetPhoto(ctx, pp)
	return pp, nil
}

// cachedPhotosByParkingID is the cache-aside helper for parking photo list lookups.
func (s *ParkingPhotoService) cachedPhotosByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error) {
	if cached, err := s.cache.GetPhotosByParkingID(ctx, parkingID); err == nil {
		return cached, nil
	}

	photos, err := s.photos.GetByParkingID(ctx, parkingID)
	if err != nil {
		return nil, err
	}
	_ = s.cache.SetPhotosByParkingID(ctx, parkingID, photos)
	return photos, nil
}

func parkingPhotoKey(parkingID, photoID uuid.UUID, ext string) string {
	return fmt.Sprintf("%s/%s/%s.%s", ParkingStorageKeyPrefix, parkingID.String(), photoID.String(), ext)
}
