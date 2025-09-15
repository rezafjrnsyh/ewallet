package domain

import "time"

// Gunakan cents di domain untuk hindari floating error.
type User struct {
	ID        int64
	Username  string
	BalanceC  int64 // cents
	CreatedAt time.Time
}
