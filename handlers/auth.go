package handlers

import (
	"api_backend_go/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	Usuario string `json:"usuario" binding:"required"`
	Senha   string `json:"senha" binding:"required"`
}

func LoginHandler(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "usuario e senha são obrigatórios",
		})
		return
	}

	// Chama o serviço de login
	usuario, err := services.LoginSistema(
		c.Request.Context(),
		req.Usuario,
		req.Senha,
	)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	// Retorna sucesso
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"usuario": usuario,
	})
}

// NOVO HANDLER PARA LOGIN DA COZINHA
type LoginCozinhaRequest struct {
	Login string `json:"login" binding:"required"`
	Senha string `json:"senha" binding:"required"`
}

func LoginCozinhaHandler(c *gin.Context) {
	var req LoginCozinhaRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "login e senha são obrigatórios",
		})
		return
	}

	// Chama o serviço de login da cozinha
	funcionario, err := services.LoginCozinha(
		c.Request.Context(),
		req.Login,
		req.Senha,
	)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	// Retorna sucesso
	c.JSON(http.StatusOK, gin.H{
		"status":      "ok",
		"funcionario": funcionario,
	})
}
