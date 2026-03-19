package handlers

import (
	"api_backend_go/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ExecRequest struct {
	Query  string        `json:"query"`
	Params []interface{} `json:"params"`
}

func ExecCommand(c *gin.Context) {
	var req ExecRequest

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido"})
		return
	}

	_, err := services.PostgresPool.Exec(c, req.Query, req.Params...)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
