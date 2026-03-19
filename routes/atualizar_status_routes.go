package routes

import (
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

func RegistroRotasAtualizarStatus(r *gin.Engine) {
	r.POST("/atualizar-status", handlers.AtualizarStatusHandler)
}
