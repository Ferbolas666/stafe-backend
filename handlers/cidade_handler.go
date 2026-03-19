// handlers/cidade_handler.go
package handlers

import (
	"api_backend_go/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Lista todos os estados
func GetEstadosHandler(c *gin.Context) {
	estados, err := services.GetEstados()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível listar estados"})
		return
	}

	c.JSON(http.StatusOK, estados)
}

// Lista cidades por cod_estado
func GetCidadesByEstadoHandler(c *gin.Context) {
	codEstadoParam := c.Query("cod_estado")
	if codEstadoParam == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parâmetro cod_estado é obrigatório"})
		return
	}

	codEstado, err := strconv.Atoi(codEstadoParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cod_estado inválido"})
		return
	}

	cidades, err := services.GetCidadesByEstado(codEstado)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível listar cidades"})
		return
	}

	c.JSON(http.StatusOK, cidades)
}
