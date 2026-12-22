package entity

import "github.com/estmaxime/parkly/services/user/internal/domain/errs"

// UserRole is what a user may do. It is carried in the access token.
type UserRole string

const (
	// AdminRole is only set on the admin account created at startup.
	AdminRole UserRole = "admin"
	// UserRoleRegular is a driver.
	UserRoleRegular UserRole = "normal_user"
	// OwnerRole is a driver who also lists parking spots.
	OwnerRole UserRole = "parking_owner"
)

// NewUserRoleFromString parses a stored role, or returns ErrInvalidUserRole.
func NewUserRoleFromString(s string) (UserRole, error) {
	switch s {
	case string(AdminRole):
		return AdminRole, nil
	case string(UserRoleRegular):
		return UserRoleRegular, nil
	case string(OwnerRole):
		return OwnerRole, nil
	default:
		return "", errs.ErrInvalidUserRole
	}
}

// String returns the role as stored and sent to clients.
func (role UserRole) String() string {
	return string(role)
}
