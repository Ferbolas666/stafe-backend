// routes/cidade_routes.go
package routes

import (
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

func CidadeRoutes(r *gin.Engine) {
	// Estados
	r.GET("/estados", handlers.GetEstadosHandler)

	// Cidades por estado
	r.GET("/cidades", handlers.GetCidadesByEstadoHandler)
}
