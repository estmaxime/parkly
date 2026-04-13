package dto

import (
	"github.com/google/uuid"
	"io"
)

// PhotoUploadInput carries one file in a bulk upload request.
type PhotoUploadInput struct {
	ContentType string
	Body        io.Reader
}

// PhotoDownloadResult is one entry in a bulk download response.
// The caller MUST close Body — closing also removes the backing temp file.
type PhotoDownloadResult struct {
	PhotoID     uuid.UUID
	SortOrder   int
	IsCover     bool
	ContentType string
	Body        io.ReadCloser
}
