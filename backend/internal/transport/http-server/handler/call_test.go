package handler

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/PureTeamLead/parkly/internal/config"
	"go.uber.org/zap"
)

func TestCallHandlerGetICEServers(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		turnCfg    config.TURNConfig
		wantStatus int
		wantCount  int
	}{
		{
			name:       "stun only",
			wantStatus: http.StatusOK,
			wantCount:  1,
		},
		{
			name: "stun and turn",
			turnCfg: config.TURNConfig{
				Enabled:    true,
				URL:        "turn:turn.parkly.test:3478",
				Username:   "user",
				Credential: "pass",
			},
			wantStatus: http.StatusOK,
			wantCount:  2,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, c, rec := newJSONContext(t, http.MethodGet, "/calls/ice-servers", "")
			h := NewCallHandler(testCase.turnCfg, zap.NewNop())
			if err := h.GetICEServers(c); err != nil {
				t.Fatalf("GetICEServers: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			var got struct {
				Attached []iceServer `json:"attached"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if len(got.Attached) != testCase.wantCount {
				t.Fatalf("expected %d ice servers, got %d", testCase.wantCount, len(got.Attached))
			}
		})
	}
}
