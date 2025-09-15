package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/rezafjrnsyh/ewallet/internal/config"
	ghttp "github.com/rezafjrnsyh/ewallet/internal/delivery/http"
	"github.com/rezafjrnsyh/ewallet/internal/repository/postgres"
	"github.com/rezafjrnsyh/ewallet/internal/usecase"
)

func main() {
	logger := log.New(os.Stdout, "[ewallet] ", log.LstdFlags|log.Lmicroseconds)
	err := godotenv.Load("../../.env")
	if err != nil {
		log.Fatalf("failed load .env : %v", err)
	}
	dsn := os.Getenv("DATABASE_URL") // contoh: postgres://user:pass@localhost:5432/ewallet?sslmode=disable
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	db, err := config.PsqlConnection(logger, dsn)
	if err != nil {
		logger.Fatalf("setup db: %v", err)
	}

	defer db.Close()

	repo := postgres.NewUserTxRepo(db, logger)
	uc := usecase.NewUserTxEwalletUC(repo, logger)
	router := ghttp.NewRouter(uc)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Printf("listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("listen: %v", err)
		}
	}()

	// --- Graceful Shutdown ---
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	logger.Println("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Printf("server shutdown error: %v", err)
	} else {
		logger.Println("server stopped gracefully")
	}
}
