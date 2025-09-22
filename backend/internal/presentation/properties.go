package presentation

import (
	"net/http"

	"github.com/thegabrielbee/rental_houses/internal/domain/blockchains"

	"github.com/gin-gonic/gin"
	"github.com/thegabrielbee/rental_houses/internal/domain/properties"
	"github.com/thegabrielbee/rental_houses/internal/usecases"
)

const STD_NETWORK = blockchains.POLYGON

func registerPropertyHandler(c *gin.Context) {
	var req properties.RegisterPropertyDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Type != properties.House && req.Type != properties.Apartment {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid property type"})
		return
	}

	network := c.Query("network")
	if network == "" {
		network = STD_NETWORK
	}

	err := usecases.RegisterPropertyUseCase(network, req)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{})
}

func unablePropertyForRent(c *gin.Context) {
	propertyId := c.Param("propertyId")
	if propertyId == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid propertyId"})
		return
	}

	// TODO: Use Case

	c.JSON(http.StatusOK, gin.H{})
}

func registerPropertyRoutes(r *gin.Engine) {
	group := r.Group("/properties")
	group.POST("", registerPropertyHandler)
	group.PUT("/unable-rent", unablePropertyForRent)
}
