// routes/locais_entrega_routes.go
package routes

import (
	"api_backend_go/auth"
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

// RegisterLocaisEntregaRoutes — área interna (funcionários autenticados)
func RegisterLocaisEntregaRoutes(r *gin.Engine) {
	g := r.Group("/locais-entrega/interno")
	{
		// GET  /locais-entrega/cliente/:cliente_id     — lista locais de um cliente
		g.GET("/cliente/:cliente_id", handlers.ListarLocaisEntregaHandler)

		// POST /locais-entrega/cliente/:cliente_id     — cria local para um cliente
		g.POST("/cliente/:cliente_id", handlers.CriarLocalEntregaHandler)

		// PUT  /locais-entrega/cliente/:cliente_id/:id — atualiza local
		g.PUT("/cliente/:cliente_id/:id", handlers.AtualizarLocalEntregaHandler)

		// PATCH /locais-entrega/cliente/:cliente_id/:id/desativar
		g.PATCH("/cliente/:cliente_id/:id/desativar", handlers.DesativarLocalEntregaHandler)
	}
}

// RegistroRotasLocaisEntregaCliente — área do cliente (portal, token de cliente)
func RegistroRotasLocaisEntregaCliente(r *gin.Engine) {
	g := r.Group("/locais-entrega/cliente", auth.RequireCliente())
	{
		// GET  /locais-entrega/cliente       — lista os locais do cliente logado
		g.GET("", handlers.ListarLocaisEntregaClienteHandler)

		// POST /locais-entrega/cliente       — cria novo local
		g.POST("", handlers.CriarLocalEntregaClienteHandler)

		// PUT  /locais-entrega/cliente/:id   — atualiza local
		g.PUT("/:id", handlers.AtualizarLocalEntregaClienteHandler)

		// PATCH /locais-entrega/cliente/:id/desativar
		g.PATCH("/:id/desativar", handlers.DesativarLocalEntregaClienteHandler)
	}
}