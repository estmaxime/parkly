package dto

import "io"

// PhotoUploadInput carries one file of an upload.
type PhotoUploadInput struct {
	ContentType string
	Body        io.Reader
}

// PhotoFile is a photo's image. The reader of Body must close it.
type PhotoFile struct {
	Body        io.ReadCloser
	ContentType string
	// Size is 0 when storage didn't say.
	Size int64
}
