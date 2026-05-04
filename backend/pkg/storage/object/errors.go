package object

import "errors"

var (
	ErrIncompatibleContentType = errors.New("incompatible content type")
	ErrNotImplemented          = errors.New("the method could not be used")
	ErrFileCreatingFailed      = errors.New("failed to create file on disk")
	ErrFileWritingFailed       = errors.New("failed to write file to disk")
	ErrFileNotFound            = errors.New("file not found")
)
