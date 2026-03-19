package handlers

import (
	"api_backend_go/models"
	"api_backend_go/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreateCobrancaHandler cria um novo local de entrega
// POST /clientes/:clienteId/cobrancas
func CreateCobrancaHandler(c *gin.Context) {
	clienteIDParam := c.Param("clienteId")
	clienteID, err := strconv.Atoi(clienteIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID do cliente inválido"})
		return
	}

	var cobranca models.ClienteCobranca
	if err := c.ShouldBindJSON(&cobranca); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Erro ao decodificar JSON: " + err.Error()})
		return
	}

	cobranca.CodCliente = clienteID

	id, err := services.CreateCobranca(cobranca)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar local de entrega: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"codigo": id})
}

// ListCobrancasPorClienteHandler lista todos os locais de entrega de um cliente
// GET /clientes/:clienteId/cobrancas
func ListCobrancasPorClienteHandler(c *gin.Context) {
	clienteIDParam := c.Param("clienteId")
	clienteID, err := strconv.Atoi(clienteIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID do cliente inválido"})
		return
	}

	cobrancas, err := services.GetCobrancasByCliente(clienteID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao listar locais de entrega: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, cobrancas)
}

// GetCobrancaHandler retorna um local de entrega por ID
// GET /cobrancas/:id
func GetCobrancaHandler(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	cobranca, err := services.GetCobrancaByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Local de entrega não encontrado"})
		return
	}

	c.JSON(http.StatusOK, cobranca)
}

// UpdateCobrancaHandler atualiza um local de entrega
// PUT /cobrancas/:id
func UpdateCobrancaHandler(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var cobranca models.ClienteCobranca
	if err := c.ShouldBindJSON(&cobranca); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Erro ao decodificar JSON: " + err.Error()})
		return
	}

	cobranca.Codigo = id

	err = services.UpdateCobranca(cobranca)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar: " + err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// DeleteCobrancaHandler remove um local de entrega
// DELETE /cobrancas/:id
func DeleteCobrancaHandler(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	err = services.DeleteCobranca(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao deletar: " + err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
