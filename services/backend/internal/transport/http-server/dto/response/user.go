package response

import (
	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
)

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	UserID       string `json:"user_id"`
	Role         string `json:"role"`
}

type User struct {
	ID               string  `json:"id"`
	Firstname        string  `json:"firstname"`
	Lastname         string  `json:"lastname"`
	Email            string  `json:"email"`
	Role             string  `json:"role"`
	PhotoID          *string `json:"photo_id,omitempty"`
	StripeCustomerID *string `json:"stripe_customer_id,omitempty"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
}

// PublicUser is a user profile as other users see it: User without the
// private fields (email, stripe_customer_id).
type PublicUser struct {
	ID        string  `json:"id"`
	Firstname string  `json:"firstname"`
	Lastname  string  `json:"lastname"`
	Role      string  `json:"role"`
	PhotoID   *string `json:"photo_id,omitempty"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

type AvatarUploadURLResponse struct {
	UploadURL string `json:"upload_url"`
}

type AvatarDownloadURLResponse struct {
	DownloadURL string `json:"download_url"`
}

func UserFromApplication(user *appdto.User) *User {
	if user == nil {
		return nil
	}

	var photoID *string
	if user.PhotoID != nil {
		s := user.PhotoID.String()
		photoID = &s
	}

	return &User{
		ID:               user.ID.String(),
		Firstname:        user.Firstname,
		Lastname:         user.Lastname,
		Email:            user.Email,
		Role:             user.Role,
		PhotoID:          photoID,
		StripeCustomerID: user.StripeCustomerID,
		CreatedAt:        user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:        user.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// PublicUserFromApplication maps user to the profile other users may see.
func PublicUserFromApplication(user *appdto.User) *PublicUser {
	full := UserFromApplication(user)
	if full == nil {
		return nil
	}

	return &PublicUser{
		ID:        full.ID,
		Firstname: full.Firstname,
		Lastname:  full.Lastname,
		Role:      full.Role,
		PhotoID:   full.PhotoID,
		CreatedAt: full.CreatedAt,
		UpdatedAt: full.UpdatedAt,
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
