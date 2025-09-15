package usecase

import "context"

type UserTxUsecase interface {
	CreateUser(ctx context.Context, username string) error
}
