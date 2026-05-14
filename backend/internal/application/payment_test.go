package application

import (
	"context"
	"errors"
	"testing"
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	pkgpayment "github.com/PureTeamLead/parkly/pkg/payment"
	"github.com/google/uuid"
)

type paymentRepoStub struct {
	byUser        map[uuid.UUID][]*appdto.Payment
	statusChanges []paymentStatusChange
}

type paymentStatusChange struct {
	id     uuid.UUID
	status entity.PaymentStatus
}

func (r *paymentRepoStub) CreatePayment(_ context.Context, payment *appdto.Payment) error {
	if r.byUser == nil {
		r.byUser = make(map[uuid.UUID][]*appdto.Payment)
	}
	r.byUser[payment.UserID] = append(r.byUser[payment.UserID], payment)
	return nil
}

func (r *paymentRepoStub) GetPaymentByID(_ context.Context, id uuid.UUID) (*appdto.Payment, error) {
	for _, payments := range r.byUser {
		for _, payment := range payments {
			if payment.ID == id {
				return payment, nil
			}
		}
	}
	return nil, repoerrs.ErrPaymentNotFound
}

func (r *paymentRepoStub) GetByParkingID(_ context.Context, parkingID uuid.UUID) ([]*appdto.Payment, error) {
	var out []*appdto.Payment
	for _, payments := range r.byUser {
		for _, payment := range payments {
			if payment.SpotID != nil && *payment.SpotID == parkingID {
				out = append(out, payment)
			}
		}
	}
	return out, nil
}

func (r *paymentRepoStub) GetByBookingID(_ context.Context, bookingID uuid.UUID) ([]*appdto.Payment, error) {
	var out []*appdto.Payment
	for _, payments := range r.byUser {
		for _, payment := range payments {
			if payment.BookingID != nil && *payment.BookingID == bookingID {
				out = append(out, payment)
			}
		}
	}
	return out, nil
}

func (r *paymentRepoStub) GetByUserID(_ context.Context, userID uuid.UUID) ([]*appdto.Payment, error) {
	return append([]*appdto.Payment(nil), r.byUser[userID]...), nil
}

func (r *paymentRepoStub) GetByStripePaymentIntentID(_ context.Context, intentID string) (*appdto.Payment, error) {
	for _, payments := range r.byUser {
		for _, payment := range payments {
			if payment.StripePaymentIntentID != nil && *payment.StripePaymentIntentID == intentID {
				return payment, nil
			}
		}
	}
	return nil, repoerrs.ErrPaymentNotFound
}

func (r *paymentRepoStub) ChangeStatus(_ context.Context, id uuid.UUID, status entity.PaymentStatus) error {
	r.statusChanges = append(r.statusChanges, paymentStatusChange{id: id, status: status})
	for _, payments := range r.byUser {
		for _, payment := range payments {
			if payment.ID == id {
				payment.Status = string(status)
				return nil
			}
		}
	}
	return errors.New("payment not found")
}

func (r *paymentRepoStub) AddEvent(_ context.Context, _ string, _ string) error {
	return nil
}

func (r *paymentRepoStub) GetEvent(_ context.Context, _ string) (bool, error) {
	return false, nil
}

type paymentGatewayStub struct {
	createResult  *pkgpayment.CreatePaymentResult
	createErr     error
	createOptions []*pkgpayment.CreatePaymentIntentOptions
	intents       map[string]*pkgpayment.PaymentIntentDetails
	getIntentErr  error
	refundErr     error
	refunds       []refundCall
}

type refundCall struct {
	intentID       string
	amountCents    int64
	idempotencyKey string
}

func (g *paymentGatewayStub) CreateCustomer(_ context.Context, _, _ string) (string, error) {
	return "cus_test", nil
}

func (g *paymentGatewayStub) CreatePaymentIntent(_ context.Context, _ string, _ int64, _ string, options *pkgpayment.CreatePaymentIntentOptions) (*pkgpayment.CreatePaymentResult, error) {
	g.createOptions = append(g.createOptions, options)
	if g.createErr != nil {
		return nil, g.createErr
	}
	if g.createResult != nil {
		return g.createResult, nil
	}
	return &pkgpayment.CreatePaymentResult{
		IntentID:     "pi_created",
		ClientSecret: "secret",
		EphemeralKey: "eph",
		CustomerID:   "cus_test",
	}, nil
}

func (g *paymentGatewayStub) GetPaymentIntent(_ context.Context, paymentIntentID string) (*pkgpayment.PaymentIntentDetails, error) {
	if g.getIntentErr != nil {
		return nil, g.getIntentErr
	}
	intent, ok := g.intents[paymentIntentID]
	if !ok {
		return nil, errors.New("intent not found")
	}
	return intent, nil
}

func (g *paymentGatewayStub) RefundPaymentIntent(_ context.Context, paymentIntentID string, amountCents int64, idempotencyKey string) (*pkgpayment.RefundPaymentResult, error) {
	if g.refundErr != nil {
		return nil, g.refundErr
	}
	g.refunds = append(g.refunds, refundCall{
		intentID:       paymentIntentID,
		amountCents:    amountCents,
		idempotencyKey: idempotencyKey,
	})
	return &pkgpayment.RefundPaymentResult{RefundID: "re_123"}, nil
}

func (g *paymentGatewayStub) ParseWebhookEvent(_ []byte, _ string) (*pkgpayment.WebhookEvent, error) {
	return nil, nil
}

func (g *paymentGatewayStub) TestConnection(_ context.Context) error {
	return nil
}

type paymentUserRepoStub struct {
	user *entity.User
}

func (r *paymentUserRepoStub) GetByID(_ context.Context, userID entity.UserID) (*entity.User, error) {
	if r.user != nil {
		return r.user, nil
	}
	return &entity.User{
		ID:    userID,
		Email: "user@parkly.test",
	}, nil
}

func (r *paymentUserRepoStub) UpdateStripeID(_ context.Context, _ entity.UserID, customerID string) error {
	if r.user == nil {
		r.user = &entity.User{Email: "user@parkly.test"}
	}
	r.user.StripeCustomerID = &customerID
	return nil
}

func TestCreatePaymentReturnsExistingIntentOnlyWhenRecordMatchesRequest(t *testing.T) {
	userID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	paymentID := uuid.New()
	intentID := "pi_existing"
	customerID := "cus_existing"

	repo := &paymentRepoStub{byUser: map[uuid.UUID][]*appdto.Payment{
		userID: {
			{
				ID:                    paymentID,
				UserID:                userID,
				SpotID:                &parkingID,
				BookingID:             &bookingID,
				Status:                string(entity.PaymentStatusPending),
				StripePaymentIntentID: &intentID,
				PriceCents:            1234,
				CreatedAt:             time.Now(),
			},
		},
	}}
	gateway := &paymentGatewayStub{createResult: &pkgpayment.CreatePaymentResult{
		IntentID:     intentID,
		ClientSecret: "secret",
		EphemeralKey: "eph",
		CustomerID:   customerID,
	}}

	service := NewPaymentService(gateway, &paymentUserRepoStub{}, repo)
	response, err := service.CreatePayment(context.Background(), userID, &parkingID, &bookingID, 1234, "eur")
	if err != nil {
		t.Fatalf("CreatePayment returned error: %v", err)
	}

	if response.PaymentID != paymentID {
		t.Fatalf("expected existing payment id %s, got %s", paymentID, response.PaymentID)
	}
	if len(repo.byUser[userID]) != 1 {
		t.Fatalf("expected no duplicate payment record, got %+v", repo.byUser[userID])
	}
}

func TestCreatePaymentRejectsExistingIntentForDifferentRequest(t *testing.T) {
	userID := uuid.New()
	otherUserID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	intentID := "pi_existing"

	repo := &paymentRepoStub{byUser: map[uuid.UUID][]*appdto.Payment{
		otherUserID: {
			{
				ID:                    uuid.New(),
				UserID:                otherUserID,
				SpotID:                &parkingID,
				BookingID:             &bookingID,
				Status:                string(entity.PaymentStatusPending),
				StripePaymentIntentID: &intentID,
				PriceCents:            1234,
				CreatedAt:             time.Now(),
			},
		},
	}}
	gateway := &paymentGatewayStub{createResult: &pkgpayment.CreatePaymentResult{
		IntentID:     intentID,
		ClientSecret: "secret",
		EphemeralKey: "eph",
		CustomerID:   "cus_test",
	}}

	service := NewPaymentService(gateway, &paymentUserRepoStub{}, repo)
	_, err := service.CreatePayment(context.Background(), userID, &parkingID, &bookingID, 1234, "eur")
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected internal mismatch error, got %v", err)
	}
}

func TestRefundBookingPaymentRefundsUniqueVerifiedPaidPayment(t *testing.T) {
	userID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	paymentID := uuid.New()
	intentID := "pi_paid"

	repo := &paymentRepoStub{byUser: map[uuid.UUID][]*appdto.Payment{
		userID: {
			paymentRecord(paymentID, userID, parkingID, intentID, entity.PaymentStatusPaid, 1234),
		},
	}}
	gateway := &paymentGatewayStub{intents: map[string]*pkgpayment.PaymentIntentDetails{
		intentID: succeededIntent(intentID, 1234),
	}}

	service := NewPaymentService(gateway, nil, repo)
	err := service.RefundBookingPayment(context.Background(), bookingRecord(bookingID, userID, parkingID, 12.34))
	if err != nil {
		t.Fatalf("RefundBookingPayment returned error: %v", err)
	}

	if len(gateway.refunds) != 1 {
		t.Fatalf("expected 1 refund call, got %d", len(gateway.refunds))
	}
	if gateway.refunds[0] != (refundCall{intentID: intentID, amountCents: 1234, idempotencyKey: "booking-refund-" + bookingID.String() + "-" + paymentID.String()}) {
		t.Fatalf("unexpected refund call: %+v", gateway.refunds[0])
	}
	if len(repo.statusChanges) != 1 || repo.statusChanges[0].id != paymentID || repo.statusChanges[0].status != entity.PaymentStatusRefunded {
		t.Fatalf("unexpected status changes: %+v", repo.statusChanges)
	}
}

func TestRefundBookingPaymentRefundsPendingPaymentWhenProviderSucceeded(t *testing.T) {
	userID := uuid.New()
	parkingID := uuid.New()
	intentID := "pi_webhook_lag"

	repo := &paymentRepoStub{byUser: map[uuid.UUID][]*appdto.Payment{
		userID: {
			paymentRecord(uuid.New(), userID, parkingID, intentID, entity.PaymentStatusPending, 500),
		},
	}}
	gateway := &paymentGatewayStub{intents: map[string]*pkgpayment.PaymentIntentDetails{
		intentID: succeededIntent(intentID, 500),
	}}

	service := NewPaymentService(gateway, nil, repo)
	err := service.RefundBookingPayment(context.Background(), bookingRecord(uuid.New(), userID, parkingID, 5))
	if err != nil {
		t.Fatalf("RefundBookingPayment returned error: %v", err)
	}

	if len(gateway.refunds) != 1 {
		t.Fatalf("expected pending verified payment to be refunded, got %d refund calls", len(gateway.refunds))
	}
	if len(repo.statusChanges) != 1 || repo.statusChanges[0].status != entity.PaymentStatusRefunded {
		t.Fatalf("expected payment to be marked refunded, got %+v", repo.statusChanges)
	}
}

func TestRefundBookingPaymentSkipsUnpaidPendingPayment(t *testing.T) {
	userID := uuid.New()
	parkingID := uuid.New()
	intentID := "pi_unpaid"

	repo := &paymentRepoStub{byUser: map[uuid.UUID][]*appdto.Payment{
		userID: {
			paymentRecord(uuid.New(), userID, parkingID, intentID, entity.PaymentStatusPending, 500),
		},
	}}
	gateway := &paymentGatewayStub{intents: map[string]*pkgpayment.PaymentIntentDetails{
		intentID: {IntentID: intentID, Status: "requires_payment_method", AmountCents: 500, AmountReceivedCents: 0},
	}}

	service := NewPaymentService(gateway, nil, repo)
	err := service.RefundBookingPayment(context.Background(), bookingRecord(uuid.New(), userID, parkingID, 5))
	if err != nil {
		t.Fatalf("RefundBookingPayment returned error: %v", err)
	}

	if len(gateway.refunds) != 0 {
		t.Fatalf("expected no refund for unpaid payment, got %+v", gateway.refunds)
	}
	if len(repo.statusChanges) != 0 {
		t.Fatalf("expected no status changes, got %+v", repo.statusChanges)
	}
}

func TestRefundBookingPaymentUsesClosestLegacyPaymentAfterBookingCreation(t *testing.T) {
	userID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	bookingCreatedAt := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)
	paymentA := uuid.New()
	paymentB := uuid.New()
	intentA := "pi_a"
	intentB := "pi_b"

	repo := &paymentRepoStub{byUser: map[uuid.UUID][]*appdto.Payment{
		userID: {
			paymentRecordAt(paymentB, userID, parkingID, intentB, entity.PaymentStatusPaid, 500, bookingCreatedAt.Add(8*time.Minute)),
			paymentRecordAt(paymentA, userID, parkingID, intentA, entity.PaymentStatusPaid, 500, bookingCreatedAt.Add(90*time.Second)),
		},
	}}
	gateway := &paymentGatewayStub{intents: map[string]*pkgpayment.PaymentIntentDetails{
		intentA: succeededIntent(intentA, 500),
		intentB: succeededIntent(intentB, 500),
	}}

	service := NewPaymentService(gateway, nil, repo)
	err := service.RefundBookingPayment(context.Background(), bookingRecordAt(bookingID, userID, parkingID, 5, bookingCreatedAt))
	if err != nil {
		t.Fatalf("RefundBookingPayment returned error: %v", err)
	}

	if len(gateway.refunds) != 1 {
		t.Fatalf("expected one legacy refund, got %+v", gateway.refunds)
	}
	if gateway.refunds[0].intentID != intentA {
		t.Fatalf("expected closest payment intent %s to be refunded, got %+v", intentA, gateway.refunds[0])
	}
	if len(repo.statusChanges) != 1 || repo.statusChanges[0].id != paymentA {
		t.Fatalf("expected closest payment to be marked refunded, got %+v", repo.statusChanges)
	}
}

func TestRefundBookingPaymentPrefersMatchingBookingMetadata(t *testing.T) {
	userID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	otherBookingID := uuid.New()
	legacyIntent := "pi_legacy"
	matchingIntent := "pi_matching"
	otherIntent := "pi_other"

	repo := &paymentRepoStub{byUser: map[uuid.UUID][]*appdto.Payment{
		userID: {
			paymentRecord(uuid.New(), userID, parkingID, legacyIntent, entity.PaymentStatusPaid, 500),
			paymentRecord(uuid.New(), userID, parkingID, otherIntent, entity.PaymentStatusPaid, 500),
			paymentRecord(uuid.New(), userID, parkingID, matchingIntent, entity.PaymentStatusPaid, 500),
		},
	}}
	gateway := &paymentGatewayStub{intents: map[string]*pkgpayment.PaymentIntentDetails{
		legacyIntent:   succeededIntent(legacyIntent, 500),
		otherIntent:    succeededIntentWithMetadata(otherIntent, 500, map[string]string{paymentMetadataBookingID: otherBookingID.String()}),
		matchingIntent: succeededIntentWithMetadata(matchingIntent, 500, map[string]string{paymentMetadataBookingID: bookingID.String()}),
	}}

	service := NewPaymentService(gateway, nil, repo)
	err := service.RefundBookingPayment(context.Background(), bookingRecord(bookingID, userID, parkingID, 5))
	if err != nil {
		t.Fatalf("RefundBookingPayment returned error: %v", err)
	}

	if len(gateway.refunds) != 1 {
		t.Fatalf("expected one metadata refund, got %+v", gateway.refunds)
	}
	if gateway.refunds[0].intentID != matchingIntent {
		t.Fatalf("expected matching metadata intent %s to be refunded, got %+v", matchingIntent, gateway.refunds[0])
	}
}

func TestRefundBookingPaymentRejectsMultipleActiveDirectCandidatesBeforeRefunding(t *testing.T) {
	userID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	firstPaymentID := uuid.New()
	secondPaymentID := uuid.New()
	firstIntent := "pi_first"
	secondIntent := "pi_second"

	firstPayment := paymentRecord(firstPaymentID, userID, parkingID, firstIntent, entity.PaymentStatusPaid, 500)
	firstPayment.BookingID = &bookingID
	secondPayment := paymentRecord(secondPaymentID, userID, parkingID, secondIntent, entity.PaymentStatusPaid, 500)
	secondPayment.BookingID = &bookingID

	repo := &paymentRepoStub{byUser: map[uuid.UUID][]*appdto.Payment{
		userID: {firstPayment, secondPayment},
	}}
	gateway := &paymentGatewayStub{intents: map[string]*pkgpayment.PaymentIntentDetails{
		firstIntent:  succeededIntent(firstIntent, 500),
		secondIntent: succeededIntent(secondIntent, 500),
	}}

	service := NewPaymentService(gateway, nil, repo)
	err := service.RefundBookingPayment(context.Background(), bookingRecord(bookingID, userID, parkingID, 5))
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected ambiguous payment error, got %v", err)
	}
	if len(gateway.refunds) != 0 {
		t.Fatalf("expected no refund before ambiguity is resolved, got %+v", gateway.refunds)
	}
	if len(repo.statusChanges) != 0 {
		t.Fatalf("expected no status changes, got %+v", repo.statusChanges)
	}
}

func TestRefundBookingPaymentTreatsEmptyIntentMetadataAsLegacyCandidate(t *testing.T) {
	userID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	intentID := "pi_no_metadata"

	repo := &paymentRepoStub{byUser: map[uuid.UUID][]*appdto.Payment{
		userID: {
			paymentRecord(uuid.New(), userID, parkingID, intentID, entity.PaymentStatusPaid, 500),
		},
	}}
	gateway := &paymentGatewayStub{intents: map[string]*pkgpayment.PaymentIntentDetails{
		intentID: succeededIntentWithMetadata(intentID, 500, nil),
	}}

	service := NewPaymentService(gateway, nil, repo)
	err := service.RefundBookingPayment(context.Background(), bookingRecord(bookingID, userID, parkingID, 5))
	if err != nil {
		t.Fatalf("RefundBookingPayment returned error: %v", err)
	}
	if len(gateway.refunds) != 1 {
		t.Fatalf("expected no-metadata legacy payment to be refunded, got %+v", gateway.refunds)
	}
}

func TestRefundBookingPaymentAlreadyRefundedIsNoOp(t *testing.T) {
	userID := uuid.New()
	parkingID := uuid.New()

	repo := &paymentRepoStub{byUser: map[uuid.UUID][]*appdto.Payment{
		userID: {
			paymentRecord(uuid.New(), userID, parkingID, "pi_refunded", entity.PaymentStatusRefunded, 500),
		},
	}}
	gateway := &paymentGatewayStub{intents: map[string]*pkgpayment.PaymentIntentDetails{}}

	service := NewPaymentService(gateway, nil, repo)
	err := service.RefundBookingPayment(context.Background(), bookingRecord(uuid.New(), userID, parkingID, 5))
	if err != nil {
		t.Fatalf("RefundBookingPayment returned error: %v", err)
	}

	if len(gateway.refunds) != 0 {
		t.Fatalf("expected no refund for already-refunded payment, got %+v", gateway.refunds)
	}
	if len(repo.statusChanges) != 0 {
		t.Fatalf("expected no status changes, got %+v", repo.statusChanges)
	}
}

func paymentRecord(id, userID, parkingID uuid.UUID, intentID string, status entity.PaymentStatus, amountCents int64) *appdto.Payment {
	return paymentRecordAt(id, userID, parkingID, intentID, status, amountCents, time.Now())
}

func paymentRecordAt(id, userID, parkingID uuid.UUID, intentID string, status entity.PaymentStatus, amountCents int64, createdAt time.Time) *appdto.Payment {
	return &appdto.Payment{
		ID:                    id,
		UserID:                userID,
		SpotID:                &parkingID,
		Status:                string(status),
		StripePaymentIntentID: &intentID,
		PriceCents:            amountCents,
		CreatedAt:             createdAt,
	}
}

func bookingRecord(id, userID, parkingID uuid.UUID, totalPrice float64) *aggregate.Booking {
	return bookingRecordAt(id, userID, parkingID, totalPrice, time.Now().Add(-time.Minute))
}

func bookingRecordAt(id, userID, parkingID uuid.UUID, totalPrice float64, createdAt time.Time) *aggregate.Booking {
	return &aggregate.Booking{
		ID:         entity.BookingID(id),
		UserID:     entity.UserID(userID),
		ParkingID:  entity.ParkingID(parkingID),
		TotalPrice: totalPrice,
		CreatedAt:  createdAt,
	}
}

func succeededIntent(intentID string, amountCents int64) *pkgpayment.PaymentIntentDetails {
	return &pkgpayment.PaymentIntentDetails{
		IntentID:            intentID,
		Status:              pkgpayment.PaymentIntentStatusSucceeded,
		AmountCents:         amountCents,
		AmountReceivedCents: amountCents,
	}
}

func succeededIntentWithMetadata(intentID string, amountCents int64, metadata map[string]string) *pkgpayment.PaymentIntentDetails {
	intent := succeededIntent(intentID, amountCents)
	intent.Metadata = metadata
	return intent
}
