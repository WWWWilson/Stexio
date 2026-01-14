package api

import (
	"Stexio-backend/internal/db"
	"Stexio-backend/internal/model"

	"github.com/gin-gonic/gin"
)

func GetEvents(c *gin.Context) {
	var events []model.ChainEvent

	db.DB.Order("block_number desc").
		Limit(100).
		Find(&events)

	c.JSON(200, events)
}