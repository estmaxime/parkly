package response

import (
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
)

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	UserID       string `json:"user_id"`
	Role         string `json:"role"`
}

type User struct {
	ID        string    `json:"id"`
	Firstname string    `json:"firstname"`
	Lastname  string    `json:"lastname"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Avatar    []byte    `json:"avatar,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func UserFromApplication(user *appdto.User) *User {
	if user == nil {
		return nil
	}

	return &User{
		ID:        user.ID.String(),
		Firstname: user.Firstname,
		Lastname:  user.Lastname,
		Email:     user.Email,
		Role:      user.Role,
		Avatar:    user.Avatar,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func UsersFromApplication(users []*appdto.User) []User {
	out := make([]User, 0, len(users))
	for _, user := range users {
		mapped := UserFromApplication(user)
		if mapped != nil {
			out = append(out, *mapped)
		}
	}
	return out
}
