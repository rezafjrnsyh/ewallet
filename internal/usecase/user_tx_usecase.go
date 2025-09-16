package usecase

import (
	"context"
	"errors"
	"log"

	domain "github.com/rezafjrnsyh/ewallet/domain/entity"
	"github.com/rezafjrnsyh/ewallet/domain/repository"
	"github.com/rezafjrnsyh/ewallet/domain/usecase"
)

type userTxEwalletUsecase struct {
	repo repository.UserTxRepository
	log  *log.Logger
}

func (u *userTxEwalletUsecase) CreateUser(ctx context.Context, username string) (int64, error) {
	u.log.Printf("[usecase.create_user] username=%s", username)
	idx, err := u.repo.CreateUser(ctx, username)
	if err != nil && idx == 0 {
		u.log.Printf("Err Create User : %v", err)
		return 0, errors.New("internal server error")
	}
	return idx, nil
}

// GetBalanceCents implements usecase.UserTxUsecase.
func (u *userTxEwalletUsecase) GetBalanceCents(ctx context.Context, userID int64) (int64, error) {
	return u.repo.GetBalanceCents(ctx, userID)
}

// Credit implements usecase.UserTxUsecase.
func (u *userTxEwalletUsecase) Credit(ctx context.Context, userID int64, amountC int64) (int64, int64, error) {
	if amountC <= 0 {
		return 0, 0, domain.ErrInvalidAmount
	}
	u.log.Printf("[usecase.credit] user=%d amountC=%d", userID, amountC)
	return u.repo.Credit(ctx, userID, amountC)
}

// Debit implements usecase.UserTxUsecase.
func (u *userTxEwalletUsecase) Debit(ctx context.Context, userID int64, amountC int64) (int64, int64, error) {

	if amountC <= 0 {
		return 0, 0, domain.ErrInvalidAmount
	}
	u.log.Printf("[usecase.debit] user=%d amountC=%d", userID, amountC)
	return u.repo.Debit(ctx, userID, amountC)
}

func NewUserTxEwalletUC(repo repository.UserTxRepository,
	log *log.Logger) usecase.UserTxUsecase {
	return &userTxEwalletUsecase{
		repo: repo,
		log:  log,
	}
}
