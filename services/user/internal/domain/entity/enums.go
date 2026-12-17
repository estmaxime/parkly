package entity

import "github.com/estmaxime/parkly/services/user/internal/domain/errs"

type UserRole string

const (
	AdminRole       UserRole = "admin"
	UserRoleRegular UserRole = "normal_user"
	OwnerRole       UserRole = "parking_owner"
)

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

func (role UserRole) String() string {
	return string(role)
}
