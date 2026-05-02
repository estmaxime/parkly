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
	"go.uber.org/mock/gomock"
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

func newPhotoSvcMock(t *testing.T) *mocks.MockParkingPhotoService {
	t.Helper()
	return mocks.NewMockParkingPhotoService(gomock.NewController(t))
}

func TestParkingPhotoHandler_AddParkingPhoto(t *testing.T) {
	t.Parallel()

	t.Run("invalid parking id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc := newPhotoSvcMock(t)
		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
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
		svc := newPhotoSvcMock(t)
		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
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

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			UploadPhotoWithFile(gomock.Any(), parkingID, "application/pdf", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ uuid.UUID, _ string, body io.Reader) (*aggregate.ParkingPhoto, error) {
				bytes, err := io.ReadAll(body)
				require.NoError(t, err)
				assert.Equal(t, "photo-bytes", string(bytes))
				return nil, apperrs.NewAppError("unsupported content type: application/pdf", apperrs.ErrorValidationFailed, nil)
			})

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

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			UploadPhotoWithFile(gomock.Any(), parkingID, "image/png", gomock.Any()).
			DoAndReturn(func(_ context.Context, _ uuid.UUID, _ string, body io.Reader) (*aggregate.ParkingPhoto, error) {
				bytes, err := io.ReadAll(body)
				require.NoError(t, err)
				assert.Equal(t, "photo-bytes", string(bytes))
				return photo, nil
			})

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

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			UploadPhotoWithFile(gomock.Any(), parkingID, "image/png", gomock.Any()).
			Return(photo, nil)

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
		svc := newPhotoSvcMock(t)
		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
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

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			UploadPhotoURL(gomock.Any(), parkingID, "image/jpeg").
			Return("https://upload.example.com", photoID, nil)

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
		svc := newPhotoSvcMock(t)
		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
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

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			ConfirmPhotoUpload(gomock.Any(), parkingID, photoID, "image/png").
			Return(photo, nil)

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

	svc := newPhotoSvcMock(t)
	svc.EXPECT().
		DownloadPhotoURL(gomock.Any(), photoID).
		Return("https://download.example.com", nil)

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
		svc := newPhotoSvcMock(t)
		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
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

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			UpdatePhoto(
				gomock.Any(),
				parkingID,
				photoID,
				gomock.Cond(func(b *bool) bool { return b != nil && *b }),
				gomock.Cond(func(o *int) bool { return o != nil && *o == 2 }),
			).
			Return(nil)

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
		svc := newPhotoSvcMock(t)
		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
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

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			DeletePhoto(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(apperrs.ErrParkingPhotoNotFound("not found"))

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

	svc := newPhotoSvcMock(t)
	svc.EXPECT().
		DownloadPhotoFile(gomock.Any(), photoID).
		Return(io.NopCloser(strings.NewReader("photo-stream")), "image/png", nil)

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
		svc := newPhotoSvcMock(t)
		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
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

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			ReorderPhotos(gomock.Any(), parkingID, []uuid.UUID{p1, p2}).
			Return(nil)

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPut, "/parkings/"+parkingID.String()+"/photos/order", `{"photo_ids":["`+p1.String()+`","`+p2.String()+`"]}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.ReorderParkingPhotos(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		p1 := uuid.New()

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			ReorderPhotos(gomock.Any(), parkingID, []uuid.UUID{p1}).
			Return(apperrs.ErrInternal("db", nil))

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPut, "/parkings/"+parkingID.String()+"/photos/order", `{"photo_ids":["`+p1.String()+`"]}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.ReorderParkingPhotos(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

// ---------------------------------------------------------------------------
// Additional error case coverage
// ---------------------------------------------------------------------------

func TestParkingPhotoHandler_AddParkingPhoto_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			UploadPhotoWithFile(gomock.Any(), parkingID, "image/png", gomock.Any()).
			Return(nil, apperrs.ErrInternal("db", nil))

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := multipartCtxWithContentType(t, e, http.MethodPost, "/parkings/owner/"+parkingID.String()+"/photos", "image", "photo.png", "image/png", []byte("data"))
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.AddParkingPhoto(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestParkingPhotoHandler_CreateParkingPhotoUploadURL_Extra(t *testing.T) {
	t.Parallel()

	t.Run("missing auth - service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			UploadPhotoURL(gomock.Any(), parkingID, "image/jpeg").
			Return("", uuid.Nil, apperrs.ErrInternal("db", nil))

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/parkings/"+parkingID.String()+"/photos/upload-url", `{"content_type":"image/jpeg"}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.CreateParkingPhotoUploadURL(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestParkingPhotoHandler_ConfirmParkingPhotoUpload_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		photoID := uuid.New()

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			ConfirmPhotoUpload(gomock.Any(), parkingID, photoID, "image/png").
			Return(nil, apperrs.ErrInternal("db", nil))

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/parkings/"+parkingID.String()+"/photos/confirm", `{"photo_id":"`+photoID.String()+`","content_type":"image/png"}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.ConfirmParkingPhotoUpload(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestParkingPhotoHandler_GetParkingPhotoDownloadURL_Extra(t *testing.T) {
	t.Parallel()

	t.Run("invalid photo_id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		svc := newPhotoSvcMock(t)
		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/photos/bad/url", "")
		c.SetParamNames("photo_id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.GetParkingPhotoDownloadURL(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		photoID := uuid.New()

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			DownloadPhotoURL(gomock.Any(), photoID).
			Return("", apperrs.ErrInternal("db", nil))

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/photos/"+photoID.String()+"/url", "")
		c.SetParamNames("photo_id")
		c.SetParamValues(photoID.String())

		require.NoError(t, h.GetParkingPhotoDownloadURL(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestParkingPhotoHandler_UpdateParkingPhoto_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		photoID := uuid.New()

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			UpdatePhoto(gomock.Any(), parkingID, photoID, gomock.Any(), gomock.Any()).
			Return(apperrs.ErrParkingPhotoNotFound("not found"))

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPatch, "/parkings/"+parkingID.String()+"/photos", `{"photo_id":"`+photoID.String()+`","is_cover":true,"sort_order":2}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.UpdateParkingPhoto(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestParkingPhotoHandler_DeleteParkingPhoto_Extra(t *testing.T) {
	t.Parallel()

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		photoID := uuid.New()

		svc := newPhotoSvcMock(t)
		svc.EXPECT().DeletePhoto(gomock.Any(), parkingID, photoID).Return(nil)

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/parkings/"+parkingID.String()+"/photos", `{"photo_id":"`+photoID.String()+`"}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.DeleteParkingPhoto(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		photoID := uuid.New()

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			DeletePhoto(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(apperrs.ErrInternal("db", nil))

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/parkings/"+parkingID.String()+"/photos", `{"photo_id":"`+photoID.String()+`"}`)
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.DeleteParkingPhoto(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestParkingPhotoHandler_GetParkingPhotoFile_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		photoID := uuid.New()

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			DownloadPhotoFile(gomock.Any(), photoID).
			Return(nil, "", apperrs.ErrInternal("db", nil))

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/parkings/photos/"+photoID.String()+"/file", "")
		c.SetParamNames("photo_id")
		c.SetParamValues(photoID.String())

		require.NoError(t, h.GetParkingPhotoFile(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestParkingPhotoHandler_BulkUploadParkingPhotos(t *testing.T) {
	t.Parallel()

	t.Run("invalid parking_id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		svc := newPhotoSvcMock(t)
		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := multipartCtxWithContentType(t, e, http.MethodPost, "/parkings/not-a-uuid/photos/bulk", "images", "photo.png", "image/png", []byte("data"))
		c.SetParamNames("parking_id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.BulkUploadParkingPhotos(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("no images provided returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		svc := newPhotoSvcMock(t)
		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		// Use a multipart form with a field named "other" (not "images") so the images field is empty
		c, rec := multipartCtxWithContentType(t, e, http.MethodPost, "/parkings/"+parkingID.String()+"/photos/bulk", "other", "photo.png", "image/png", []byte("data"))
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.BulkUploadParkingPhotos(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 201", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		parkingID := uuid.New()
		photo := validHandlerParkingPhoto(t, parkingID, false, 1)

		svc := newPhotoSvcMock(t)
		svc.EXPECT().
			BulkUploadPhotos(gomock.Any(), parkingID, gomock.Any()).
			Return([]*aggregate.ParkingPhoto{photo}, nil)

		h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
		c, rec := multipartCtxWithContentType(t, e, http.MethodPost, "/parkings/"+parkingID.String()+"/photos/bulk", "images", "photo.png", "image/png", []byte("data"))
		c.SetParamNames("parking_id")
		c.SetParamValues(parkingID.String())

		require.NoError(t, h.BulkUploadParkingPhotos(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
	})
}


// ---------------------------------------------------------------------------
// PARKING_PHOTO – bind error paths
// ---------------------------------------------------------------------------

func TestParkingPhotoHandler_GetParkingPhotoDownloadURL_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/parking-photos/"+uuid.New().String()+"/url", "")
	require.NoError(t, h.GetParkingPhotoDownloadURL(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingPhotoHandler_GetParkingPhotoFile_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/parking-photos/"+uuid.New().String()+"/file", "")
	require.NoError(t, h.GetParkingPhotoFile(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingPhotoHandler_BulkUploadParkingPhotos_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/parkings/"+uuid.New().String()+"/photos/bulk", "")
	require.NoError(t, h.BulkUploadParkingPhotos(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingPhotoHandler_CreateParkingPhotoUploadURL_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/parkings/"+uuid.New().String()+"/photos/upload-url", `{broken`)
	require.NoError(t, h.CreateParkingPhotoUploadURL(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingPhotoHandler_ConfirmParkingPhotoUpload_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/parkings/"+uuid.New().String()+"/photos/confirm", `{broken`)
	require.NoError(t, h.ConfirmParkingPhotoUpload(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingPhotoHandler_UpdateParkingPhoto_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPatch, "/parkings/"+uuid.New().String()+"/photos", `{broken`)
	require.NoError(t, h.UpdateParkingPhoto(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingPhotoHandler_DeleteParkingPhoto_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodDelete, "/parkings/"+uuid.New().String()+"/photos", `{broken`)
	require.NoError(t, h.DeleteParkingPhoto(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestParkingPhotoHandler_ReorderParkingPhotos_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPut, "/parkings/"+uuid.New().String()+"/photos/order", `{broken`)
	require.NoError(t, h.ReorderParkingPhotos(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// parking_photo.go ReorderParkingPhotos – invalid photo_id uuid.Parse error
func TestParkingPhotoHandler_ReorderParkingPhotos_InvalidPhotoID(t *testing.T) {
	t.Parallel()
	e := echoWithNoopValidator()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	parkingID := uuid.New()
	validID := uuid.New()
	// One valid UUID and one invalid – uuid.Parse("not-a-uuid") should fail
	c, rec := jsonCtxWithEcho(e, http.MethodPut, "/parkings/"+parkingID.String()+"/photos/order",
		`{"photo_ids":["`+validID.String()+`","not-a-uuid"]}`)
	c.SetParamNames("parking_id")
	c.SetParamValues(parkingID.String())
	require.NoError(t, h.ReorderParkingPhotos(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// BulkUploadParkingPhotos – service error
func TestParkingPhotoHandler_BulkUploadParkingPhotos_ServiceError(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t)
	parkingID := uuid.New()
	svc := newPhotoSvcMock(t)
	svc.EXPECT().
		BulkUploadPhotos(gomock.Any(), parkingID, gomock.Any()).
		Return(nil, apperrs.ErrInternal("db", nil))
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := multipartCtxWithContentType(t, e, http.MethodPost, "/parkings/"+parkingID.String()+"/photos/bulk", "images", "photo.png", "image/png", []byte("data"))
	c.SetParamNames("parking_id")
	c.SetParamValues(parkingID.String())
	require.NoError(t, h.BulkUploadParkingPhotos(c))
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

// BulkUploadParkingPhotos – missing content-type in multipart file header
func TestParkingPhotoHandler_BulkUploadParkingPhotos_MissingContentType(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t)
	parkingID := uuid.New()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	// Upload file without a Content-Type header in the part
	c, rec := multipartCtxWithContentType(t, e, http.MethodPost, "/parkings/"+parkingID.String()+"/photos/bulk", "images", "photo.png", "", []byte("data"))
	c.SetParamNames("parking_id")
	c.SetParamValues(parkingID.String())
	require.NoError(t, h.BulkUploadParkingPhotos(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// ---------------------------------------------------------------------------
// PARKING_PHOTO – AddParkingPhoto bind error (parking_photo.go:62)
// ---------------------------------------------------------------------------

func TestParkingPhotoHandler_AddParkingPhoto_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/parkings/"+uuid.New().String()+"/photos", "")
	require.NoError(t, h.AddParkingPhoto(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// PARKING_PHOTO – AddParkingPhoto FormFile error (parking_photo.go:71)
// Bind and Validate succeed (valid parking_id UUID), but the request is JSON
// not multipart so c.FormFile("image") returns an error.
func TestParkingPhotoHandler_AddParkingPhoto_MissingImageField(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t)
	parkingID := uuid.New()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodPost, "/parkings/"+parkingID.String()+"/photos", `{}`)
	c.SetParamNames("parking_id")
	c.SetParamValues(parkingID.String())
	require.NoError(t, h.AddParkingPhoto(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// PARKING_PHOTO – GetParkingPhotoFile validate error (parking_photo.go:289)
func TestParkingPhotoHandler_GetParkingPhotoFile_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	photoID := uuid.New()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodGet, "/parking-photos/"+photoID.String()+"/file", "")
	c.SetParamNames("photo_id")
	c.SetParamValues(photoID.String())
	require.NoError(t, h.GetParkingPhotoFile(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// PARKING_PHOTO – BulkUploadParkingPhotos ParseMultipartForm error (parking_photo.go:332)
// Bind and Validate succeed (valid parking_id path param), but the request body
// is JSON not multipart so ParseMultipartForm returns an error.
func TestParkingPhotoHandler_BulkUploadParkingPhotos_ParseMultipartError(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t)
	parkingID := uuid.New()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodPost, "/parkings/"+parkingID.String()+"/photos/bulk", `{}`)
	c.SetParamNames("parking_id")
	c.SetParamValues(parkingID.String())
	require.NoError(t, h.BulkUploadParkingPhotos(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// ---------------------------------------------------------------------------
// ParkingPhoto – AddParkingPhoto validate error (no validator)
// ---------------------------------------------------------------------------

func TestParkingPhotoHandler_AddParkingPhoto_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	parkingID := uuid.New()
	svc := newPhotoSvcMock(t)
	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	c, rec := multipartCtxWithContentType(t, e, http.MethodPost, "/parkings/"+parkingID.String()+"/photos", "image", "photo.png", "image/png", []byte("data"))
	c.SetParamNames("parking_id")
	c.SetParamValues(parkingID.String())
	require.NoError(t, h.AddParkingPhoto(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}


// ---------------------------------------------------------------------------
// normalizeUploadedImageContentType with semicolon via AddParkingPhoto
// ---------------------------------------------------------------------------

func TestParkingPhotoHandler_AddParkingPhoto_ContentTypeWithSemicolon(t *testing.T) {
	t.Parallel()
	e := newTestEcho(t)
	parkingID := uuid.New()
	photo := validHandlerParkingPhoto(t, parkingID, false, 1)

	svc := newPhotoSvcMock(t)
	svc.EXPECT().
		UploadPhotoWithFile(gomock.Any(), parkingID, "image/jpeg", gomock.Any()).
		Return(photo, nil)

	h := handler.NewParkingPhotoHandler(svc, zap.NewNop())
	// Pass content type with a semicolon – the handler should strip the parameter
	c, rec := multipartCtxWithContentType(t, e, http.MethodPost, "/parkings/"+parkingID.String()+"/photos", "image", "photo.jpg", "image/jpeg; charset=utf-8", []byte("photo-bytes"))
	c.SetParamNames("parking_id")
	c.SetParamValues(parkingID.String())

	require.NoError(t, h.AddParkingPhoto(c))
	assert.Equal(t, http.StatusCreated, rec.Code)
}
