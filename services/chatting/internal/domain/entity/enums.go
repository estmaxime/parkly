package entity

// MessageStatus is how far a message got: stored, on the recipient's socket, read.
type MessageStatus string

const (
	// MessageStatusSent is a stored message.
	MessageStatusSent MessageStatus = "sent"
	// MessageStatusDelivered is a message that reached the recipient's socket.
	MessageStatusDelivered MessageStatus = "delivered"
	// MessageStatusRead is a message the recipient marked read.
	MessageStatusRead MessageStatus = "read"
)
