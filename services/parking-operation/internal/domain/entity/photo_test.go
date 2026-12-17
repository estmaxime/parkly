package entity_test

import (
	"errors"
	"testing"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
)

func TestPhoto_NewPhoto(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name        string
		contentType string
		storageKey  string
		wantErr     error
	}{
		{name: "jpeg", contentType: "image/jpeg", storageKey: "users/avatar.jpg"},
		{name: "png", contentType: "image/png", storageKey: "users/avatar.png"},
		{name: "gif", contentType: "image/gif", storageKey: "users/avatar.gif"},
		{name: "webp", contentType: "image/webp", storageKey: "users/avatar.webp"},
		{name: "unsupported type", contentType: "image/tiff", storageKey: "users/avatar.tiff", wantErr: errs.ErrUnsupportedContentType},
		{name: "empty type", storageKey: "users/avatar", wantErr: errs.ErrUnsupportedContentType},
		{name: "empty storage key", contentType: "image/jpeg", wantErr: errs.ErrInvalidStorageKey},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			photo, err := entity.NewPhoto(testCase.contentType, testCase.storageKey)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
			if testCase.wantErr == nil && photo.StorageKey != testCase.storageKey {
				t.Fatalf("expected storage key %q, got %q", testCase.storageKey, photo.StorageKey)
			}
		})
	}
}
