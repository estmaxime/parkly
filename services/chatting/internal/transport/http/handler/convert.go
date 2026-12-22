package handler

import (
	"strings"

	"github.com/estmaxime/parkly/services/chatting/internal/service/dto"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/apiconv"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/oapi"
)

const (
	// defaultLimit is the spec's default for the shared Limit parameter. The
	// request validator fills it in; this only covers a request that skipped it.
	defaultLimit = 20
	// defaultSTUNURL is the public STUN server every client gets.
	defaultSTUNURL = "stun:stun.l.google.com:19302"
)

// TURNConfig is the TURN relay handed to clients for calls (the turn config block).
type TURNConfig struct {
	Enabled    bool   `yaml:"enabled"    env:"TURN_ENABLED"                  env-default:"false"`
	URL        string `yaml:"url"        validate:"required_if=Enabled true" env:"TURN_URL"`
	Username   string `yaml:"username"   env:"TURN_USERNAME"`
	Credential string `yaml:"credential" env:"TURN_CREDENTIAL"`
}

// iceServers returns the STUN server, and the TURN server when it is enabled.
func iceServers(turn TURNConfig) oapi.IceServers {
	servers := []oapi.IceServer{{Urls: []string{defaultSTUNURL}, Username: nil, Credential: nil}}

	if url := strings.TrimSpace(turn.URL); turn.Enabled && url != "" {
		username := strings.TrimSpace(turn.Username)
		credential := strings.TrimSpace(turn.Credential)

		servers = append(servers, oapi.IceServer{Urls: []string{url}, Username: &username, Credential: &credential})
	}

	return oapi.IceServers{IceServers: servers}
}

// inbox returns the service's inbox page as the API's Inbox.
func inbox(items []dto.InboxItem) oapi.Inbox {
	out := make([]oapi.InboxItem, 0, len(items))

	for _, item := range items {
		var last *oapi.Message

		if item.LastMessage != nil {
			msg := apiconv.Message(item.LastMessage)
			last = &msg
		}

		out = append(out, oapi.InboxItem{
			Conversation: apiconv.Conversation(item.Conversation),
			LastMessage:  last,
			UnreadCount:  item.UnreadCount,
		})
	}

	return oapi.Inbox{Items: out}
}

// intOr returns *v, or fallback when v is nil.
func intOr(v *int, fallback int) int {
	if v == nil {
		return fallback
	}

	return *v
}
