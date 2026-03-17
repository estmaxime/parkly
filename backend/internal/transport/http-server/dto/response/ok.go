package response

func NewOkReponse(msg string, attach interface{}) Response {
	return Response{
		Error:    nil,
		Msg:      msg,
		Attached: attach,
	}
}
