package tests

import (
	"context"
	"database/sql"
	"log"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"github.com/rezafjrnsyh/ewallet/internal/repository/postgres"
	"github.com/rezafjrnsyh/ewallet/internal/usecase"
)

func mustDB(t *testing.T) *sql.DB {
	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatalf("failed load .env : %v", err)
	}
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(20)
	db.SetConnMaxIdleTime(1 * time.Minute)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.Ping(); err != nil {
		t.Fatalf("ping db: %v", err)
	}
	t.Cleanup(func() { t.Logf("db stats: %+v", db.Stats()); _ = db.Close() })
	return db
}

func TestConcurrentCredit(t *testing.T) {
	db := mustDB(t)
	defer db.Close()

	ctx := context.Background()

	_, _ = db.ExecContext(ctx, `TRUNCATE transactions RESTART IDENTITY; TRUNCATE users RESTART IDENTITY;`)

	repo := postgres.NewUserTxRepo(db, log.Default())
	uc := usecase.NewUserTxEwalletUC(repo, log.Default())

	userID, err := uc.CreateUser(ctx, "test-user-12")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	const (
		threads     = 100
		perThread   = 100
		amountCents = 1000 * 100                               // 1000.00
		wantCents   = int64(threads * perThread * amountCents) // 10,000,000.00
	)

	var wg sync.WaitGroup
	wg.Add(threads)

	for i := 0; i < threads; i++ {
		go func() {
			defer wg.Done()
			for k := 0; k < perThread; k++ {
				if _, _, err := uc.Credit(ctx, userID, amountCents); err != nil {
					t.Errorf("credit err: %v", err)
					return
				}
			}
		}()
	}

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	select {
	case <-done:
	case <-time.After(60 * time.Second):
		t.Fatal("timeout waiting goroutines")
	}

	got, err := uc.GetBalanceCents(ctx, userID)
	if err != nil {
		t.Fatalf("get balance: %v", err)
	}
	if got != wantCents {
		t.Fatalf("balance mismatch: got=%d want=%d", got, wantCents)
	}
}
