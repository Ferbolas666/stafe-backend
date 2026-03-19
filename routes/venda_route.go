// routes/venda_route.go
package routes

import (
	"api_backend_go/auth"
	
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterVendaRoutes(r *gin.Engine) {
    r.GET("/itens-venda", handlers.GetTodosItensVendaHandler)

    // Área do cliente — filtrado pelo cod_cliente do token JWT
    r.GET("/itens-venda/cliente", auth.RequireCliente(), handlers.GetItensVendaClienteHandler)
}