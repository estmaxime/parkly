package local

import (
	"context"
	"fmt"
	"github.com/PureTeamLead/parkly/pkg/storage/object"
	"io"
	"os"
	"path/filepath"
)

var allowedImageMIME = map[string]string{
	"image/jpeg": "jpg",
	"image/png":  "png",
	"image/gif":  "gif",
	"image/webp": "webp",
}

type StorageClient struct {
	cfg *StorageConfig
}

func NewClient(cfg *StorageConfig) (*StorageClient, error) {
	if err := os.MkdirAll(cfg.Dir, 0700); err != nil {
		return nil, fmt.Errorf("failed to init local storage directory: %w", err)
	}

	return &StorageClient{
		cfg: cfg,
	}, nil
}

func (c *StorageClient) GetBucketName() string {
	return c.cfg.Dir
}

func (c *StorageClient) TestConnection(_ context.Context) error {
	_, err := os.Stat(c.cfg.Dir)
	return err
}

func (c *StorageClient) UploadFile(_ context.Context, body io.Reader, contentType string, key string) error {
	ext, ok := allowedImageMIME[contentType]
	if !ok {
		return object.ErrIncompatibleContentType
	}

	filePath := filepath.Join(c.cfg.Dir, key+"."+ext)
	// O_EXCL ensures we never overwrite an existing file.
	out, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o644)
	if err != nil {
		return object.ErrFileCreatingFailed
	}
	defer out.Close()

	if _, err = io.Copy(out, body); err != nil {
		_ = os.Remove(key)
		return object.ErrFileWritingFailed
	}

	return nil
}

func (c *StorageClient) DownloadFile(_ context.Context, key string, downloadTo string) error {
	path, err := c.findFile(key)
	if err != nil {
		return object.ErrFileNotFound
	}

	var f *os.File
	f, err = os.Open(path)
	if err != nil {
		return object.ErrFileNotFound
	}
	defer f.Close()

	out, err := os.Create(downloadTo)
	if err != nil {
		return object.ErrFileCreatingFailed
	}
	defer out.Close()

	if _, err = io.Copy(out, f); err != nil {
		return object.ErrFileWritingFailed
	}

	return nil
}

func (c *StorageClient) CreateUploadLink(_ context.Context, _ string, _ string) (string, error) {
	return "", object.ErrNotImplemented
}

func (c *StorageClient) CreateDownloadLink(_ context.Context, _ string) (string, error) {
	return "", object.ErrNotImplemented
}

// findFile locates the file on disk by UUID, independent of extension.
func (c *StorageClient) findFile(key string) (string, error) {
	matches, err := filepath.Glob(filepath.Join(c.cfg.Dir, key+".*"))
	if err != nil {
		return "", fmt.Errorf("glob: %w", err)
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("not found")
	}
	return matches[0], nil
}
