package email

import (
	"fmt"
	"time"
)

// The templates, for Mailer.Send. Each takes the data type named after it.
// booking_* go to the driver, parking_* to the listing's owner.
const (
	TemplateUserWelcome       = "user_welcome.tmpl"
	TemplateEmailVerification = "email_verification.tmpl"
	TemplatePassReset         = "pass_reset.tmpl"
	TemplatePassChanged       = "pass_changed.tmpl"
	TemplateUserDeleted       = "user_deleted.tmpl"

	TemplateBookingRequested = "booking_requested.tmpl"
	TemplateBookingApproved  = "booking_approved.tmpl"
	TemplateBookingRejected  = "booking_rejected.tmpl"
	TemplateBookingCanceled  = "booking_canceled.tmpl"
	TemplateBookingOver      = "booking_over.tmpl"

	TemplateParkingReserved = "parking_reserved.tmpl"
	TemplateParkingCanceled = "parking_canceled.tmpl"
	TemplateParkingRemoved  = "parking_removed.tmpl"
)

const centsPerUnit = 100

// Money is an amount in the currency's smallest unit, like the APIs' Money.
type Money struct {
	AmountCents int64
	Currency    string
}

// String returns the amount as emails show it, such as "12.50 EUR". It is only
// right for currencies with two decimals.
func (m Money) String() string {
	return fmt.Sprintf("%d.%02d %s", m.AmountCents/centsPerUnit, m.AmountCents%centsPerUnit, m.Currency)
}

// Booking is the booking an email is about. It has no entry code on purpose:
// only the app shows it, and only while the booking is active.
type Booking struct {
	ID             string
	ParkingID      string
	ParkingTitle   string
	ParkingAddress string
	// StartTime and EndTime are shown in their own time zone, with its name:
	// convert them to the parking's zone first.
	StartTime time.Time
	EndTime   time.Time
	Total     Money
}

// UserWelcome greets a new user, once their email address is verified.
type UserWelcome struct {
	FirstName string
	// Owner is true for a user who signed up to list parking spots.
	Owner bool
}

// EmailVerification has the code that proves an email address is the user's.
// It has no name: anyone can sign up with someone else's address, and must not
// be able to put words of their own in the email that person gets.
type EmailVerification struct {
	Code             string
	ExpiresInMinutes int
}

// PassReset has the code to choose a new password with.
type PassReset struct {
	FirstName        string
	Code             string
	ExpiresInMinutes int
}

// PassChanged says that the password was changed or reset.
type PassChanged struct {
	FirstName string
	ChangedAt time.Time
}

// UserDeleted confirms that an account was deleted. The account is gone when it
// is sent, so the event has to carry the address and the name.
type UserDeleted struct {
	FirstName string
	// ByAdmin is true when the user didn't delete the account themselves.
	ByAdmin bool
}

// BookingRequested confirms a paid booking that waits for the owner.
type BookingRequested struct {
	FirstName string
	Booking   Booking
	// CancelBefore is the last moment the driver can cancel.
	CancelBefore time.Time
}

// BookingApproved says that the owner confirmed the booking.
type BookingApproved struct {
	FirstName string
	Booking   Booking
	// CancelBefore is the last moment the driver can cancel.
	CancelBefore time.Time
}

// BookingRejected says that the booking won't happen.
type BookingRejected struct {
	FirstName string
	Booking   Booking
	// SlotTaken is true when the owner confirmed another booking for the same
	// time, false when they rejected this one.
	SlotTaken bool
	// Refund is nil when no refund was made.
	Refund *Money
}

// BookingCanceled tells the driver that the booking was canceled.
type BookingCanceled struct {
	FirstName string
	Booking   Booking
	// ByDriver is false when an admin canceled, or the listing or its owner's
	// account was deleted.
	ByDriver bool
	// Refund is nil when no refund was made.
	Refund *Money
}

// BookingOver asks the driver for a review. Unlike the other emails it isn't
// needed to use the service, so it has to have an unsubscribe link.
type BookingOver struct {
	FirstName string
	Booking   Booking
	// UnsubscribeURL turns these emails off on a plain POST, without signing in
	// (RFC 8058).
	UnsubscribeURL string
}

// ListUnsubscribe returns the address for the List-Unsubscribe header.
func (b BookingOver) ListUnsubscribe() string {
	return b.UnsubscribeURL
}

// ParkingReserved tells the owner that a driver booked and paid, and waits for
// their answer.
type ParkingReserved struct {
	FirstName  string
	DriverName string
	Booking    Booking
}

// ParkingCanceled tells the owner that a booking on their listing was canceled.
type ParkingCanceled struct {
	FirstName  string
	DriverName string
	Booking    Booking
}

// ParkingRemoved tells the owner that an admin deleted their listing.
type ParkingRemoved struct {
	FirstName    string
	ParkingTitle string
}
