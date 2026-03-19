// routes/clientes_routes.go
package routes

import (
	"api_backend_go/handlers"
	"api_backend_go/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func ClientesRoutes(r *gin.Engine) {
	clientes := r.Group("/clientes")
	{
		// CRUD
		clientes.POST("", handlers.CreateClienteHandler)
		clientes.GET("", handlers.GetClientesHandler)
		clientes.PUT("", handlers.UpdateClienteHandler)

		// filtros
		clientes.GET("/ativos", handlers.GetClientesAtivosHandler)
		clientes.GET("/inativos", handlers.GetClientesInativosHandler)

		// COBRANÇAS DO CLIENTE
		clientes.POST("/:id/cobrancas", handlers.CreateCobrancaHandler)
		clientes.GET("/:id/cobrancas", handlers.ListCobrancasPorClienteHandler)

		// outras rotas
		clientes.GET("/:id/status", handlers.CheckClienteStatusHandler)
		clientes.GET("/:id/cobranca", handlers.GetClienteComCobrancaHandler)

		clientes.PATCH("/:id/ativar", handlers.AtivarClienteHandler)
		clientes.PATCH("/:id/desativar", handlers.DesativarClienteHandler)
		clientes.PATCH("/:id/toggle-status", handlers.ToggleStatusClienteHandler)

		// genericas por ultimo
		clientes.GET("/:id", handlers.GetClienteByIDHandler)
		clientes.DELETE("/:id", handlers.DeleteClienteHandler)

		clientes.PUT("/cobranca", handlers.UpdateClienteCobrancaHandler)
	}
}

// Adicione também o handler para verificar status:
func CheckClienteStatusHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	ativo, err := services.IsClienteAtivo(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ativo": ativo})
}
