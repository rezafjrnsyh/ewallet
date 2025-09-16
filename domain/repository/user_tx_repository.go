package repository

import "context"

type UserTxRepository interface {
	CreateUser(ctx context.Context, username string) (int64, error)
	Credit(ctx context.Context, userID int64, amountC int64) (int64, int64, error)
	GetBalanceCents(ctx context.Context, userID int64) (int64, error)
	Debit(ctx context.Context, userID int64, amountC int64) (int64, int64, error)
}
