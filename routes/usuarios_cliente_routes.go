// routes/usuarios_cliente_routes.go
package routes

import (
    "api_backend_go/auth"
    "api_backend_go/handlers"
    "github.com/gin-gonic/gin"
)

func RegistroRotasFuncionariosCliente(r *gin.Engine) {
    g := r.Group("/funcionarios/cliente", auth.RequireCliente())
    {
        g.GET("", handlers.ListarFuncionariosClienteHandler)
        g.POST("", handlers.CriarFuncionarioClienteHandler)
        g.PUT("/:id", handlers.AtualizarFuncionarioClienteHandler)
        g.PUT("/:id/desativar", handlers.DesativarFuncionarioClienteHandler)
    }
}