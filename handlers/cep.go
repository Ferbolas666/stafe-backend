package handlers

import (
	"api_backend_go/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetCepHandler(c *gin.Context) {
	cep := c.Param("cep") // Rota: /cep/:cep

	if cep == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "CEP é obrigatório"})
		return
	}

	result, err := services.GetCepService(cep)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
