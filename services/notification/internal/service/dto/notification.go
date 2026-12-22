// Package dto holds the push types the service and the push providers share.
package dto

// PushMessage is one push to one device, in Expo's request format.
type PushMessage struct {
	To       string            `json:"to"`
	Sound    string            `json:"sound,omitempty"`
	Title    string            `json:"title,omitempty"`
	Body     string            `json:"body,omitempty"`
	Data     map[string]string `json:"data,omitempty"`
	Priority string            `json:"priority,omitempty"`
}

// PushTicket is the provider's answer to one PushMessage.
type PushTicket struct {
	Status  string
	ID      string
	Message string
	Error   string
}
