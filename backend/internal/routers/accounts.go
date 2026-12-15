package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/TobiasMolinero/personal_finances/internal/handlers"
)

func RegisterAccountRoutes(
	router *gin.RouterGroup,
	handler *handlers.AccountHandler,
) {	
	accounts := router.Group("/accounts")

	// accounts.GET("", handler.GetAll)
	// accounts.GET("/:id", handler.GetByID)
	accounts.POST("", handler.Create)
	// accounts.PUT("/:id", handler.Update)
	// accounts.DELETE("/:id", handler.Delete)
}