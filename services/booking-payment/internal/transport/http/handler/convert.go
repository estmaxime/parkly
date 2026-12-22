package handler

import (
	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/http/oapi"
)

// defaultLimit is the shared Limit parameter's default. The request validator
// fills it in, so it only applies when a handler runs without the validator.
const defaultLimit = 20

// page returns the page that the Limit and Offset query parameters ask for.
func page(limit *oapi.Limit, offset *oapi.Offset) dto.Page {
	p := dto.Page{Limit: defaultLimit, Offset: 0}

	if limit != nil && *limit > 0 {
		p.Limit = uint64(*limit)
	}

	if offset != nil && *offset > 0 {
		p.Offset = uint64(*offset)
	}

	return p
}

func toMoney(m entity.Money) oapi.Money {
	return oapi.Money{AmountCents: m.AmountCents, Currency: m.Currency}
}

func toBooking(info *dto.BookingInfo) oapi.Booking {
	b := info.Booking

	return oapi.Booking{
		Id:        b.ID.UUID(),
		ParkingId: b.ParkingID.UUID(),
		Parking: oapi.BookedParking{
			Title:     b.Parking.Title,
			Address:   b.Parking.Address,
			Latitude:  b.Parking.Latitude,
			Longitude: b.Parking.Longitude,
		},
		UserId:     b.UserID.UUID(),
		Status:     oapi.BookingStatus(b.Status),
		StartTime:  b.StartTime,
		EndTime:    b.EndTime,
		TotalPrice: toMoney(b.Price),
		EntryCode:  info.EntryCode,
		CreatedAt:  b.CreatedAt,
		UpdatedAt:  b.UpdatedAt,
	}
}

func toBookingList(infos []*dto.BookingInfo) oapi.BookingList {
	items := make([]oapi.Booking, 0, len(infos))
	for _, info := range infos {
		items = append(items, toBooking(info))
	}

	return oapi.BookingList{Items: items}
}

func toPayment(p *dto.Payment) oapi.Payment {
	// Only payments the monolith stored before payments had booking_id lack one.
	bookingID := uuid.Nil
	if p.BookingID != nil {
		bookingID = *p.BookingID
	}

	return oapi.Payment{
		Id:              p.ID,
		UserId:          p.UserID,
		BookingId:       bookingID,
		Status:          oapi.PaymentStatus(p.Status),
		Amount:          toMoney(p.Amount),
		PaymentIntentId: p.StripePaymentIntentID,
		CreatedAt:       p.CreatedAt,
	}
}

func toCheckout(c *dto.PaymentCheckout) oapi.PaymentCheckout {
	return oapi.PaymentCheckout{
		PaymentId:       c.PaymentID,
		PaymentIntentId: c.IntentID,
		ClientSecret:    c.ClientSecret,
		EphemeralKey:    c.EphemeralKey,
		CustomerId:      c.CustomerID,
		Amount:          toMoney(c.Amount),
	}
}
