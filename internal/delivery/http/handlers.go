package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rezafjrnsyh/ewallet/domain/usecase"
)

type userTxHandler struct {
	uc usecase.UserTxUsecase
}
type createUserReq struct {
	Username string `json:"username"`
}

func (u *userTxHandler) CreateUserHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createUserReq
		if err := c.ShouldBindJSON(&req); err != nil || req.Username == "" {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "invalid username"})
			return
		}
		err := u.uc.CreateUser(c.Request.Context(), req.Username)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "success"})
	}
}

func NewuserTxHandler(uc usecase.UserTxUsecase) *userTxHandler {
	return &userTxHandler{
		uc: uc,
	}
}
