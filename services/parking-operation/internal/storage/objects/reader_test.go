package objects_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/estmaxime/parkly/services/parking-operation/internal/storage/objects"
)

// links pre-signs links to a test server: the key is the path.
type links struct{ base string }

func (l links) CreateDownloadLink(_ context.Context, key string) (string, error) {
	return l.base + "/" + key, nil
}

type failingLinks struct{}

func (failingLinks) CreateDownloadLink(context.Context, string) (string, error) {
	return "", errors.New("no credentials")
}

// newReader serves objects (key -> content) the way S3 does: 404 for a
// missing key, 206 for a satisfiable Range, 416 for a Range on an empty object.
func newReader(t *testing.T, objectsByKey map[string]string, status int) *objects.Reader {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status != 0 {
			w.WriteHeader(status)

			return
		}

		content, ok := objectsByKey[r.URL.Path[1:]]

		switch {
		case !ok:
			w.WriteHeader(http.StatusNotFound)
		case r.Header.Get("Range") == "bytes=0-0" && content == "":
			w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
		case r.Header.Get("Range") == "bytes=0-0":
			w.WriteHeader(http.StatusPartialContent)

			if _, err := io.WriteString(w, content[:1]); err != nil {
				t.Errorf("write: %v", err)
			}
		default:
			if _, err := io.WriteString(w, content); err != nil {
				t.Errorf("write: %v", err)
			}
		}
	}))
	t.Cleanup(srv.Close)

	return objects.NewReader(links{base: srv.URL}, srv.Client())
}

func TestOpen(t *testing.T) {
	t.Parallel()

	r := newReader(t, map[string]string{"parkings/1/photo.png": "png bytes"}, 0)

	body, size, err := r.Open(t.Context(), "parkings/1/photo.png")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer body.Close()

	got, err := io.ReadAll(body)
	if err != nil || string(got) != "png bytes" || size != int64(len("png bytes")) {
		t.Fatalf("Open read %q (size %d), %v", got, size, err)
	}

	if _, _, err := r.Open(t.Context(), "parkings/1/missing.png"); !errors.Is(err, objects.ErrUnexpectedStatus) {
		t.Fatalf("Open of a missing object: got %v, want ErrUnexpectedStatus", err)
	}
}

func TestExists(t *testing.T) {
	t.Parallel()

	r := newReader(t, map[string]string{"stored": "png bytes", "empty": ""}, 0)

	for key, want := range map[string]bool{"stored": true, "empty": true, "missing": false} {
		got, err := r.Exists(t.Context(), key)
		if err != nil || got != want {
			t.Errorf("Exists(%q) = %v, %v; want %v", key, got, err, want)
		}
	}
}

func TestStorageErrors(t *testing.T) {
	t.Parallel()

	denied := newReader(t, nil, http.StatusForbidden)
	if _, err := denied.Exists(t.Context(), "key"); !errors.Is(err, objects.ErrUnexpectedStatus) {
		t.Fatalf("Exists on 403: got %v, want ErrUnexpectedStatus", err)
	}

	unsigned := objects.NewReader(failingLinks{}, http.DefaultClient)
	if _, err := unsigned.Exists(t.Context(), "key"); err == nil {
		t.Fatal("Exists without a link must fail")
	}

	if _, _, err := unsigned.Open(t.Context(), "key"); err == nil {
		t.Fatal("Open without a link must fail")
	}
}
