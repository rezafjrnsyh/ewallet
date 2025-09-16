package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	domain "github.com/rezafjrnsyh/ewallet/domain/entity"
	"github.com/rezafjrnsyh/ewallet/domain/repository"
)

type psqlUserTxRepo struct {
	db  *sql.DB
	log *log.Logger
}

// CreateUser implements repository.UserTxRepository.
func (p *psqlUserTxRepo) CreateUser(ctx context.Context, username string) (int64, error) {
	var id int64
	err := p.db.QueryRowContext(ctx, `
		INSERT INTO users (username)
		VALUES ($1)
		RETURNING id
	`, username).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, err
}

// GetBalanceCents implements repository.UserTxRepository.
func (p *psqlUserTxRepo) GetBalanceCents(ctx context.Context, userID int64) (int64, error) {
	var c int64
	err := p.db.QueryRowContext(ctx, `SELECT (balance*100)::bigint FROM users WHERE id=$1`, userID).Scan(&c)
	if err == sql.ErrNoRows {
		return 0, domain.ErrNotFound
	}
	return c, err
}

func (p *psqlUserTxRepo) txid(ctx context.Context, tx *sql.Tx) string {
	var id string
	_ = tx.QueryRowContext(ctx, "SELECT txid_current()::text").Scan(&id)
	return id
}

// Credit implements repository.UserTxRepository.
func (p *psqlUserTxRepo) Credit(ctx context.Context, userID int64, amountC int64) (int64, int64, error) {
	tx, err := p.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return 0, 0, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	tid := p.txid(ctx, tx)
	p.log.Printf("[repo.credit] tx=%s user=%d amountC=%d", tid, userID, amountC)

	var newBalC int64
	err = tx.QueryRowContext(ctx, `
		UPDATE users
		SET balance = balance + ($1::numeric / 100.0)
		WHERE id = $2
		RETURNING (balance * 100)::bigint
	`, amountC, userID).Scan(&newBalC)
	if err != nil {
		return 0, 0, fmt.Errorf("update balance: %w", err)
	}

	var txID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO transactions (user_id, amount, type, created_at)
		VALUES ($1, ($2::numeric/100.0), 'credit', $3)
		RETURNING id
	`, userID, amountC, time.Now()).Scan(&txID)
	if err != nil {
		return 0, 0, fmt.Errorf("insert transaction: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return 0, 0, err
	}
	p.log.Printf("[repo.credit.done] tx=%s txID=%d newBalC=%d", tid, txID, newBalC)
	return txID, newBalC, nil
}

// Debit implements repository.UserTxRepository.
func (p *psqlUserTxRepo) Debit(ctx context.Context, userID int64, amountC int64) (int64, int64, error) {
	tx, err := p.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return 0, 0, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	tid := p.txid(ctx, tx)
	p.log.Printf("[repo.debit] tx=%s user=%d amountC=%d", tid, userID, amountC)

	var newBalC int64
	err = tx.QueryRowContext(ctx, `
		UPDATE users
		SET balance = balance - ($1::numeric / 100.0)
		WHERE id = $2 AND balance >= ($1::numeric / 100.0)
		RETURNING (balance * 100)::bigint
	`, amountC, userID).Scan(&newBalC)
	if err == sql.ErrNoRows {
		fmt.Println(err)
		return 0, 0, domain.ErrInsufficientFund
	}
	if err != nil {
		return 0, 0, fmt.Errorf("update balance: %w", err)
	}

	var txID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO transactions (user_id, amount, type, created_at)
		VALUES ($1, ($2::numeric/100.0), 'debit', $3)
		RETURNING id
	`, userID, amountC, time.Now()).Scan(&txID)
	if err != nil {
		return 0, 0, fmt.Errorf("insert transaction: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return 0, 0, err
	}
	p.log.Printf("[repo.debit.done] tx=%s txID=%d newBalC=%d", tid, txID, newBalC)
	return txID, newBalC, nil
}

func NewUserTxRepo(db *sql.DB, log *log.Logger) repository.UserTxRepository {
	return &psqlUserTxRepo{
		db:  db,
		log: log,
	}
}
