package routes

import (
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

func EmpresaRoutes(r *gin.Engine) {
	empresa := r.Group("/empresa")
	{
		empresa.POST("", handlers.CreateEmpresaHandler)       // criar empresa
		empresa.GET("", handlers.GetEmpresasHandler)          // listar empresas
		empresa.PUT("", handlers.UpdateEmpresaHandler)        // atualizar empresa
		empresa.DELETE("/:id", handlers.DeleteEmpresaHandler) // deletar empresa
	}
}
