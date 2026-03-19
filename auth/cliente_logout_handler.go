package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"api_backend_go/services"
)

type ClienteLogoutHandler struct{}

func (h *ClienteLogoutHandler) Logout(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "token não fornecido"})
		return
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "formato de token inválido"})
		return
	}

	tokenString := parts[1]

	// Parse do token pra pegar o expiresAt
	claims, err := ParseToken(tokenString)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "token inválido"})
		return
	}

	pool := services.GetPool()
	if pool == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db não disponível"})
		return
	}

	repo := NewClienteTokenRevokedRepo(pool)
	if err := repo.RevokeToken(tokenString, claims.ExpiresAt.Time); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao fazer logout"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "logout realizado com sucesso"})
}
