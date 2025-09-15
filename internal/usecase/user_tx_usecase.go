package usecase

import (
	"context"
	"errors"
	"log"

	"github.com/rezafjrnsyh/ewallet/domain/repository"
	"github.com/rezafjrnsyh/ewallet/domain/usecase"
)

type userTxEwalletUsecase struct {
	repo repository.UserTxRepository
	log  *log.Logger
}

func (u *userTxEwalletUsecase) CreateUser(ctx context.Context, username string) error {
	u.log.Printf("[usecase.create_user] username=%s", username)
	idx, err := u.repo.CreateUser(ctx, username, 10000)
	if err != nil && idx == 0 {
		u.log.Printf("Err Create User : %v", err)
		return errors.New("internal server error")
	}
	return nil
}

func NewUserTxEwalletUC(repo repository.UserTxRepository,
	log *log.Logger) usecase.UserTxUsecase {
	return &userTxEwalletUsecase{
		repo: repo,
		log:  log,
	}
}
