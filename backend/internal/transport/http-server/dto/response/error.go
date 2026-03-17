package response

func NewErrorResponse(err error, errMsg string) Response {
	return Response{
		Error:   err,
		Message: errMsg,
	}
}
