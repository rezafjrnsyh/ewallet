package postgres

import (
	"context"
	"database/sql"
	"log"

	"github.com/rezafjrnsyh/ewallet/domain/repository"
)

type psqlUserTxRepo struct {
	db  *sql.DB
	log *log.Logger
}

// CreateUser implements repository.UserTxRepository.
func (p *psqlUserTxRepo) CreateUser(ctx context.Context, username string, balance int64) (int64, error) {
	var id int64
	err := p.db.QueryRowContext(ctx, `
		INSERT INTO users (username, balance)
		VALUES ($1, $2)
		RETURNING id
	`, username, balance).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, err
}

func NewUserTxRepo(db *sql.DB, log *log.Logger) repository.UserTxRepository {
	return &psqlUserTxRepo{
		db:  db,
		log: log,
	}
}
