package routes

import (
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

func RegistroRotasAuth(r *gin.Engine) {
	auth := r.Group("/auth")
	{
		auth.POST("/login", handlers.LoginHandler)
		auth.POST("/login-cozinha", handlers.LoginCozinhaHandler)
	}
}
