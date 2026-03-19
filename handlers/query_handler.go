package handlers

import (
	"net/http"

	"api_backend_go/services"

	"github.com/gin-gonic/gin"
)

type QueryRequest struct {
	Query  string        `json:"query"`
	Params []interface{} `json:"params"`
}

func ExecQuery(c *gin.Context) {
	var req QueryRequest

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido"})
		return
	}

	if req.Query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "query é obrigatória"})
		return
	}

	rows, err := services.PostgresPool.Query(c, req.Query, req.Params...)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	defer rows.Close()

	result := []map[string]interface{}{}
	fields := rows.FieldDescriptions()

	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"erro": err.Error()})
			return
		}

		rowMap := map[string]interface{}{}
		for i, col := range fields {
			rowMap[string(col.Name)] = values[i]
		}

		result = append(result, rowMap)
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"data":   result,
	})
}
