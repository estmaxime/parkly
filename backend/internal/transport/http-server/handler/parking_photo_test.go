package handler_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func validHandlerParkingPhoto(t *testing.T, parkingID uuid.UUID, isCover bool, sortOrder int) *aggregate.ParkingPhoto {
	t.Helper()
	photo, err := entity.NewPhoto("image/png", "parkings/"+parkingID.String()+"/photo.png")
	require.NoError(t, err)
	photo.ID = uuid.New()
	pp, err := aggregate.NewParkingPhoto(entity.ParkingID(parkingID), photo, isCover, sortOrder)
	require.NoError(t, err)
	return pp
}

func TestParkingPhotoHandler_AddParkingPhoto(t *testing.T) {
	t.Parallel()

	t.Run("invalid parking id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		h := handler.NewParkingPhotoHandler(&mocks.FakeParkingPhotoService{}, zap.NewNop())
		c, rec := multipartCtxWithContentType(t, e, http.MethodPost, "/parkings/owner/bad/photos", "image", "photo.png", "image/png", []byte("data"))
		c.SetParamNames("parking_id")
		c.SetParamValues("bad-id")

		require.NoError(t, h.AddParkingPhoto(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("missing content type without recognizable extension returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		h := handler.NewParkingPhotoHandler(&mocks.FakeParkingPhotoService{}, zap.NewNop())
		c, rec := multipartCtxWithContentType(t, e, http.MethodPost, "/parkings/owner/"+parkingID.String()+"/photos", "image", "photo", "", []byte("data"))
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.AddParkingPhoto(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("explicit unsupported MIME returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		svc := &mocks.FakeParkingPhotoService{
			UploadPhotoWithFileFn: func(_ context.Context, id uuid.UUID, contentType string, body io.Reader) (*aggregate.ParkingPhoto, error) {
				assert.Equal(t, parkingID, id)
				assert.Equal(t, "application/pdf", contentType)
				bytes, err := io.ReadAll(body)
				require.NoError(t, err)
				assert.Equal(t, "photo-bytes", string(bytes))
				return nil, apperrs.NewAppError("unsupported content type: application/pdf", apperrs.ErrorValidationFailed, nil)
			},
		}

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := multipartCtxWithContentType(t, e, http.MethodPost, "/parkings/owner/"+parkingID.String()+"/photos", "image", "photo.png", "application/pdf", []byte("photo-bytes"))
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.AddParkingPhoto(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 201", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		photo := validHandlerParkingPhoto(t, parkingID, true, 1)

		svc := &mocks.FakeParkingPhotoService{
			UploadPhotoWithFileFn: func(_ context.Context, id uuid.UUID, contentType string, body io.Reader) (*aggregate.ParkingPhoto, error) {
				assert.Equal(t, parkingID, id)
				assert.Equal(t, "image/png", contentType)
				bytes, err := io.ReadAll(body)
				require.NoError(t, err)
				assert.Equal(t, "photo-bytes", string(bytes))
				return photo, nil
			},
		}

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := multipartCtxWithContentType(t, e, http.MethodPost, "/parkings/owner/"+parkingID.String()+"/photos", "image", "photo.png", "image/png", []byte("photo-bytes"))
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.AddParkingPhoto(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("normalizes octet-stream uploads by extension", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		photo := validHandlerParkingPhoto(t, parkingID, true, 1)

		svc := &mocks.FakeParkingPhotoService{
			UploadPhotoWithFileFn: func(_ context.Context, id uuid.UUID, contentType string, body io.Reader) (*aggregate.ParkingPhoto, error) {
				assert.Equal(t, parkingID, id)
				assert.Equal(t, "image/png", contentType)
				bytes, err := io.ReadAll(body)
				require.NoError(t, err)
				assert.Equal(t, "photo-bytes", string(bytes))
				return photo, nil
			},
		}

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := multipartCtxWithContentType(t, e, http.MethodPost, "/parkings/owner/"+parkingID.String()+"/photos", "image", "photo.png", "application/octet-stream", []byte("photo-bytes"))
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.AddParkingPhoto(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
	})
}

func TestParkingPhotoHandler_CreateParkingPhotoUploadURL(t *testing.T) {
	t.Parallel()

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		parkingID := uuid.New()
		h := handler.NewParkingPhotoHandler(&mocks.FakeParkingPhotoService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/parkings/"+parkingID.String()+"/photos/upload-url", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.CreateParkingPhotoUploadURL(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		photoID := uuid.New()
		svc := &mocks.FakeParkingPhotoService{
			UploadPhotoURLFn: func(_ context.Context, id uuid.UUID, contentType string) (string, uuid.UUID, error) {
				assert.Equal(t, parkingID, id)
				assert.Equal(t, "image/jpeg", contentType)
				return "https://upload.example.com", photoID, nil
			},
		}

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/parkings/"+parkingID.String()+"/photos/upload-url", `{"content_type":"image/jpeg"}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.CreateParkingPhotoUploadURL(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), photoID.String())
	})
}

func TestParkingPhotoHandler_ConfirmParkingPhotoUpload(t *testing.T) {
	t.Parallel()

	t.Run("invalid photo id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		h := handler.NewParkingPhotoHandler(&mocks.FakeParkingPhotoService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/parkings/"+parkingID.String()+"/photos/confirm", `{"photo_id":"bad","content_type":"image/png"}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.ConfirmParkingPhotoUpload(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		photoID := uuid.New()
		photo := validHandlerParkingPhoto(t, parkingID, false, 2)

		svc := &mocks.FakeParkingPhotoService{
			ConfirmPhotoUploadFn: func(_ context.Context, gotParkingID, gotPhotoID uuid.UUID, contentType string) (*aggregate.ParkingPhoto, error) {
				assert.Equal(t, parkingID, gotParkingID)
				assert.Equal(t, photoID, gotPhotoID)
				assert.Equal(t, "image/png", contentType)
				return photo, nil
			},
		}

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/parkings/"+parkingID.String()+"/photos/confirm", `{"photo_id":"`+photoID.String()+`","content_type":"image/png"}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.ConfirmParkingPhotoUpload(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestParkingPhotoHandler_GetParkingPhotoDownloadURL(t *testing.T) {
	t.Parallel()

	e := newTestEcho(t)
	photoID := uuid.New()
	svc := &mocks.FakeParkingPhotoService{
		DownloadPhotoURLFn: func(_ context.Context, id uuid.UUID) (string, error) {
			assert.Equal(t, photoID, id)
			return "https://download.example.com", nil
		},
	}

	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodGet, "/parkings/photos/"+photoID.String()+"/url", "")
	c.SetParamNames("photo_id")
	c.SetParamValues(photoID.String())

	require.NoError(t, h.GetParkingPhotoDownloadURL(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestParkingPhotoHandler_UpdateParkingPhoto(t *testing.T) {
	t.Parallel()

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		parkingID := uuid.New()
		h := handler.NewParkingPhotoHandler(&mocks.FakeParkingPhotoService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/"+parkingID.String()+"/photos", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.UpdateParkingPhoto(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		photoID := uuid.New()
		isCover := true
		sortOrder := 2

		svc := &mocks.FakeParkingPhotoService{
			UpdatePhotoFn: func(_ context.Context, gotParkingID, gotPhotoID uuid.UUID, gotIsCover *bool, gotSortOrder *int) error {
				assert.Equal(t, parkingID, gotParkingID)
				assert.Equal(t, photoID, gotPhotoID)
				require.NotNil(t, gotIsCover)
				require.NotNil(t, gotSortOrder)
				assert.Equal(t, isCover, *gotIsCover)
				assert.Equal(t, sortOrder, *gotSortOrder)
				return nil
			},
		}

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/"+parkingID.String()+"/photos", `{"photo_id":"`+photoID.String()+`","is_cover":true,"sort_order":2}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.UpdateParkingPhoto(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestParkingPhotoHandler_DeleteParkingPhoto(t *testing.T) {
	t.Parallel()

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		parkingID := uuid.New()
		h := handler.NewParkingPhotoHandler(&mocks.FakeParkingPhotoService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/parkings/"+parkingID.String()+"/photos", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.DeleteParkingPhoto(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("not found returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		photoID := uuid.New()
		svc := &mocks.FakeParkingPhotoService{
			DeletePhotoFn: func(_ context.Context, _, _ uuid.UUID) error {
				return apperrs.ErrParkingPhotoNotFound("not found")
			},
		}

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/parkings/"+parkingID.String()+"/photos", `{"photo_id":"`+photoID.String()+`"}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.DeleteParkingPhoto(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestParkingPhotoHandler_GetParkingPhotoFile(t *testing.T) {
	t.Parallel()

	e := newTestEcho(t)
	photoID := uuid.New()
	svc := &mocks.FakeParkingPhotoService{
		DownloadPhotoFileFn: func(_ context.Context, id uuid.UUID) (io.ReadCloser, string, error) {
			assert.Equal(t, photoID, id)
			return io.NopCloser(strings.NewReader("photo-stream")), "image/png", nil
		},
	}

	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodGet, "/parkings/photos/"+photoID.String()+"/file", "")
	c.SetParamNames("photo_id")
	c.SetParamValues(photoID.String())

	require.NoError(t, h.GetParkingPhotoFile(c))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "photo-stream", rec.Body.String())
}

func TestParkingPhotoHandler_ReorderParkingPhotos(t *testing.T) {
	t.Parallel()

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		parkingID := uuid.New()
		h := handler.NewParkingPhotoHandler(&mocks.FakeParkingPhotoService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPut, "/parkings/"+parkingID.String()+"/photos/order", `{}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.ReorderParkingPhotos(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		p1 := uuid.New()
		p2 := uuid.New()

		svc := &mocks.FakeParkingPhotoService{
			ReorderPhotosFn: func(_ context.Context, id uuid.UUID, photoIDs []uuid.UUID) error {
				assert.Equal(t, parkingID, id)
				assert.Equal(t, []uuid.UUID{p1, p2}, photoIDs)
				return nil
			},
		}

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPut, "/parkings/"+parkingID.String()+"/photos/order", `{"photo_ids":["`+p1.String()+`","`+p2.String()+`"]}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.ReorderParkingPhotos(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}
