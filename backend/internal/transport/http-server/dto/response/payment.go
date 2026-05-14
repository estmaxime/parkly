package response

import (
	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"time"
)

type CreatePaymentResponse struct {
	PaymentID    string `json:"payment_id"`
	IntentID     string `json:"intent_id"`
	ClientSecret string `json:"client_secret"`
	EphemeralKey string `json:"ephemeral_key"`
	CustomerID   string `json:"customer_id"`
}

type PaymentResponse struct {
	ID                    string    `json:"id"`
	UserID                string    `json:"user_id"`
	ParkingID             *string   `json:"parking_id,omitempty"`
	BookingID             *string   `json:"booking_id,omitempty"`
	Status                string    `json:"status"`
	StripePaymentIntentID *string   `json:"stripe_payment_intent_id,omitempty"`
	PriceCents            int64     `json:"price_cents"`
	CreatedAt             time.Time `json:"created_at"`
}

func PaymentFromDTO(p *appdto.Payment) PaymentResponse {
	var parkingID *string
	if p.SpotID != nil {
		s := p.SpotID.String()
		parkingID = &s
	}
	var bookingID *string
	if p.BookingID != nil {
		s := p.BookingID.String()
		bookingID = &s
	}
	return PaymentResponse{
		ID:                    p.ID.String(),
		UserID:                p.UserID.String(),
		ParkingID:             parkingID,
		BookingID:             bookingID,
		Status:                p.Status,
		StripePaymentIntentID: p.StripePaymentIntentID,
		PriceCents:            p.PriceCents,
		CreatedAt:             p.CreatedAt,
	}
}
