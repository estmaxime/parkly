package handler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/estmaxime/parkly/services/user/internal/service/errs"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/oapi"
)

// imageField is the multipart field uploadMyAvatar reads the image from.
const imageField = "image"

var (
	errNoImage          = errors.New("no image field in the multipart body")
	errBadImageName     = errors.New("image file extension not allowed")
	errEmptyImage       = errors.New("empty image")
	errNotAnImage       = errors.New("image content is not an allowed image type")
	errMalformedRequest = errors.New("malformed multipart body")
)

// GetMyAvatar implements GET /v1/users/me/avatar.
func (h *Handler) GetMyAvatar(ctx context.Context, _ oapi.GetMyAvatarRequestObject) (oapi.GetMyAvatarResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	file, err := h.avatars.OpenAvatar(ctx, userID)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	// The response closes file.Body once it is written.
	return oapi.GetMyAvatar200ImageResponse{
		Body:          file.Body,
		ContentType:   file.ContentType,
		ContentLength: file.Size,
	}, nil
}

// UploadMyAvatar implements PUT /v1/users/me/avatar. The whole image is read
// into memory, which the server's body limit bounds.
func (h *Handler) UploadMyAvatar(
	ctx context.Context,
	request oapi.UploadMyAvatarRequestObject,
) (oapi.UploadMyAvatarResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	image, err := readImage(request.Body)
	if err != nil {
		return nil, err
	}

	if err := h.avatars.UploadAvatar(ctx, userID, image.contentType, bytes.NewReader(image.data)); err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.UploadMyAvatar204Response{}, nil
}

// CreateMyAvatarUploadUrl implements POST /v1/users/me/avatar/upload-url.
func (h *Handler) CreateMyAvatarUploadUrl(
	ctx context.Context,
	request oapi.CreateMyAvatarUploadUrlRequestObject,
) (oapi.CreateMyAvatarUploadUrlResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	url, err := h.avatars.AvatarUploadURL(ctx, userID, string(request.Body.ContentType))
	if err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.CreateMyAvatarUploadUrl200JSONResponse{UploadUrl: url}, nil
}

// ConfirmMyAvatarUpload implements POST /v1/users/me/avatar/confirm.
func (h *Handler) ConfirmMyAvatarUpload(
	ctx context.Context,
	request oapi.ConfirmMyAvatarUploadRequestObject,
) (oapi.ConfirmMyAvatarUploadResponseObject, error) {
	userID, err := callerID(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.avatars.ConfirmAvatarUpload(ctx, userID, string(request.Body.ContentType)); err != nil {
		return nil, err //nolint:wrapcheck // the error handler maps service errors
	}

	return oapi.ConfirmMyAvatarUpload204Response{}, nil
}

// uploadedImage is an image read from a multipart body.
type uploadedImage struct {
	data []byte
	// contentType is sniffed from data, not taken from the client.
	contentType string
}

// readImage returns the image in the multipart body's image field.
func readImage(body *multipart.Reader) (*uploadedImage, error) {
	for {
		part, err := body.NextPart()
		if errors.Is(err, io.EOF) {
			return nil, errs.ErrValidationFailed(`Send the image in the form field "image".`, errNoImage)
		}

		if err != nil {
			return nil, multipartError(err)
		}

		if part.FormName() != imageField {
			continue
		}

		switch strings.ToLower(filepath.Ext(part.FileName())) {
		case ".jpg", ".jpeg", ".png", ".webp":
		default:
			return nil, errs.ErrValidationFailed("The image file must end in .jpg, .jpeg, .png or .webp.", errBadImageName)
		}

		data, err := io.ReadAll(part)
		if err != nil {
			return nil, multipartError(err)
		}

		if len(data) == 0 {
			return nil, errs.ErrValidationFailed("The image is empty.", errEmptyImage)
		}

		switch contentType := http.DetectContentType(data); contentType {
		case "image/jpeg", "image/png", "image/webp":
			return &uploadedImage{data: data, contentType: contentType}, nil
		default:
			return nil, errs.ErrValidationFailed("The file is not a JPEG, PNG or WebP image.",
				fmt.Errorf("%w: %s", errNotAnImage, contentType))
		}
	}
}

// multipartError keeps a body-too-large error (413) and turns any other read
// failure into a 400.
func multipartError(err error) error {
	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		return fmt.Errorf("read multipart body: %w", err)
	}

	return errs.ErrValidationFailed("The multipart body is malformed.", fmt.Errorf("%w: %w", errMalformedRequest, err))
}
