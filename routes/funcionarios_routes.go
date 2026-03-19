package routes

import (
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

func RegistroRotasFuncionarios(r *gin.Engine) {
	funcionarios := r.Group("/funcionarios")
	{
		funcionarios.POST("/", handlers.CriarFuncionarioHandler)
		funcionarios.GET("/", handlers.ListarFuncionariosHandler)
		funcionarios.GET("/:id", handlers.BuscarFuncionarioHandler)
		funcionarios.PUT("/:id", handlers.AtualizarFuncionarioHandler)
		funcionarios.DELETE("/:id", handlers.DeletarFuncionarioHandler)
	}
}
