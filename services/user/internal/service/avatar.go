package service

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/service/errs"
)

// avatarKeyPrefix is the object storage prefix of every user's files.
const avatarKeyPrefix = "users"

var (
	errUnsupportedAvatarType = errors.New("unsupported avatar content type")
	errNoAvatar              = errors.New("user has no avatar")
	errNotUploaded           = errors.New("nothing was uploaded to the pre-signed url")
)

// OpenAvatar returns the user's avatar image. The caller closes its Body.
func (s *UserService) OpenAvatar(ctx context.Context, id uuid.UUID) (*dto.AvatarFile, error) {
	user, err := s.cachedUser(ctx, id)
	if err != nil {
		return nil, err
	}

	if user.AvatarStorageKey == nil || user.AvatarContentType == nil {
		return nil, errs.ErrAvatarNotFound("You have no avatar.", errNoAvatar)
	}

	body, size, err := s.avatarReader.Open(ctx, *user.AvatarStorageKey)
	if err != nil {
		return nil, errs.ErrInternal("UserService.OpenAvatar: open stored avatar", err)
	}

	return &dto.AvatarFile{Body: body, ContentType: *user.AvatarContentType, Size: size}, nil
}

// UploadAvatar stores body as the user's new avatar. Each upload gets its own
// key, so the previous image is left behind for a storage lifecycle rule to
// delete.
func (s *UserService) UploadAvatar(ctx context.Context, id uuid.UUID, contentType string, body io.Reader) error {
	ext, err := avatarExtension(contentType)
	if err != nil {
		return err
	}

	key := fmt.Sprintf("%s/%s/avatars/%s.%s", avatarKeyPrefix, id, uuid.New(), ext)

	if err := s.avatars.UploadFile(ctx, body, contentType, key); err != nil {
		return errs.ErrInternal("UserService.UploadAvatar: upload to object storage", err)
	}

	return s.setAvatar(ctx, id, key, contentType)
}

// AvatarUploadURL returns a pre-signed URL the app uploads a new avatar to,
// with contentType, before it calls ConfirmAvatarUpload.
func (s *UserService) AvatarUploadURL(ctx context.Context, id uuid.UUID, contentType string) (string, error) {
	key, err := presignedAvatarKey(id, contentType)
	if err != nil {
		return "", err
	}

	url, err := s.avatars.CreateUploadLink(ctx, contentType, key)
	if err != nil {
		return "", errs.ErrInternal("UserService.AvatarUploadURL: pre-sign upload", err)
	}

	return url, nil
}

// ConfirmAvatarUpload makes the image uploaded to the AvatarUploadURL for
// contentType the user's avatar.
func (s *UserService) ConfirmAvatarUpload(ctx context.Context, id uuid.UUID, contentType string) error {
	key, err := presignedAvatarKey(id, contentType)
	if err != nil {
		return err
	}

	exists, err := s.avatarReader.Exists(ctx, key)
	if err != nil {
		return errs.ErrInternal("UserService.ConfirmAvatarUpload: look up the upload", err)
	}

	if !exists {
		return errs.ErrAvatarNotFound("Nothing was uploaded to the upload URL for this content type.", errNotUploaded)
	}

	return s.setAvatar(ctx, id, key, contentType)
}

// AvatarDownloadURL returns a short-lived URL to download the user's avatar.
func (s *UserService) AvatarDownloadURL(ctx context.Context, id uuid.UUID) (string, error) {
	user, err := s.cachedUser(ctx, id)
	if err != nil {
		return "", err
	}

	if user.AvatarStorageKey == nil {
		return "", errs.ErrAvatarNotFound("The user has no avatar.", errNoAvatar)
	}

	url, err := s.avatars.CreateDownloadLink(ctx, *user.AvatarStorageKey)
	if err != nil {
		return "", errs.ErrInternal("UserService.AvatarDownloadURL: pre-sign download", err)
	}

	return url, nil
}

func (s *UserService) setAvatar(ctx context.Context, id uuid.UUID, key, contentType string) error {
	if err := s.users.SetAvatar(ctx, id, key, contentType); err != nil {
		return errs.MapRepoError(err)
	}

	s.dropCached(ctx, id)

	return nil
}

// presignedAvatarKey is where the app uploads an avatar of contentType
// through a pre-signed URL. It is fixed per content type, so confirming the
// upload needs nothing but the content type.
func presignedAvatarKey(id uuid.UUID, contentType string) (string, error) {
	ext, err := avatarExtension(contentType)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s/%s/avatar.%s", avatarKeyPrefix, id, ext), nil
}

// avatarExtension returns the file extension of a supported avatar image type.
func avatarExtension(contentType string) (string, error) {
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
		return "", errs.ErrValidationFailed("The image must be a JPEG, PNG, GIF or WebP.",
			fmt.Errorf("%w: %q", errUnsupportedAvatarType, contentType))
	}
}
