package entities

import (
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	mailValidator "github.com/badoux/checkmail"
	pswdValidator "github.com/go-passwd/validator"
	"github.com/google/uuid"
	"time"
)

type User struct {
	ID        uuid.UUID
	Firstname string
	Lastname  string
	Password  string
	Email     string
	Avatar    []byte
	Role      UserRole
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewUser(firstname, lastname string, password string, email string, role UserRole) *User {
	return &User{
		ID:        uuid.New(),
		Firstname: firstname,
		Lastname:  lastname,
		Password:  password,
		Email:     email,
		Role:      role,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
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
