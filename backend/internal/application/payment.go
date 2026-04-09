package application

import "github.com/PureTeamLead/parkly/pkg/payment"

type PaymentService struct {
	gateway payment.Service
	repo    postgres.PaymentRepository
}
