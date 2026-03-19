package handlers

import (
	"api_backend_go/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AtualizarStatusHandler(c *gin.Context) {
	linhas, err := services.AtualizarPedidosParaProducao()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Erro ao atualizar status: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Atualização concluída",
		"linhas":  linhas,
	})
}
