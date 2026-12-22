package entity

import "github.com/estmaxime/parkly/services/booking-payment/internal/domain/errs"

// PaymentStatus is the state of a payment, the payment_status enum.
type PaymentStatus string

// Payment statuses.
const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
	PaymentStatusCancelled PaymentStatus = "cancelled"
)

// BookingStatus is the state of a booking, the booking_status enum. The
// service decides which changes are allowed (see service.BookingAction).
type BookingStatus string

// Booking statuses.
const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusActive    BookingStatus = "active"
	BookingStatusCompleted BookingStatus = "completed"
	BookingStatusCancelled BookingStatus = "cancelled"
	BookingStatusRejected  BookingStatus = "rejected"
)

// CallOffReason is why a booking was cancelled or rejected, the booking_call_off_reason enum.
type CallOffReason string

// The call-off reasons. The empty one belongs to a booking that wasn't called off.
const (
	CallOffByDriver CallOffReason = "driver"
	CallOffByOwner  CallOffReason = "owner"
	CallOffByAdmin  CallOffReason = "admin"
	// CallOffSlotTaken is a booking rejected because the owner confirmed another one for the same time.
	CallOffSlotTaken      CallOffReason = "slot_taken"
	CallOffListingDeleted CallOffReason = "listing_deleted"
	// CallOffAccountDeleted is a booking whose driver's or owner's account was deleted.
	CallOffAccountDeleted CallOffReason = "account_deleted"
)

// NewBookingStatusFromString parses a booking status.
func NewBookingStatusFromString(s string) (BookingStatus, error) {
	switch s {
	case string(BookingStatusPending):
		return BookingStatusPending, nil
	case string(BookingStatusActive):
		return BookingStatusActive, nil
	case string(BookingStatusCompleted):
		return BookingStatusCompleted, nil
	case string(BookingStatusCancelled):
		return BookingStatusCancelled, nil
	case string(BookingStatusRejected):
		return BookingStatusRejected, nil
	default:
		return "", errs.ErrInvalidBookingStatus
	}
}
