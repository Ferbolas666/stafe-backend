package routes

import (
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

func SMBRoutes(r *gin.Engine) {
	smb := r.Group("/smb")
	{
		smb.GET("/list", handlers.ListSMBFilesHandler)         // listagem de arquivos/pastas
		smb.POST("/create", handlers.CreateSMBFileHandler)     // criar arquivo com conteúdo texto
		smb.POST("/upload", handlers.UploadSMBFileHandler)     // upload de arquivo binário
		smb.GET("/download", handlers.DownloadSMBFileHandler)  // download forçado
		smb.HEAD("/download", handlers.DownloadSMBFileHandler) // download forçado (HEAD)
		smb.POST("/print-pedido", handlers.PrintPedidoHandler) // 🆕 nova rota para impressão com fila
	}
}
