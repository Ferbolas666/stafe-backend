package routes

import (
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

func CobrancaRoutes(r *gin.Engine) {

	cobrancas := r.Group("/cobrancas")
	{
		cobrancas.GET("/:id", handlers.GetCobrancaHandler)
		cobrancas.PUT("/:id", handlers.UpdateCobrancaHandler)
		cobrancas.DELETE("/:id", handlers.DeleteCobrancaHandler)
	}
}
