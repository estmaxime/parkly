// Package postgres stores bookings, payments and Stripe customers in the
// service's own Postgres database.
package postgres

// Table and column names.
const (
	bookingTable        = "bookings"
	paymentTable        = "parking_sessions"
	stripeEventTable    = "processed_stripe_events"
	stripeCustomerTable = "stripe_customers"

	idColumn        = "id"
	userIDColumn    = "user_id"
	ownerIDColumn   = "owner_id"
	parkingIDColumn = "parking_id"
	bookingIDColumn = "booking_id"
	statusColumn    = "status"
	createdAtColumn = "created_at"
	updatedAtColumn = "updated_at"
	deletedAtColumn = "deleted_at"

	startTimeColumn      = "start_time"
	endTimeColumn        = "end_time"
	amountCentsColumn    = "amount_cents"
	currencyColumn       = "currency"
	parkingTitleColumn   = "parking_title"
	parkingAddressColumn = "parking_address"
	latitudeColumn       = "latitude"
	longitudeColumn      = "longitude"

	calledOffReasonColumn     = "called_off_reason"
	callOffEventPendingColumn = "call_off_event_pending"
	reviewRemindedAtColumn    = "review_reminded_at"

	intentIDColumn   = "stripe_payment_intent_id"
	priceCentsColumn = "price_cents"

	stripeEventIDColumn    = "stripe_event_id"
	eventTypeColumn        = "event_type"
	processedAtColumn      = "processed_at"
	stripeCustomerIDColumn = "stripe_customer_id"
)

// bookingColumns are the columns a booking is read from, in dto.BookingDTO.ScanDest order.
func bookingColumns() []string {
	return []string{
		idColumn, parkingIDColumn, userIDColumn, ownerIDColumn, statusColumn, startTimeColumn, endTimeColumn,
		amountCentsColumn, currencyColumn, parkingTitleColumn, parkingAddressColumn, latitudeColumn, longitudeColumn,
		calledOffReasonColumn, createdAtColumn, updatedAtColumn,
	}
}

// paymentColumns are the columns a payment is read from, in dto.Payment.ScanDest order.
func paymentColumns() []string {
	return []string{
		idColumn, userIDColumn, parkingIDColumn, bookingIDColumn, statusColumn, intentIDColumn,
		priceCentsColumn, currencyColumn, createdAtColumn,
	}
}
