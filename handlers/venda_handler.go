// handlers/venda_handler.go
package handlers

import (
	"net/http"

	"api_backend_go/services"

	"github.com/gin-gonic/gin"
)

// GET /itens-venda
func GetTodosItensVendaHandler(c *gin.Context) {
	itens, err := services.GetTodosItensVenda()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"erro": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, itens)
}

func GetItensVendaClienteHandler(c *gin.Context) {
    codCliente, ok := codClienteDoToken(c)
    if !ok {
        return
    }
    itens, err := services.GetItensVendaByCliente(codCliente)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"erro": err.Error()})
        return
    }
    c.JSON(http.StatusOK, itens)
}