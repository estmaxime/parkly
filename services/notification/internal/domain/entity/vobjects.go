package entity

import "github.com/google/uuid"

type (
	UserID uuid.UUID
)

func NewUserID() UserID {
	return UserID(uuid.New())
}

func NewUserIDFromString(s string) (UserID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return UserID(uuid.Nil), err
	}
	return UserID(id), nil
}

func (u UserID) String() string {
	return uuid.UUID(u).String()
}

func (u UserID) UUID() uuid.UUID {
	return uuid.UUID(u)
}
