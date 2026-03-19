package routes

import (
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

func RegistroRotasGrupos(r *gin.Engine) {
	grupos := r.Group("/grupos")
	{
		grupos.GET("/", handlers.ListarGruposHandler)            // Listar todos
		grupos.GET("/buscar", handlers.BuscarGrupoHandler)       // ?cod_grupo=
		grupos.POST("/criar", handlers.CriarGrupoHandler)        // Criar
		grupos.PUT("/atualizar", handlers.AtualizarGrupoHandler) // Atualizar
		grupos.DELETE("/deletar", handlers.DeletarGrupoHandler)  // Deletar
	}
}
