package repository

import "context"

type UserTxRepository interface {
	CreateUser(ctx context.Context, username string, balance int64) (int64, error)
}
