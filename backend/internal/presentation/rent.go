package presentation

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/thegabrielbee/rental_houses/internal/domain/properties"
)

func RegisterRent(c *gin.Context) {
	var req properties.RegisterRent
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Use Case

	c.JSON(http.StatusOK, gin.H{})
}

func RegisterRentRoutes(r *gin.Engine) {
	group := r.Group("/rent")
	group.POST("", RegisterRent)
}
