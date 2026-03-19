// auth/middleware.go
package auth

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
)

func RequireAuthExcept(exactPaths ...string) gin.HandlerFunc {
    allowed := make(map[string]struct{}, len(exactPaths))
    for _, p := range exactPaths {
        allowed[p] = struct{}{}
    }

    return func(c *gin.Context) {
        // Libera rotas exatas (ex: /ping-db, /auth/login, /auth/logout etc.)
        if _, ok := allowed[c.Request.URL.Path]; ok {
            c.Next()
            return
        }

        authz := c.GetHeader("Authorization")
        if authz == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token ausente"})
            return
        }

        parts := strings.SplitN(authz, " ", 2)
        if len(parts) != 2 || strings.ToLower(strings.TrimSpace(parts[0])) != "bearer" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization inválido"})
            return
        }

        tokenStr := strings.TrimSpace(parts[1])
        if tokenStr == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token ausente"})
            return
        }

        claims, err := ParseToken(tokenStr)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido"})
            return
        }

        // ✅ NOVO: se estiver revogado, bloqueia mesmo com JWT válido
        revoked, err := IsTokenRevoked(tokenStr)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "erro ao validar sessão"})
            return
        }
        if revoked {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token revogado"})
            return
        }

		// ✅ Seta tipo no contexto — handlers podem checar quem é o usuário
		c.Set("auth.tipo", string(claims.Tipo))
        c.Set("auth.login", claims.Login)

		// Funcionário interno
		if claims.Tipo == TipoFuncionario {
			c.Set("auth.cod_funcionario", claims.CodFuncionario)
		}

		// Cliente da Santa Fé
		if claims.Tipo == TipoCliente {
			c.Set("auth.cod_cliente", claims.CodCliente)
		}

		c.Next()
	}
}

// RequireCliente é um middleware que garante que a rota só aceita tokens de cliente.
// Use nas rotas da área do cliente para bloquear funcionários de acessarem por engano.
func RequireCliente() gin.HandlerFunc {
	return func(c *gin.Context) {
		tipo, _ := c.Get("auth.tipo")
		if tipo != string(TipoCliente) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "acesso restrito a clientes"})
			return
		}
        c.Next()
    }
}