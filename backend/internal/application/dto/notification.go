package dto

type PushMessage struct {
	To       string            `json:"to"`
	Sound    string            `json:"sound,omitempty"`
	Title    string            `json:"title,omitempty"`
	Body     string            `json:"body,omitempty"`
	Data     map[string]string `json:"data,omitempty"`
	Priority string            `json:"priority,omitempty"`
}

type PushTicket struct {
	Status  string
	ID      string
	Message string
	Error   string
}
