package cqrs

type CreateUserCommand struct {
	Email       string
	Password    string
	FirstName   string
	LastName    string
	PhoneNumber string
	Role        string
}

type UpdateUserCommand struct {
	ID          string
	Email       *string
	Password    *string
	FirstName   *string
	LastName    *string
	PhoneNumber *string
}

type DeleteUserCommand struct {
	ID string
}

type GetUserByIDQuery struct {
	ID string
}

type GetAllUsersQuery struct {
	Page     int
	PageSize int
}
