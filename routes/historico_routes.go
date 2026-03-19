// routes/historico_routes.go
package routes

import (
	"api_backend_go/auth"
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

// HistoricoRoutes configura as rotas do grupo /historico
func HistoricoRoutes(r *gin.Engine) {
	historico := r.Group("/historico")
	{
		// Rota geral — para funcionários internos (área restrita)
		historico.GET("", handlers.ListarHistoricoHandler)

		// ✅ Rota do cliente — lê cod_cliente do JWT, sem ID na URL
		// O middleware RequireCliente garante que só tokens de cliente chegam aqui
		historico.GET("/cliente", auth.RequireCliente(), handlers.ListarHistoricoClienteHandler)

		// Rota interna — funcionários consultam histórico de um cliente específico pelo ID
		historico.GET("/cliente/:cliente_id", handlers.ListarHistoricoPorClienteHandler)
	}
}