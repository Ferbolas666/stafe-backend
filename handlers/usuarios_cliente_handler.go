package handlers

import (
	"api_backend_go/models"
	"api_backend_go/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func codClienteDoToken(c *gin.Context) (int, bool) {
	raw, exists := c.Get("auth.cod_cliente")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token de cliente inválido ou ausente"})
		return 0, false
	}
	cod, ok := raw.(int)
	if !ok || cod == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "cod_cliente inválido no token"})
		return 0, false
	}
	return cod, true
}

func ListarFuncionariosClienteHandler(c *gin.Context) {
	codCliente, ok := codClienteDoToken(c)
	if !ok {
		return
	}
	resp, err := services.ListarFuncionariosCliente(codCliente)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func CriarFuncionarioClienteHandler(c *gin.Context) {
	codCliente, ok := codClienteDoToken(c)
	if !ok {
		return
	}
	var req struct {
		Nome         string `json:"nome"`
		Login        string `json:"login"`
		Senha        string `json:"senha"`
		Ativo        string `json:"ativo"`
		Consumidor   string `json:"consumidor"`
		AcessoPortal string `json:"acesso_portal"`
		AcessoApp    string `json:"acesso_app"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload inválido: " + err.Error()})
		return
	}
	if req.Nome == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nome é obrigatório"})
		return
	}
	if req.Login == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "login é obrigatório"})
		return
	}
	if req.Senha == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "senha é obrigatória para novo usuário"})
		return
	}
	u := models.Usuario{
		Nome:       req.Nome,
		Usuario:    req.Login,
		Senha:      req.Senha,
		Ativo:      defaultFlag(req.Ativo, "S"),
		Consumidor: defaultFlag(req.Consumidor, "N"),
		AcessoWeb:  defaultFlag(req.AcessoPortal, "N"),
		AcessoApp:  defaultFlag(req.AcessoApp, "N"),
	}
	criado, err := services.CriarFuncionarioCliente(codCliente, u)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, criado)
}

func AtualizarFuncionarioClienteHandler(c *gin.Context) {
	codCliente, ok := codClienteDoToken(c)
	if !ok {
		return
	}
	codUsuario, err := strconv.Atoi(c.Param("id"))
	if err != nil || codUsuario <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	var req struct {
		Nome         string `json:"nome"`
		Login        string `json:"login"`
		Senha        string `json:"senha"`
		Ativo        string `json:"ativo"`
		Consumidor   string `json:"consumidor"`
		AcessoPortal string `json:"acesso_portal"`
		AcessoApp    string `json:"acesso_app"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload inválido: " + err.Error()})
		return
	}
	u := models.Usuario{
		Nome:       req.Nome,
		Usuario:    req.Login,
		Senha:      req.Senha,
		Ativo:      defaultFlag(req.Ativo, "S"),
		Consumidor: defaultFlag(req.Consumidor, "N"),
		AcessoWeb:  defaultFlag(req.AcessoPortal, "N"),
		AcessoApp:  defaultFlag(req.AcessoApp, "N"),
	}
	atualizado, err := services.AtualizarFuncionarioCliente(codCliente, codUsuario, u)
	if err != nil {
		switch err.Error() {
		case "acesso negado":
			c.JSON(http.StatusForbidden, gin.H{"error": "acesso negado"})
		case "usuário não encontrado":
			c.JSON(http.StatusNotFound, gin.H{"error": "usuário não encontrado"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, atualizado)
}

func DesativarFuncionarioClienteHandler(c *gin.Context) {
	codCliente, ok := codClienteDoToken(c)
	if !ok {
		return
	}
	codUsuario, err := strconv.Atoi(c.Param("id"))
	if err != nil || codUsuario <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	if err := services.DesativarFuncionarioCliente(codCliente, codUsuario); err != nil {
		switch err.Error() {
		case "acesso negado":
			c.JSON(http.StatusForbidden, gin.H{"error": "acesso negado"})
		case "usuário não encontrado":
			c.JSON(http.StatusNotFound, gin.H{"error": "usuário não encontrado"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "usuário desativado com sucesso"})
}

func defaultFlag(val, fallback string) string {
	if val == "S" || val == "N" {
		return val
	}
	return fallback
}
