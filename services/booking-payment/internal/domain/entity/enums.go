package entity

import "github.com/estmaxime/parkly/services/booking-payment/internal/domain/errs"

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
	PaymentStatusCancelled PaymentStatus = "cancelled"
)

type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusActive    BookingStatus = "active"
	BookingStatusCompleted BookingStatus = "completed"
	BookingStatusCancelled BookingStatus = "cancelled"
	BookingStatusRejected  BookingStatus = "rejected"
)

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

func (s BookingStatus) CanTransitionTo(next BookingStatus) bool {
	switch s {
	case BookingStatusPending:
		return next == BookingStatusActive || next == BookingStatusCancelled || next == BookingStatusRejected
	case BookingStatusActive:
		return next == BookingStatusCompleted || next == BookingStatusCancelled
	case BookingStatusCompleted, BookingStatusCancelled, BookingStatusRejected:
		return false
	default:
		return false
	}
}
