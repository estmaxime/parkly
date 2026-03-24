package response

type Response struct {
	Message  string      `json:"message"`
	Attached interface{} `json:"attached,omitempty"`
	Error    error       `json:"error,omitempty"`
}
