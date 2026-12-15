package routers

import (
	"github.com/TobiasMolinero/personal_finances/internal/handlers"
	"github.com/gin-gonic/gin"
)

func New(
	accountHandler *handlers.AccountHandler,
) *gin.Engine {
	router := gin.Default()

	api := router.Group("/api/v1")

	RegisterAccountRoutes(api, accountHandler)

	return router
}