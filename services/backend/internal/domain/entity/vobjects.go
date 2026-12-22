package entity

import "github.com/google/uuid"

type (
	UserID         uuid.UUID
	ParkingID      uuid.UUID
	ReviewID       uuid.UUID
	BookingID      uuid.UUID
	ConversationID uuid.UUID
	MessageID      uuid.UUID
)

func NewUserID() UserID {
	return UserID(uuid.Must(uuid.NewV7()))
}

func NewParkingID() ParkingID {
	return ParkingID(uuid.Must(uuid.NewV7()))
}

func NewReviewID() ReviewID {
	return ReviewID(uuid.Must(uuid.NewV7()))
}

func NewBookingID() BookingID {
	return BookingID(uuid.Must(uuid.NewV7()))
}

func NewUserIDFromString(s string) (UserID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return UserID(uuid.Nil), err
	}
	return UserID(id), nil
}

func NewParkingIDFromString(s string) (ParkingID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return ParkingID(uuid.Nil), err
	}
	return ParkingID(id), nil
}

func NewReviewIDFromString(s string) (ReviewID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return ReviewID(uuid.Nil), err
	}
	return ReviewID(id), nil
}

func NewBookingIDFromString(s string) (BookingID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return BookingID(uuid.Nil), err
	}
	return BookingID(id), nil
}

func NewConversationID() ConversationID {
	return ConversationID(uuid.Must(uuid.NewV7()))
}

func NewMessageID() MessageID {
	return MessageID(uuid.Must(uuid.NewV7()))
}

func NewConversationIDFromString(s string) (ConversationID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return ConversationID(uuid.Nil), err
	}
	return ConversationID(id), nil
}

func NewMessageIDFromString(s string) (MessageID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return MessageID(uuid.Nil), err
	}
	return MessageID(id), nil
}

func (u UserID) String() string {
	return uuid.UUID(u).String()
}

func (p ParkingID) String() string {
	return uuid.UUID(p).String()
}

func (r ReviewID) String() string {
	return uuid.UUID(r).String()
}

func (b BookingID) String() string {
	return uuid.UUID(b).String()
}

func (u UserID) UUID() uuid.UUID {
	return uuid.UUID(u)
}

func (p ParkingID) UUID() uuid.UUID {
	return uuid.UUID(p)
}

func (r ReviewID) UUID() uuid.UUID {
	return uuid.UUID(r)
}

func (b BookingID) UUID() uuid.UUID {
	return uuid.UUID(b)
}

func (c ConversationID) String() string {
	return uuid.UUID(c).String()
}

func (m MessageID) String() string {
	return uuid.UUID(m).String()
}

func (c ConversationID) UUID() uuid.UUID {
	return uuid.UUID(c)
}

func (m MessageID) UUID() uuid.UUID {
	return uuid.UUID(m)
}
