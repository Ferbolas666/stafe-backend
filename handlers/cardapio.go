package handlers

import (
	"api_backend_go/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CardapioHandler(c *gin.Context) {
	cardapio, err := services.GetCardapio()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cardapio)
}
