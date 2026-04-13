package entity_test

import (
	"testing"

	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPhoto(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		contentType string
		storageKey  string
		wantErr     error
	}{
		{
			name:        "jpeg accepted",
			contentType: "image/jpeg",
			storageKey:  "photos/photo.jpg",
		},
		{
			name:        "png accepted",
			contentType: "image/png",
			storageKey:  "photos/photo.png",
		},
		{
			name:        "webp accepted",
			contentType: "image/webp",
			storageKey:  "photos/photo.webp",
		},
		{
			name:        "gif accepted",
			contentType: "image/gif",
			storageKey:  "photos/photo.gif",
		},
		{
			name:        "unsupported content type",
			contentType: "application/pdf",
			storageKey:  "photos/doc.pdf",
			wantErr:     errs.ErrUnsupportedContentType,
		},
		{
			name:        "empty storage key",
			contentType: "image/jpeg",
			storageKey:  "",
			wantErr:     errs.ErrInvalidStorageKey,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p, err := entity.NewPhoto(tt.contentType, tt.storageKey)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, p)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, p)
			assert.Equal(t, tt.contentType, p.ContentType)
			assert.Equal(t, tt.storageKey, p.StorageKey)
			assert.NotEmpty(t, p.ID)
		})
	}
}
