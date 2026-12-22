package expo_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/estmaxime/parkly/services/notification/internal/push/expo"
	"github.com/estmaxime/parkly/services/notification/internal/service/dto"
	"github.com/estmaxime/parkly/services/notification/internal/service/errs"
)

// A push Expo refuses for good must not be tried again: it would hold up everybody's pushes.
func TestClient_SendPush_Rejected(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		status   int
		body     string
		rejected bool
	}{
		"devices of two apps": {http.StatusBadRequest, `{"errors":[{"code":"PUSH_TOO_MANY_EXPERIENCE_IDS"}]}`, true},
		"errors with a 200":   {http.StatusOK, `{"errors":[{"code":"VALIDATION_ERROR","message":"no"}]}`, true},
		"wrong access token":  {http.StatusUnauthorized, `{}`, false},
		"too many requests":   {http.StatusTooManyRequests, `{}`, false},
		"Expo is broken":      {http.StatusBadGateway, `oops`, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)

				if _, err := w.Write([]byte(tc.body)); err != nil {
					t.Error(err)
				}
			}))
			defer srv.Close()

			client := expo.NewClient(&expo.Config{Endpoint: srv.URL, AccessToken: "", Timeout: time.Second, MaxRetries: 1}, nil)

			tickets, err := client.SendPush(t.Context(), []dto.PushMessage{{To: "ExpoPushToken[x]"}})
			if err == nil || len(tickets) != 0 || errors.Is(err, errs.ErrorPushRejected) != tc.rejected {
				t.Errorf("SendPush() = %v, %v, want an error, ErrorPushRejected: %t", tickets, err, tc.rejected)
			}
		})
	}
}
