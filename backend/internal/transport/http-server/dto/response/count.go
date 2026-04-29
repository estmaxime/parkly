package response

type CountResponse struct {
	Count int64 `json:"count"`
}

type CountWrappedResponse struct {
	Message  string        `json:"message"`
	Attached CountResponse `json:"attached"`
}
