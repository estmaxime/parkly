package object

import (
	"context"
	"io"
)

type ObjectStore interface {
	GetBucketName() string
	TestConnection(ctx context.Context) error
	UploadFile(ctx context.Context, body io.Reader, contentType string, key string) error
	DownloadFile(ctx context.Context, key string, downloadTo string) error
	CreateUploadLink(ctx context.Context, contentType string, key string) (string, error)
	CreateDownloadLink(ctx context.Context, key string) (string, error)
}
