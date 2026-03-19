package routes

import (
	"api_backend_go/handlers"

	"github.com/gin-gonic/gin"
)

func ExecRoutes(r *gin.RouterGroup) {
	r.POST("/exec", handlers.ExecCommand)
}
