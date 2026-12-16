package response

type MessageResponse struct {
	Message string `json:"message"`
}

type RegisterUserResponse struct {
	Message string `json:"message"`
	UserID  string `json:"user_id"`
}

type OAuthCallbackResponse struct {
	Message string `json:"message"`
	Email   string `json:"email"`
}

type OAuthErrorResponse struct {
	Error string `json:"error"`
}

// APIErrorResponse mirrors the current runtime error envelope shape.
type APIErrorResponse struct {
	Message string `json:"message"`
	Error   any    `json:"error,omitempty"`
}

func NewMessageResponse(message string) MessageResponse {
	return MessageResponse{Message: message}
}

func NewRegisterUserResponse(message, userID string) RegisterUserResponse {
	return RegisterUserResponse{
		Message: message,
		UserID:  userID,
	}
}

func NewOAuthCallbackResponse(message, email string) OAuthCallbackResponse {
	return OAuthCallbackResponse{
		Message: message,
		Email:   email,
	}
}

func NewOAuthErrorResponse(message string) OAuthErrorResponse {
	return OAuthErrorResponse{Error: message}
}
