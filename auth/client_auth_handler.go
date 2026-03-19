// auth/client_auth_handler.go
package auth

import (
	"net/http"
	"time"

	"api_backend_go/models"
	"api_backend_go/services"

	"github.com/gin-gonic/gin"
)

type ClienteAuthHandler struct{}

func (h *ClienteAuthHandler) Login(c *gin.Context) {
	var req models.ClienteLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload inválido"})
		return
	}

	pool := services.GetPool()
	if pool == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db não disponível"})
		return
	}

	svc := &ClienteAuthService{Pool: pool}

	cliente, err := svc.FindByUsuario(req.Usuario)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuário ou senha inválidos"})
		return
	}

	// Verifica se está ativo
	if cliente.Ativo != "S" && cliente.Ativo != "1" && cliente.Ativo != "T" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuário inativo"})
		return
	}

	// Verifica se tem permissão de acesso ao app
	if cliente.AcessoApp != "S" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuário sem permissão de acesso"})
		return
	}

	if err := svc.ValidatePassword(cliente.Senha, req.Senha); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuário ou senha inválidos"})
		return
	}

	ttl := 24 * time.Hour

	token, err := GenerateClienteToken(
		cliente.CodCliente,
		cliente.Usuario,
		cliente.ParametroVerPreco,
		ttl,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.LoginResponse{Token: token})
}
