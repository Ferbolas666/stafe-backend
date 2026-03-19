// handlers/clientes.go
package handlers

import (
	"api_backend_go/models"
	"api_backend_go/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Cria cliente + cliente_cobranca
func CreateClienteHandler(c *gin.Context) {
	var payload struct {
		Cliente         models.Cliente         `json:"cliente"`
		ClienteCobranca models.ClienteCobranca `json:"cliente_cobranca"`
	}

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	codCliente, err := services.CreateClienteComCobranca(
		payload.Cliente,
		payload.ClienteCobranca,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Cliente criado com sucesso",
		"cod_cliente": codCliente,
	})
}

// LISTAR CLIENTES
func GetClientesHandler(c *gin.Context) {
	clientes, err := services.GetClientes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, clientes)
}

// Atualiza cliente
func UpdateClienteHandler(c *gin.Context) {
	var cliente models.Cliente

	if err := c.ShouldBindJSON(&cliente); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.UpdateCliente(cliente); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cliente atualizado com sucesso"})
}

// Deleta cliente
func DeleteClienteHandler(c *gin.Context) {
	idParam := c.Param("id")
	codCliente, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	if err := services.DeleteCliente(codCliente); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cliente deletado com sucesso"})
}

// 🔥 ATIVAR CLIENTE
func AtivarClienteHandler(c *gin.Context) {
	idParam := c.Param("id")
	codCliente, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	if err := services.AtivarCliente(codCliente); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Cliente ativado com sucesso",
		"ativo":   "1",
	})
}

// 🔥 DESATIVAR CLIENTE
func DesativarClienteHandler(c *gin.Context) {
	idParam := c.Param("id")
	codCliente, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	if err := services.DesativarCliente(codCliente); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Cliente desativado com sucesso",
		"ativo":   "0",
	})
}

// 🔥 ALTERNAR STATUS DO CLIENTE (TOGGLE)
func ToggleStatusClienteHandler(c *gin.Context) {
	idParam := c.Param("id")
	codCliente, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	novoStatus, err := services.ToggleStatusCliente(codCliente)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	statusTexto := "ativado"
	if novoStatus == "0" {
		statusTexto = "desativado"
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Status do cliente alterado com sucesso",
		"ativo":   novoStatus,
		"status":  statusTexto,
	})
}

// 🔥 LISTAR CLIENTES ATIVOS
func GetClientesAtivosHandler(c *gin.Context) {
	clientes, err := services.GetClientesAtivos()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, clientes)
}

// 🔥 LISTAR CLIENTES INATIVOS
func GetClientesInativosHandler(c *gin.Context) {
	clientes, err := services.GetClientesInativos()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, clientes)
}

// 🔥 VERIFICAR STATUS DE UM CLIENTE (OPCIONAL)
func CheckClienteStatusHandler(c *gin.Context) {
	idParam := c.Param("id")
	codCliente, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	ativo, err := services.IsClienteAtivo(codCliente)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"cod_cliente": codCliente,
		"ativo":       ativo,
	})
}

// 🔥 BUSCAR CLIENTE POR ID (OPCIONAL - se não tiver no services, você pode implementar)
func GetClienteByIDHandler(c *gin.Context) {
	idParam := c.Param("id")
	codCliente, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	// Buscar todos os clientes
	clientes, err := services.GetClientes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Procurar cliente específico
	var clienteEncontrado *models.Cliente
	for _, cliente := range clientes {
		if cliente.CodCliente == codCliente {
			clienteEncontrado = &cliente
			break
		}
	}

	if clienteEncontrado == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cliente não encontrado"})
		return
	}

	c.JSON(http.StatusOK, clienteEncontrado)
}

// GetClienteComCobrancaHandler obtém um cliente com seus dados de cobrança
func GetClienteComCobrancaHandler(c *gin.Context) {
	idStr := c.Param("id")
	codCliente, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(400, gin.H{"error": "ID do cliente inválido"})
		return
	}

	cliente, cobranca, err := services.GetClienteComCobrancaPorID(codCliente)
	if err != nil {
		c.JSON(404, gin.H{"error": "Cliente não encontrado"})
		return
	}

	c.JSON(200, gin.H{
		"cliente":  cliente,
		"cobranca": cobranca,
	})
}

// 🔥 ATUALIZAR COBRANÇA (Local de Entrega)
func UpdateClienteCobrancaHandler(c *gin.Context) {
	var cobranca models.ClienteCobranca

	if err := c.ShouldBindJSON(&cobranca); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.UpdateClienteCobranca(cobranca); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cobrança atualizada com sucesso"})
}
