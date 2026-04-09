package payment

type Service interface {
	CreatePaymentIntent(amount float64, currency string) (string, error)
	GetPaymentStatus(paymentIntentID string) (string, error)
}
