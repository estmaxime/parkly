package handler

import (
	"net/http"

	"github.com/PureTeamLead/parkly/internal/config"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type CallHandler struct {
	turnCfg config.TURNConfig
	l       *zap.Logger
}

func NewCallHandler(turnCfg config.TURNConfig, l *zap.Logger) *CallHandler {
	return &CallHandler{turnCfg: turnCfg, l: l}
}

type iceServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

// GetICEServers returns the STUN/TURN server list for RTCPeerConnection.
func (h *CallHandler) GetICEServers(c echo.Context) error {
	servers := []iceServer{
		{URLs: []string{"stun:stun.l.google.com:19302"}},
	}

	if h.turnCfg.Enabled && h.turnCfg.URL != "" {
		servers = append(servers, iceServer{
			URLs:       []string{h.turnCfg.URL},
			Username:   h.turnCfg.Username,
			Credential: h.turnCfg.Credential,
		})
	}

	return c.JSON(http.StatusOK, map[string]any{"attached": servers})
}
