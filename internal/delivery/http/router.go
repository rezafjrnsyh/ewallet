package http

import (
	"github.com/gin-gonic/gin"
	"github.com/rezafjrnsyh/ewallet/domain/usecase"
)

func NewRouter(uc usecase.UserTxUsecase) *gin.Engine {
	r := gin.Default()

	handler := NewuserTxHandler(uc)
	api := r.Group("/api")
	{
		api.POST("/users", handler.CreateUserHandler())

		tx := api.Group("/transactions")
		tx.POST("/credit", handler.CreditHandler())
		tx.POST("/debit", handler.DebitHandler())
	}

	return r
}
