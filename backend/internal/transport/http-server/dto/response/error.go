package response

func NewErrorResponse(err error, errMsg string) Response {
	var detail *string
	if err != nil {
		s := err.Error()
		detail = &s
	}
	return Response{
		Error:   detail,
		Message: errMsg,
	}
}
