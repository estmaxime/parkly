package response

func NewOkResponse(msg string, attach interface{}) Response {
	return Response{
		Error:    nil,
		Message:  msg,
		Attached: attach,
	}
}
