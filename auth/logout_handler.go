// auth/logout_handler.go
package auth

import (
    "net/http"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
)

type LogoutHandler struct{}

func (h *LogoutHandler) Logout(c *gin.Context) {
    authz := c.GetHeader("Authorization")
    if authz == "" {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "token ausente"})
        return
    }

    parts := strings.SplitN(authz, " ", 2)
    if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization inválido"})
        return
    }

    tokenStr := strings.TrimSpace(parts[1])
    claims, err := ParseToken(tokenStr)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "token inválido"})
        return
    }

    expiresAt := time.Time{}
    if claims.ExpiresAt != nil {
        expiresAt = claims.ExpiresAt.Time
    }
    if expiresAt.IsZero() {
        // Se por algum motivo não tiver exp, revoga por 24h pra não ficar eterno
        expiresAt = time.Now().Add(24 * time.Hour)
    }

    if err := RevokeToken(tokenStr, expiresAt); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao revogar token"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"ok": true})
}