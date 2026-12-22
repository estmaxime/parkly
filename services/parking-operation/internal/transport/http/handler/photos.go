package handler

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"

	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/logger"

	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/http/oapi"
)

const (
	// maxFormMemory is how much of a multipart upload is kept in memory; the
	// rest goes to temporary files. The body limit caps the whole request.
	maxFormMemory = 32 << 20
	// imagesField is the multipart field of uploadParkingPhotos.
	imagesField = "images"
	// maxImagesPerUpload is the spec's maxItems for images.
	maxImagesPerUpload = 10
)

var (
	errImageCount       = errors.New("wrong number of images")
	errImageContentType = errors.New("image part without a Content-Type")
)

// UploadParkingPhotos adds 1 to 10 images to a listing. The validator doesn't
// read multipart bodies, so the images are checked here.
func (h *Handler) UploadParkingPhotos(
	ctx context.Context,
	request oapi.UploadParkingPhotosRequestObject,
) (oapi.UploadParkingPhotosResponseObject, error) {
	c, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	form, err := request.Body.ReadForm(maxFormMemory)
	if err != nil {
		return nil, errs.ErrValidationFailed("the body must be multipart/form-data with an images field", err)
	}

	defer removeForm(ctx, form)

	inputs, closeFiles, err := openImages(form.File[imagesField])
	defer closeFiles()

	if err != nil {
		return nil, err
	}

	photos, err := h.photos.BulkUploadPhotos(ctx, c, request.ParkingId, inputs)
	if err != nil {
		return nil, err
	}

	items := make([]oapi.ParkingPhoto, 0, len(photos))
	for _, p := range photos {
		items = append(items, toParkingPhoto(p))
	}

	return oapi.UploadParkingPhotos201JSONResponse{Items: items}, nil
}

// CreateParkingPhotoUploadUrl returns a pre-signed URL to upload one photo.
func (h *Handler) CreateParkingPhotoUploadUrl( //nolint:revive // name from the spec's operationId
	ctx context.Context,
	request oapi.CreateParkingPhotoUploadUrlRequestObject,
) (oapi.CreateParkingPhotoUploadUrlResponseObject, error) {
	c, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	uploadURL, photoID, err := h.photos.UploadPhotoURL(ctx, c, request.ParkingId, string(request.Body.ContentType))
	if err != nil {
		return nil, err
	}

	return oapi.CreateParkingPhotoUploadUrl200JSONResponse{PhotoId: photoID, UploadUrl: uploadURL}, nil
}

// ConfirmParkingPhotoUpload adds a photo uploaded through a pre-signed URL.
func (h *Handler) ConfirmParkingPhotoUpload(
	ctx context.Context,
	request oapi.ConfirmParkingPhotoUploadRequestObject,
) (oapi.ConfirmParkingPhotoUploadResponseObject, error) {
	c, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	photo, err := h.photos.ConfirmPhotoUpload(ctx, c, request.ParkingId, request.PhotoId, string(request.Body.ContentType))
	if err != nil {
		return nil, err
	}

	return oapi.ConfirmParkingPhotoUpload200JSONResponse(toParkingPhoto(photo)), nil
}

// ReorderParkingPhotos sets the order of all the listing's photos.
func (h *Handler) ReorderParkingPhotos(
	ctx context.Context,
	request oapi.ReorderParkingPhotosRequestObject,
) (oapi.ReorderParkingPhotosResponseObject, error) {
	c, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.photos.ReorderPhotos(ctx, c, request.ParkingId, request.Body.PhotoIds); err != nil {
		return nil, err
	}

	return oapi.ReorderParkingPhotos204Response{}, nil
}

// UpdateParkingPhoto makes a photo the cover and/or moves it.
func (h *Handler) UpdateParkingPhoto(
	ctx context.Context,
	request oapi.UpdateParkingPhotoRequestObject,
) (oapi.UpdateParkingPhotoResponseObject, error) {
	c, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	err = h.photos.UpdatePhoto(ctx, c, request.ParkingId, request.PhotoId, request.Body.IsCover, request.Body.SortOrder)
	if err != nil {
		return nil, err
	}

	return oapi.UpdateParkingPhoto204Response{}, nil
}

// DeleteParkingPhoto removes a photo from a listing.
func (h *Handler) DeleteParkingPhoto(
	ctx context.Context,
	request oapi.DeleteParkingPhotoRequestObject,
) (oapi.DeleteParkingPhotoResponseObject, error) {
	c, err := caller(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.photos.DeletePhoto(ctx, c, request.ParkingId, request.PhotoId); err != nil {
		return nil, err
	}

	return oapi.DeleteParkingPhoto204Response{}, nil
}

// GetParkingPhotoUrl returns a short-lived URL to download a photo.
func (h *Handler) GetParkingPhotoUrl( //nolint:revive // name from the spec's operationId
	ctx context.Context,
	request oapi.GetParkingPhotoUrlRequestObject,
) (oapi.GetParkingPhotoUrlResponseObject, error) {
	downloadURL, err := h.photos.DownloadPhotoURL(ctx, request.ParkingId, request.PhotoId)
	if err != nil {
		return nil, err
	}

	return oapi.GetParkingPhotoUrl200JSONResponse{PhotoId: request.PhotoId, DownloadUrl: downloadURL}, nil
}

// GetParkingPhotoFile streams a photo's image.
func (h *Handler) GetParkingPhotoFile(
	ctx context.Context,
	request oapi.GetParkingPhotoFileRequestObject,
) (oapi.GetParkingPhotoFileResponseObject, error) {
	file, err := h.photos.DownloadPhotoFile(ctx, request.ParkingId, request.PhotoId)
	if err != nil {
		return nil, err
	}

	// The generated response closes Body once it is copied.
	return oapi.GetParkingPhotoFile200ImageResponse{Body: file.Body, ContentType: file.ContentType, ContentLength: file.Size}, nil
}

// openImages opens the uploaded images. The returned func closes every file
// opened so far and is safe to call when err is set.
func openImages(headers []*multipart.FileHeader) ([]dto.PhotoUploadInput, func(), error) {
	var files []multipart.File

	closeAll := func() {
		for _, f := range files {
			_ = f.Close()
		}
	}

	if len(headers) == 0 || len(headers) > maxImagesPerUpload {
		return nil, closeAll, errs.ErrValidationFailed(
			fmt.Sprintf("send 1 to %d files in the %s field", maxImagesPerUpload, imagesField), errImageCount)
	}

	inputs := make([]dto.PhotoUploadInput, 0, len(headers))

	for _, header := range headers {
		contentType := header.Header.Get("Content-Type")
		if contentType == "" {
			return nil, closeAll, errs.ErrValidationFailed(
				fmt.Sprintf("image %q has no Content-Type", header.Filename), errImageContentType)
		}

		file, err := header.Open()
		if err != nil {
			return nil, closeAll, errs.ErrValidationFailed(fmt.Sprintf("image %q can't be read", header.Filename), err)
		}

		files = append(files, file)
		inputs = append(inputs, dto.PhotoUploadInput{ContentType: contentType, Body: file})
	}

	return inputs, closeAll, nil
}

// removeForm deletes the temporary files of an upload; a failure only leaves
// files in the temp directory, so it is logged.
func removeForm(ctx context.Context, form *multipart.Form) {
	if err := form.RemoveAll(); err != nil {
		if l, ok := logger.FromCtx(ctx); ok {
			l.Warn("remove multipart temp files", zap.Error(err))
		}
	}
}
