package routes

import (
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

// Igual aos outros routes do projeto
func CepRoutes(r *gin.Engine) {
	r.GET("/cep/:cep", handlers.GetCepHandler)
}
