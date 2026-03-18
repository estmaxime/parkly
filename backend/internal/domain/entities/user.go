package entities

import (
	"fmt"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	mailValidator "github.com/badoux/checkmail"
	pswdValidator "github.com/go-passwd/validator"
	"time"
)

type User struct {
	ID        UserID
	Firstname string
	Lastname  string
	Password  string
	Email     string
	Avatar    []byte
	Role      UserRole
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewUser(firstname, lastname string, password string, email string, role UserRole) (*User, error) {
	const op = "entities.NewUser"
	u := &User{
		ID:        NewUserID(),
		Firstname: firstname,
		Lastname:  lastname,
		Password:  password,
		Email:     email,
		Role:      role,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := u.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return u, nil
}

func (u *User) UpdateFirstname(firstname string) {
	u.Firstname = firstname
	u.UpdatedAt = time.Now()
}

func (u *User) UpdateLastname(lastname string) {
	u.Lastname = lastname
	u.UpdatedAt = time.Now()
}

func (u *User) UpdateEmail(email string) {
	u.Email = email
	u.UpdatedAt = time.Now()
}

func (u *User) UpdatePassword(password string) {
	u.Password = password
	u.UpdatedAt = time.Now()
}

func (u *User) UpdateAvatar(avatar []byte) {
	u.Avatar = avatar
	u.UpdatedAt = time.Now()
}

func (u *User) Validate() error {
	if err := mailValidator.ValidateFormat(u.Email); err != nil {
		return errs.ErrInvalidEmail
	}

	passwordValidator := pswdValidator.New(
		pswdValidator.MinLength(8, errs.ErrLowPasswordLength),
		pswdValidator.CommonPassword(errs.ErrCommonPassword),
	)
	return passwordValidator.Validate(u.Password)
}
