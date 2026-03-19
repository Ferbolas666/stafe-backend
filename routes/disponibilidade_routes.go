package routes

import (
	"api_backend_go/handlers"
	"api_backend_go/services"

	"github.com/gin-gonic/gin"
)

func RegistroRotasDisponibilidade(r *gin.Engine) {
	service := services.NewDisponibilidadeService(services.PostgresPool)
	handler := handlers.NewDisponibilidadeHandler(service)

	r.GET("/disponibilidades", handler.Listar)
	r.POST("/disponibilidades", handler.Criar)
	r.DELETE("/disponibilidades/:id", handler.Deletar)
}
