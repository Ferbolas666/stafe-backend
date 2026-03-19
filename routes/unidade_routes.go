package routes

import (
	"api_backend_go/handlers"
	"api_backend_go/services"

	"github.com/gin-gonic/gin"
)

func RegistroRotasUnidades(r *gin.Engine) {
	// Cria o service de unidades
	unidadeService := services.NewUnidadeService(services.PostgresPool)

	// Cria o handler passando o service
	h := handlers.NewUnidadeHandler(unidadeService)

	// Grupo de rotas
	unidades := r.Group("/unidades")
	{
		unidades.GET("", h.GetAll)
		unidades.GET("/:id", h.GetByID)
		unidades.POST("", h.Create)
		unidades.PUT("/:id", h.Update)
		unidades.DELETE("/:id", h.Delete)
	}
}
