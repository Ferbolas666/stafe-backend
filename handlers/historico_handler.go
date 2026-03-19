// handlers/historico_handler.go
package handlers

import (
	"api_backend_go/services"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// parseFiltrosHistorico extrai os parâmetros da query string e preenche a struct FiltrosHistorico
func parseFiltrosHistorico(c *gin.Context) (services.FiltrosHistorico, error) {
	var filtros services.FiltrosHistorico

	// Data início
	if fromStr := c.Query("from"); fromStr != "" {
		dataInicio, err := time.Parse("2006-01-02", fromStr)
		if err != nil {
			return filtros, err
		}
		filtros.DataInicio = &dataInicio
	} else if dataInicioStr := c.Query("data_inicio"); dataInicioStr != "" {
		dataInicio, err := time.Parse("2006-01-02", dataInicioStr)
		if err != nil {
			return filtros, err
		}
		filtros.DataInicio = &dataInicio
	}

	// Data fim
	if toStr := c.Query("to"); toStr != "" {
		dataFim, err := time.Parse("2006-01-02", toStr)
		if err != nil {
			return filtros, err
		}
		filtros.DataFim = &dataFim
	} else if dataFimStr := c.Query("data_fim"); dataFimStr != "" {
		dataFim, err := time.Parse("2006-01-02", dataFimStr)
		if err != nil {
			return filtros, err
		}
		filtros.DataFim = &dataFim
	}

	// Status
	if statusStr := c.Query("status"); statusStr != "" {
		statusInt, err := strconv.Atoi(statusStr)
		if err != nil {
			return filtros, err
		}
		filtros.Status = &statusInt
	}

	// Sort
	filtros.Sort = c.Query("sort")

	// Limit
	if limitStr := c.Query("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil {
			return filtros, err
		}
		filtros.Limit = limit
	}

	return filtros, nil
}

// ListarHistoricoHandler — rota geral /historico (área restrita, funcionários)
func ListarHistoricoHandler(c *gin.Context) {
	filtros, err := parseFiltrosHistorico(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Permite filtrar por cliente via query string na rota interna
	if clienteIDStr := c.Query("cliente_id"); clienteIDStr != "" {
		clienteID, err := strconv.Atoi(clienteIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "cliente_id inválido"})
			return
		}
		filtros.ClienteID = clienteID
	}

	historico, err := services.ListarHistorico(c.Request.Context(), filtros)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar histórico: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, historico)
}

// ListarHistoricoClienteHandler — rota GET /historico/cliente
// Lê o cod_cliente direto do JWT. O cliente não precisa (nem deve) passar o ID na URL.
func ListarHistoricoClienteHandler(c *gin.Context) {
	// ✅ Pega o cod_cliente que o middleware extraiu do JWT
	codClienteRaw, exists := c.Get("auth.cod_cliente")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token de cliente inválido ou ausente"})
		return
	}

	codCliente, ok := codClienteRaw.(int)
	if !ok || codCliente == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "cod_cliente inválido no token"})
		return
	}

	filtros, err := parseFiltrosHistorico(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// ✅ Força o filtro pelo cliente do token — cliente só vê os próprios pedidos
	filtros.ClienteID = codCliente

	historico, err := services.ListarHistorico(c.Request.Context(), filtros)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar histórico: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, historico)
}

// ListarHistoricoPorClienteHandler — rota GET /historico/cliente/:cliente_id
// Mantida para uso interno (funcionários). Em produção considere proteger com RequireFuncionario.
func ListarHistoricoPorClienteHandler(c *gin.Context) {
	// Extrai cliente_id da URL
	clienteID, err := strconv.Atoi(c.Param("cliente_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cliente_id inválido"})
		return
	}

	// Parseia os demais filtros da query string (data, status, etc.)
	filtros, err := parseFiltrosHistorico(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Sobrescreve/adiciona o cliente_id
	filtros.ClienteID = clienteID

	historico, err := services.ListarHistorico(c.Request.Context(), filtros)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar histórico: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, historico)
}
