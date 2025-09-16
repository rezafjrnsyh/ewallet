package http

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	domain "github.com/rezafjrnsyh/ewallet/domain/entity"
	"github.com/rezafjrnsyh/ewallet/domain/usecase"
)

type userTxHandler struct {
	uc usecase.UserTxUsecase
}
type createUserReq struct {
	Username string `json:"username"`
}

type creditDebitReq struct {
	UserID int64   `json:"user_id"`
	Amount float64 `json:"amount"`
}

func toCents(v float64) int64   { return int64(v*100 + 0.5) }
func fromCents(c int64) float64 { return float64(c) / 100.0 }

func (u *userTxHandler) CreateUserHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createUserReq
		if err := c.ShouldBindJSON(&req); err != nil || req.Username == "" {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "invalid username"})
			return
		}
		idx, err := u.uc.CreateUser(c.Request.Context(), req.Username)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "success", "id": idx})
	}
}

func (u *userTxHandler) CreditHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req creditDebitReq
		if err := c.ShouldBindJSON(&req); err != nil || req.UserID <= 0 || req.Amount <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid amount"})
			return
		}
		txID, newBalC, err := u.uc.Credit(c.Request.Context(), req.UserID, toCents(req.Amount))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status":         "success",
			"transaction_id": txID,
			"new_balance":    fromCents(newBalC),
		})
	}
}

func (u *userTxHandler) DebitHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req creditDebitReq
		if err := c.ShouldBindJSON(&req); err != nil || req.UserID <= 0 || req.Amount <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid amount"})
			return
		}
		fmt.Println(req.Amount)
		txID, newBalC, err := u.uc.Debit(c.Request.Context(), req.UserID, toCents(req.Amount))
		if err != nil {
			if err == domain.ErrInsufficientFund {
				c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Insufficient funds"})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status":         "success",
			"transaction_id": txID,
			"new_balance":    fromCents(newBalC),
		})
	}
}

func NewuserTxHandler(uc usecase.UserTxUsecase) *userTxHandler {
	return &userTxHandler{
		uc: uc,
	}
}
