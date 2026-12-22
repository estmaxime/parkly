// Package objects reads objects back from the photo bucket. shared/storage/s3
// writes objects and pre-signs links but has no GetObject or HeadObject, so
// this package fetches objects through pre-signed download links. Once the
// shared client can read objects itself, this package can go.
package objects

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
)

// firstByte is the Range that Exists asks for: enough to learn whether the object is there.
const firstByte = "bytes=0-0"

// ErrUnexpectedStatus is an answer from object storage the reader can't use.
var ErrUnexpectedStatus = errors.New("object storage answered with an unexpected status")

// LinkCreator pre-signs download links. *s3.S3Client from shared/storage/s3 is one.
type LinkCreator interface {
	CreateDownloadLink(ctx context.Context, key string) (string, error)
}

// Reader reads objects with plain HTTP GETs on pre-signed download links.
type Reader struct {
	links  LinkCreator
	client *http.Client
}

var _ service.PhotoObjectReader = (*Reader)(nil)

// NewReader returns a Reader that pre-signs links with links and fetches them with client.
func NewReader(links LinkCreator, client *http.Client) *Reader {
	return &Reader{links: links, client: client}
}

// Open returns the object's content and its size (0 if storage didn't say).
// The caller closes it.
func (r *Reader) Open(ctx context.Context, key string) (io.ReadCloser, int64, error) {
	resp, err := r.get(ctx, key, "")
	if err != nil {
		return nil, 0, err
	}

	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()

		return nil, 0, fmt.Errorf("objects: get %s: %w: %d", key, ErrUnexpectedStatus, resp.StatusCode)
	}

	return resp.Body, max(resp.ContentLength, 0), nil
}

// Exists reports whether an object is stored under key. It asks for the first
// byte only; an empty object answers 416, which still means it exists.
func (r *Reader) Exists(ctx context.Context, key string) (bool, error) {
	resp, err := r.get(ctx, key, firstByte)
	if err != nil {
		return false, err
	}

	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusOK, http.StatusPartialContent, http.StatusRequestedRangeNotSatisfiable:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("objects: look up %s: %w: %d", key, ErrUnexpectedStatus, resp.StatusCode)
	}
}

// get sends a GET for key on a freshly pre-signed link, with byteRange as
// its Range header when it isn't empty.
func (r *Reader) get(ctx context.Context, key, byteRange string) (*http.Response, error) {
	link, err := r.links.CreateDownloadLink(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("objects: pre-sign %s: %w", key, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("objects: build request for %s: %w", key, err)
	}

	if byteRange != "" {
		req.Header.Set("Range", byteRange)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("objects: get %s: %w", key, err)
	}

	return resp, nil
}
