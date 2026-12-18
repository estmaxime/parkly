package handler

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"testing"

	appdto "github.com/estmaxime/parkly/internal/application/dto"
	apperrs "github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	"github.com/estmaxime/parkly/mocks/handler"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func newParkingPhotoFixture(t *testing.T, parkingID uuid.UUID, isCover bool, sortOrder int) *aggregate.ParkingPhoto {
	t.Helper()
	photo, err := entity.NewPhoto("image/jpeg", "parkings/photo.jpg")
	if err != nil {
		t.Fatalf("create photo fixture: %v", err)
	}
	parkingPhoto, err := aggregate.NewParkingPhoto(entity.ParkingID(parkingID), photo, isCover, sortOrder)
	if err != nil {
		t.Fatalf("create parking photo fixture: %v", err)
	}
	return parkingPhoto
}

func newMultipartContext(t *testing.T, target, fieldName, fileName, contentType string, body []byte) (echo.Context, *httptest.ResponseRecorder) {
	t.Helper()
	e := newTestEcho(t)
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreatePart(textprotoMIMEHeader(map[string]string{
		"Content-Disposition": `form-data; name="` + fieldName + `"; filename="` + fileName + `"`,
		"Content-Type":        contentType,
	}))
	if err != nil {
		t.Fatalf("create multipart part: %v", err)
	}
	if _, err = part.Write(body); err != nil {
		t.Fatalf("write multipart body: %v", err)
	}
	if err = writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, target, &buf)
	req.Header.Set(echo.HeaderContentType, writer.FormDataContentType())
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec), rec
}

func textprotoMIMEHeader(values map[string]string) textproto.MIMEHeader {
	header := make(textproto.MIMEHeader, len(values))
	for key, value := range values {
		header.Set(key, value)
	}
	return header
}

func TestParkingPhotoHandlerJSONEndpoints(t *testing.T) {
	t.Parallel()

	callerID := uuid.New()
	callerRole := string(entity.OwnerRole)
	parkingID := uuid.New()
	photoID := uuid.New()
	otherPhotoID := uuid.New()
	parkingPhoto := newParkingPhotoFixture(t, parkingID, true, 1)
	parkingPhoto.ID = photoID
	isCover := true
	sortOrder := 2

	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		paramName  string
		paramValue string
		run        func(*ParkingPhotoHandler, echo.Context) error
		setup      func(*handlermocks.MockParkingPhotoService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "create upload url success",
			method:     http.MethodPost,
			target:     "/parkings/" + parkingID.String() + "/photos/upload-url",
			body:       `{"content_type":"image/jpeg"}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).CreateParkingPhotoUploadURL,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					UploadPhotoURL(gomock.Any(), callerID, parkingID, callerRole, "image/jpeg").
					Return("https://upload.test/photo", photoID, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "parking photo upload url created",
		},
		{
			name:       "create upload url service error",
			method:     http.MethodPost,
			target:     "/parkings/" + parkingID.String() + "/photos/upload-url",
			body:       `{"content_type":"image/jpeg"}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).CreateParkingPhotoUploadURL,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					UploadPhotoURL(gomock.Any(), callerID, parkingID, callerRole, "image/jpeg").
					Return("", uuid.Nil, apperrs.ErrParkingNotFound("parking missing"))
			},
			wantStatus: http.StatusNotFound,
			wantMsg:    "parking missing",
		},
		{
			name:       "confirm upload success",
			method:     http.MethodPost,
			target:     "/parkings/" + parkingID.String() + "/photos/confirm",
			body:       `{"photo_id":"` + photoID.String() + `","content_type":"image/jpeg"}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).ConfirmParkingPhotoUpload,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					ConfirmPhotoUpload(gomock.Any(), callerID, parkingID, photoID, callerRole, "image/jpeg").
					Return(parkingPhoto, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "parking photo upload confirmed",
		},
		{
			name:       "confirm upload service error",
			method:     http.MethodPost,
			target:     "/parkings/" + parkingID.String() + "/photos/confirm",
			body:       `{"photo_id":"` + photoID.String() + `","content_type":"image/jpeg"}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).ConfirmParkingPhotoUpload,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					ConfirmPhotoUpload(gomock.Any(), callerID, parkingID, photoID, callerRole, "image/jpeg").
					Return(nil, apperrs.ErrParkingPhotoNotFound("photo missing"))
			},
			wantStatus: http.StatusNotFound,
			wantMsg:    "photo missing",
		},
		{
			name:       "download url success",
			method:     http.MethodGet,
			target:     "/parking-photos/" + photoID.String() + "/url",
			paramName:  "photo_id",
			paramValue: photoID.String(),
			run:        (*ParkingPhotoHandler).GetParkingPhotoDownloadURL,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					DownloadPhotoURL(gomock.Any(), photoID).
					Return("https://download.test/photo", nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "parking photo download url created",
		},
		{
			name:       "download url service not found",
			method:     http.MethodGet,
			target:     "/parking-photos/" + photoID.String() + "/url",
			paramName:  "photo_id",
			paramValue: photoID.String(),
			run:        (*ParkingPhotoHandler).GetParkingPhotoDownloadURL,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					DownloadPhotoURL(gomock.Any(), photoID).
					Return("", apperrs.ErrParkingPhotoNotFound("photo missing"))
			},
			wantStatus: http.StatusNotFound,
			wantMsg:    "photo missing",
		},
		{
			name:       "update photo success",
			method:     http.MethodPatch,
			target:     "/parkings/" + parkingID.String() + "/photos",
			body:       `{"photo_id":"` + photoID.String() + `","is_cover":true,"sort_order":2}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).UpdateParkingPhoto,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					UpdatePhoto(gomock.Any(), callerID, parkingID, photoID, callerRole, &isCover, &sortOrder).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "parking photo updated",
		},
		{
			name:       "update photo service error",
			method:     http.MethodPatch,
			target:     "/parkings/" + parkingID.String() + "/photos",
			body:       `{"photo_id":"` + photoID.String() + `","is_cover":true,"sort_order":2}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).UpdateParkingPhoto,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					UpdatePhoto(gomock.Any(), callerID, parkingID, photoID, callerRole, &isCover, &sortOrder).
					Return(apperrs.ErrParkingPhotoNotFound("photo missing"))
			},
			wantStatus: http.StatusNotFound,
			wantMsg:    "photo missing",
		},
		{
			name:       "delete photo success",
			method:     http.MethodDelete,
			target:     "/parkings/" + parkingID.String() + "/photos",
			body:       `{"photo_id":"` + photoID.String() + `"}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).DeleteParkingPhoto,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					DeletePhoto(gomock.Any(), callerID, parkingID, photoID, callerRole).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "parking photo deleted",
		},
		{
			name:       "delete photo service error",
			method:     http.MethodDelete,
			target:     "/parkings/" + parkingID.String() + "/photos",
			body:       `{"photo_id":"` + photoID.String() + `"}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).DeleteParkingPhoto,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					DeletePhoto(gomock.Any(), callerID, parkingID, photoID, callerRole).
					Return(apperrs.ErrParkingPhotoNotFound("photo missing"))
			},
			wantStatus: http.StatusNotFound,
			wantMsg:    "photo missing",
		},
		{
			name:       "stream file success",
			method:     http.MethodGet,
			target:     "/parking-photos/" + photoID.String() + "/file",
			paramName:  "photo_id",
			paramValue: photoID.String(),
			run:        (*ParkingPhotoHandler).GetParkingPhotoFile,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					DownloadPhotoFile(gomock.Any(), photoID).
					Return(io.NopCloser(bytes.NewReader([]byte("image-bytes"))), "image/jpeg", nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "stream file service error",
			method:     http.MethodGet,
			target:     "/parking-photos/" + photoID.String() + "/file",
			paramName:  "photo_id",
			paramValue: photoID.String(),
			run:        (*ParkingPhotoHandler).GetParkingPhotoFile,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					DownloadPhotoFile(gomock.Any(), photoID).
					Return(nil, "", apperrs.ErrParkingPhotoNotFound("photo missing"))
			},
			wantStatus: http.StatusNotFound,
			wantMsg:    "photo missing",
		},
		{
			name:       "reorder success",
			method:     http.MethodPatch,
			target:     "/parkings/" + parkingID.String() + "/photos/reorder",
			body:       `{"photo_ids":["` + photoID.String() + `","` + otherPhotoID.String() + `"]}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).ReorderParkingPhotos,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					ReorderPhotos(gomock.Any(), callerID, parkingID, callerRole, []uuid.UUID{photoID, otherPhotoID}).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "parking photos reordered",
		},
		{
			name:       "reorder service error",
			method:     http.MethodPatch,
			target:     "/parkings/" + parkingID.String() + "/photos/reorder",
			body:       `{"photo_ids":["` + photoID.String() + `","` + otherPhotoID.String() + `"]}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).ReorderParkingPhotos,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					ReorderPhotos(gomock.Any(), callerID, parkingID, callerRole, []uuid.UUID{photoID, otherPhotoID}).
					Return(apperrs.ErrParkingPhotoNotFound("photo missing"))
			},
			wantStatus: http.StatusNotFound,
			wantMsg:    "photo missing",
		},
		{
			name:       "create upload url not owner",
			method:     http.MethodPost,
			target:     "/parkings/" + parkingID.String() + "/photos/upload-url",
			body:       `{"content_type":"image/jpeg"}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).CreateParkingPhotoUploadURL,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					UploadPhotoURL(gomock.Any(), callerID, parkingID, callerRole, "image/jpeg").
					Return("", uuid.Nil, apperrs.ErrNotOwner("user does not own this parking spot"))
			},
			wantStatus: http.StatusForbidden,
			wantMsg:    "user does not own this parking spot",
		},
		{
			name:       "confirm upload not owner",
			method:     http.MethodPost,
			target:     "/parkings/" + parkingID.String() + "/photos/confirm",
			body:       `{"photo_id":"` + photoID.String() + `","content_type":"image/jpeg"}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).ConfirmParkingPhotoUpload,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					ConfirmPhotoUpload(gomock.Any(), callerID, parkingID, photoID, callerRole, "image/jpeg").
					Return(nil, apperrs.ErrNotOwner("user does not own this parking spot"))
			},
			wantStatus: http.StatusForbidden,
			wantMsg:    "user does not own this parking spot",
		},
		{
			name:       "update photo not owner",
			method:     http.MethodPatch,
			target:     "/parkings/" + parkingID.String() + "/photos",
			body:       `{"photo_id":"` + photoID.String() + `","is_cover":true,"sort_order":2}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).UpdateParkingPhoto,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					UpdatePhoto(gomock.Any(), callerID, parkingID, photoID, callerRole, &isCover, &sortOrder).
					Return(apperrs.ErrNotOwner("user does not own this parking spot"))
			},
			wantStatus: http.StatusForbidden,
			wantMsg:    "user does not own this parking spot",
		},
		{
			name:       "delete photo not owner",
			method:     http.MethodDelete,
			target:     "/parkings/" + parkingID.String() + "/photos",
			body:       `{"photo_id":"` + photoID.String() + `"}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).DeleteParkingPhoto,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					DeletePhoto(gomock.Any(), callerID, parkingID, photoID, callerRole).
					Return(apperrs.ErrNotOwner("user does not own this parking spot"))
			},
			wantStatus: http.StatusForbidden,
			wantMsg:    "user does not own this parking spot",
		},
		{
			name:       "reorder not owner",
			method:     http.MethodPatch,
			target:     "/parkings/" + parkingID.String() + "/photos/reorder",
			body:       `{"photo_ids":["` + photoID.String() + `","` + otherPhotoID.String() + `"]}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).ReorderParkingPhotos,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					ReorderPhotos(gomock.Any(), callerID, parkingID, callerRole, []uuid.UUID{photoID, otherPhotoID}).
					Return(apperrs.ErrNotOwner("user does not own this parking spot"))
			},
			wantStatus: http.StatusForbidden,
			wantMsg:    "user does not own this parking spot",
		},
		{
			name:       "reorder validation error",
			method:     http.MethodPatch,
			target:     "/parkings/" + parkingID.String() + "/photos/reorder",
			body:       `{"photo_ids":[]}`,
			paramName:  "parking_id",
			paramValue: parkingID.String(),
			run:        (*ParkingPhotoHandler).ReorderParkingPhotos,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "validation failed",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockParkingPhotoService(ctrl)
			if testCase.setup != nil {
				testCase.setup(svc)
			}
			_, c, rec := newJSONContext(t, testCase.method, testCase.target, testCase.body)
			setPathParam(c, testCase.paramName, testCase.paramValue)
			withUser(c, callerID, callerRole)
			h := NewParkingPhotoHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			if testCase.wantMsg != "" {
				got := decodeResponse(t, rec)
				if got.Message != testCase.wantMsg {
					t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
				}
			}
		})
	}
}

func TestParkingPhotoHandlerMultipartEndpoints(t *testing.T) {
	t.Parallel()

	callerID := uuid.New()
	callerRole := string(entity.OwnerRole)
	parkingID := uuid.New()
	photo := newParkingPhotoFixture(t, parkingID, false, 1)
	testCases := []struct {
		name       string
		bulk       bool
		run        func(*ParkingPhotoHandler, echo.Context) error
		setup      func(*handlermocks.MockParkingPhotoService)
		wantStatus int
		wantMsg    string
	}{
		{
			name: "add photo success",
			run:  (*ParkingPhotoHandler).AddParkingPhoto,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					UploadPhotoWithFile(gomock.Any(), callerID, parkingID, callerRole, "image/jpeg", gomock.Any()).
					Return(photo, nil)
			},
			wantStatus: http.StatusCreated,
			wantMsg:    "parking photo added",
		},
		{
			name: "bulk upload success",
			bulk: true,
			run:  (*ParkingPhotoHandler).BulkUploadParkingPhotos,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					BulkUploadPhotos(gomock.Any(), callerID, parkingID, callerRole, gomock.Any()).
					DoAndReturn(func(
						_ context.Context, _, _ uuid.UUID, _ string, inputs []appdto.PhotoUploadInput,
					) ([]*aggregate.ParkingPhoto, error) {
						if len(inputs) != 1 || inputs[0].ContentType != "image/jpeg" || inputs[0].Body == nil {
							t.Fatalf("unexpected bulk inputs: %#v", inputs)
						}
						return []*aggregate.ParkingPhoto{photo}, nil
					})
			},
			wantStatus: http.StatusCreated,
			wantMsg:    "parking photos uploaded",
		},
		{
			name: "add photo service error",
			run:  (*ParkingPhotoHandler).AddParkingPhoto,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					UploadPhotoWithFile(gomock.Any(), callerID, parkingID, callerRole, "image/jpeg", gomock.Any()).
					Return(nil, apperrs.ErrParkingNotFound("parking missing"))
			},
			wantStatus: http.StatusNotFound,
			wantMsg:    "parking missing",
		},
		{
			name: "bulk upload service error",
			bulk: true,
			run:  (*ParkingPhotoHandler).BulkUploadParkingPhotos,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					BulkUploadPhotos(gomock.Any(), callerID, parkingID, callerRole, gomock.Any()).
					Return(nil, apperrs.ErrParkingNotFound("parking missing"))
			},
			wantStatus: http.StatusNotFound,
			wantMsg:    "parking missing",
		},
		{
			name: "add photo not owner",
			run:  (*ParkingPhotoHandler).AddParkingPhoto,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					UploadPhotoWithFile(gomock.Any(), callerID, parkingID, callerRole, "image/jpeg", gomock.Any()).
					Return(nil, apperrs.ErrNotOwner("user does not own this parking spot"))
			},
			wantStatus: http.StatusForbidden,
			wantMsg:    "user does not own this parking spot",
		},
		{
			name: "bulk upload not owner",
			bulk: true,
			run:  (*ParkingPhotoHandler).BulkUploadParkingPhotos,
			setup: func(svc *handlermocks.MockParkingPhotoService) {
				svc.EXPECT().
					BulkUploadPhotos(gomock.Any(), callerID, parkingID, callerRole, gomock.Any()).
					Return(nil, apperrs.ErrNotOwner("user does not own this parking spot"))
			},
			wantStatus: http.StatusForbidden,
			wantMsg:    "user does not own this parking spot",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockParkingPhotoService(ctrl)
			testCase.setup(svc)
			c, rec := newMultipartContext(t, "/parkings/"+parkingID.String()+"/photos", "image", "photo.jpg", "image/jpeg", []byte("image-bytes"))
			if testCase.bulk {
				c, rec = newMultipartContext(t, "/parkings/"+parkingID.String()+"/photos/bulk", "images", "photo.jpg", "image/jpeg", []byte("image-bytes"))
			}
			setPathParam(c, "parking_id", parkingID.String())
			withUser(c, callerID, callerRole)
			h := NewParkingPhotoHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestParkingPhotoHandlerMultipartValidationErrors(t *testing.T) {
	t.Parallel()
	parkingID := uuid.New()
	testCases := []struct {
		name       string
		target     string
		fieldName  string
		run        func(*ParkingPhotoHandler, echo.Context) error
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "add missing image field",
			target:     "/parkings/" + parkingID.String() + "/photos",
			fieldName:  "wrong",
			run:        (*ParkingPhotoHandler).AddParkingPhoto,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "image file is required",
		},
		{
			name:       "bulk missing images field",
			target:     "/parkings/" + parkingID.String() + "/photos/bulk",
			fieldName:  "wrong",
			run:        (*ParkingPhotoHandler).BulkUploadParkingPhotos,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "at least one image is required",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockParkingPhotoService(ctrl)
			c, rec := newMultipartContext(t, testCase.target, testCase.fieldName, "photo.jpg", "image/jpeg", []byte("image-bytes"))
			setPathParam(c, "parking_id", parkingID.String())
			withUser(c, uuid.New(), string(entity.OwnerRole))
			h := NewParkingPhotoHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestParkingPhotoHandlerValidationErrors(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		paramName  string
		paramValue string
		run        func(*ParkingPhotoHandler, echo.Context) error
	}{
		{name: "add invalid parking id", method: http.MethodPost, target: "/parkings/bad/photos", paramName: "parking_id", paramValue: "bad", run: (*ParkingPhotoHandler).AddParkingPhoto},
		{name: "create upload invalid body", method: http.MethodPost, target: "/parkings/bad/photos/upload-url", body: `{}`, paramName: "parking_id", paramValue: "bad", run: (*ParkingPhotoHandler).CreateParkingPhotoUploadURL},
		{name: "confirm invalid body", method: http.MethodPost, target: "/parkings/bad/photos/confirm", body: `{}`, paramName: "parking_id", paramValue: "bad", run: (*ParkingPhotoHandler).ConfirmParkingPhotoUpload},
		{name: "download invalid photo id", method: http.MethodGet, target: "/parking-photos/bad/url", paramName: "photo_id", paramValue: "bad", run: (*ParkingPhotoHandler).GetParkingPhotoDownloadURL},
		{name: "update invalid body", method: http.MethodPatch, target: "/parkings/bad/photos", body: `{}`, paramName: "parking_id", paramValue: "bad", run: (*ParkingPhotoHandler).UpdateParkingPhoto},
		{name: "delete invalid body", method: http.MethodDelete, target: "/parkings/bad/photos", body: `{}`, paramName: "parking_id", paramValue: "bad", run: (*ParkingPhotoHandler).DeleteParkingPhoto},
		{name: "file invalid photo id", method: http.MethodGet, target: "/parking-photos/bad/file", paramName: "photo_id", paramValue: "bad", run: (*ParkingPhotoHandler).GetParkingPhotoFile},
		{name: "bulk invalid parking id", method: http.MethodPost, target: "/parkings/bad/photos/bulk", paramName: "parking_id", paramValue: "bad", run: (*ParkingPhotoHandler).BulkUploadParkingPhotos},
		{name: "reorder invalid body", method: http.MethodPatch, target: "/parkings/bad/photos/reorder", body: `{}`, paramName: "parking_id", paramValue: "bad", run: (*ParkingPhotoHandler).ReorderParkingPhotos},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockParkingPhotoService(ctrl)
			_, c, rec := newJSONContext(t, testCase.method, testCase.target, testCase.body)
			setPathParam(c, testCase.paramName, testCase.paramValue)
			withUser(c, uuid.New(), string(entity.OwnerRole))
			h := NewParkingPhotoHandler(svc, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestParkingPhotoHandlerUnauthorized(t *testing.T) {
	t.Parallel()

	parkingID := uuid.New()
	testCases := []struct {
		name string
		run  func(*ParkingPhotoHandler, echo.Context) error
	}{
		{name: "add", run: (*ParkingPhotoHandler).AddParkingPhoto},
		{name: "bulk", run: (*ParkingPhotoHandler).BulkUploadParkingPhotos},
		{name: "upload url", run: (*ParkingPhotoHandler).CreateParkingPhotoUploadURL},
		{name: "confirm", run: (*ParkingPhotoHandler).ConfirmParkingPhotoUpload},
		{name: "update", run: (*ParkingPhotoHandler).UpdateParkingPhoto},
		{name: "delete", run: (*ParkingPhotoHandler).DeleteParkingPhoto},
		{name: "reorder", run: (*ParkingPhotoHandler).ReorderParkingPhotos},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			svc := handlermocks.NewMockParkingPhotoService(ctrl)
			_, c, rec := newJSONContext(t, http.MethodPost, "/parkings/"+parkingID.String()+"/photos", `{}`)
			setPathParam(c, "parking_id", parkingID.String())

			h := NewParkingPhotoHandler(svc, zap.NewNop())

			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d body=%s", http.StatusUnauthorized, rec.Code, rec.Body.String())
			}

			got := decodeResponse(t, rec)
			if got.Message != "missing authentication" {
				t.Fatalf("expected missing authentication, got %q", got.Message)
			}
		})
	}
}
