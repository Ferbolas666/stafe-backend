// routes/usuarios_routes.go
package routes

import (
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterUsuarioRoutes(r *gin.Engine) {
	g := r.Group("/usuarios")
	{
		g.POST("/", handlers.CreateUsuarioHandler)
		g.GET("/", handlers.GetUsuariosHandler)
		g.GET("/:id", handlers.GetUsuarioByIDHandler)
		g.GET("/cliente/:cliente_id", handlers.GetUsuariosByClienteHandler)
		g.PUT("/", handlers.UpdateUsuarioHandler)
		g.DELETE("/:id", handlers.DeleteUsuarioHandler)
		g.PUT("/:id/ativar", handlers.AtivarUsuarioHandler)
		g.PUT("/:id/desativar", handlers.DesativarUsuarioHandler)
		g.PUT("/:id/toggle", handlers.ToggleStatusUsuarioHandler)
		g.GET("/:id/status", handlers.CheckUsuarioStatusHandler)
	}
}
