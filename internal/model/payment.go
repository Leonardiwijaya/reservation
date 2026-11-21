package model

import "time"

const (
	PaymentStatusPending  = "pending"
	PaymentStatusPaid     = "paid"
	PaymentStatusFailed   = "failed"
	PaymentStatusExpired  = "expired"
	PaymentStatusRefunded = "refunded"
)

const (
	PaymentMethodBankTransfer = "bank_transfer"
	PaymentMethodCreditCard   = "credit_card"
	PaymentMethodEWallet      = "e_wallet"
)

type Payment struct {
	ID         string     `gorm:"type:uuid;primaryKey;default:uuidv7()" json:"id"`
	BookingID  string     `gorm:"type:uuid;not null;uniqueIndex" json:"booking_id"`
	Amount     float64    `gorm:"type:numeric(12,2);not null" json:"amount"`
	Method     string     `gorm:"type:varchar(30);not null" json:"method"`
	Status     string     `gorm:"type:varchar(20);not null;default:pending" json:"status"`
	PaidAt     *time.Time `json:"paid_at"`
	RefundedAt *time.Time `json:"refunded_at"`
	RefundedBy *string    `gorm:"type:uuid" json:"refunded_by"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
