package auth

import "github.com/gin-gonic/gin"

func RegisterAuthRoutes(r *gin.Engine) {
	g := r.Group("/auth")
	{
		g.POST("/login", (&AuthHandler{}).Login)
		g.POST("/logout", (&LogoutHandler{}).Logout)

		// Rotas do cliente
		g.POST("/client/login", (&ClienteAuthHandler{}).Login)
		g.POST("/client/logout", (&ClienteLogoutHandler{}).Logout)
	}
}
