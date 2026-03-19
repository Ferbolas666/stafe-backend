package routes

import (
	"api_backend_go/handlers"
	"api_backend_go/services"

	"github.com/gin-gonic/gin"
)

func RegistroRotasProdutos(r *gin.Engine) {
	// Cria o service de produtos
	produtoService := services.NewProdutoService(services.PostgresPool) // services.DB é o pool do Postgres

	// Cria o handler passando o service
	h := handlers.NewProdutoHandler(produtoService)

	// Grupo de rotas
	produtos := r.Group("/produtos")
	{
		// CRUD básico
		produtos.GET("", h.GetAll)
		produtos.GET("/:id", h.GetByID)
		produtos.POST("", h.Create)
		produtos.PUT("/:id", h.Update)
		produtos.DELETE("/:id", h.Delete)

		// 🔥 NOVAS ROTAS PARA ATIVAÇÃO/DESATIVAÇÃO
		produtos.PATCH("/:id/ativar", h.Ativar)
		produtos.PATCH("/:id/desativar", h.Desativar)
		produtos.PATCH("/:id/toggle-status", h.AlternarStatus)

		// Rota específica para imagem
		produtos.POST("/:id/imagem", h.UploadImagemProduto)
	}
}
