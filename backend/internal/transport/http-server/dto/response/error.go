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

func NewValidationErrorResponse(fields map[string]string) Response {
	msg := "validation failed"
	return Response{
		Message: msg,
		Errors:  fields,
	}
}
