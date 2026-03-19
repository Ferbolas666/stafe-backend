// auth/auth_handler.go
package auth

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"api_backend_go/models"
	"api_backend_go/services"
)

type AuthHandler struct{}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload inválido"})
		return
	}

	// Usa o mesmo pool que já existe hoje (sem mexer no services/postgres.go)
	pool := services.GetPool()
	if pool == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db não disponível"})
		return
	}

	svc := &AuthService{Pool: pool}

	f, err := svc.FindByLogin(req.Login)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuário ou senha inválidos"})
		return
	}

	// Ajuste aqui conforme seu padrão de ativo (S/N, 1/0 etc.)
	if f.Ativo != "S" && f.Ativo != "1" && f.Ativo != "T" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuário inativo"})
		return
	}

	if err := svc.ValidatePassword(f.Senha, req.Senha); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuário ou senha inválidos"})
		return
	}

	ttl := 24 * time.Hour
	token, err := GenerateToken(f.CodFuncionario, f.Login, ttl)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.LoginResponse{Token: token})
}
