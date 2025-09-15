package domain

import "time"

type TransactionType string

const (
	TransactionCredit TransactionType = "credit"
	TransactionDebit  TransactionType = "debit"
)

type Transaction struct {
	ID        int64
	UserID    int64
	AmountC   int64 // cents
	Type      TransactionType
	CreatedAt time.Time
}
