package response

type Response struct {
	Message  string            `json:"message"`
	Attached interface{}       `json:"attached,omitempty"`
	Error    *string           `json:"error,omitempty"`
	Errors   map[string]string `json:"errors,omitempty"`
}
