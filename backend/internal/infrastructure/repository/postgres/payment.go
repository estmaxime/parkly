package postgres

import "github.com/PureTeamLead/parkly/pkg/storage/postgres"

type paymentRepository struct {
	db *postgres.DB
}

func NewPaymentRepository(db *postgres.DB) *paymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) CreatePayment(payment *Payment) error {
	const op = "postgres.(paymentRepository).CreatePayment"
	query := `
		INSERT INTO payments (id, user_id, amount, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	if _, err := r.db.Exec(op, query,
		payment.ID,
		payment.UserID,
		payment.Amount,
		payment.Status,
		payment.CreatedAt,
		payment.UpdatedAt,
	); err != nil {
		return err
	}
	return nil
}

func (r *paymentRepository) InsertEvent() {
	
}

func (r *paymentRepository) GetPaymentByID(id string) (*Payment, error) {
	const op = "postgres.(paymentRepository).GetPaymentByID"
	query := `
		SELECT id, user_id, amount, status, created_at, updated_at
		FROM payments
		WHERE id = $1
	`
	var payment Payment
	if err := r.db.Get(op, query, &payment, id); err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *paymentRepository) UpdatePayment(payment *Payment) error {
	const op = "postgres.(paymentRepository).UpdatePayment"
	query := `
		UPDATE payments
		SET user_id = $2, amount = $3, status = $4, updated_at = $5
		WHERE id = $1
	`
	if _, err := r.db.Exec(op, query,
		payment.ID,
		payment.UserID,
		payment.Amount,
		payment.Status,
		payment.UpdatedAt,
	); err != nil {
		return err
	}
	return nil
}
