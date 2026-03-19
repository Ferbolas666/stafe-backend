package routes

import (
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterCardapioRoutes(r *gin.Engine) {
	r.GET("/cardapio", handlers.CardapioHandler)
}
