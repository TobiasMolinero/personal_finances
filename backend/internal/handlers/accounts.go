package handlers

import (
	"github.com/gin-gonic/gin"

	"github.com/TobiasMolinero/personal_finances/internal/repositories"
	"github.com/TobiasMolinero/personal_finances/internal/services"
)

type AccountHandler struct {
	service *services.AccountService
}

func NewAccountHandler(service *services.AccountService) *AccountHandler {
	return &AccountHandler {
		service: service,
	}
}

func (h *AccountHandler) Create(c *gin.Context) {
	var account repositories.Account

	if err := c.ShouldBindJSON(&account); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	account.IsActive = true

	id, err := h.service.Create(account)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "Could not create account",
		})
		return
	}

	c.JSON(201, gin.H{
		"id": id,
	})
}