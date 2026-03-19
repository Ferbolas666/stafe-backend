// handlers/locais_entrega_handler.go
package handlers

import (
	"net/http"
	"strconv"

	"api_backend_go/models"
	"api_backend_go/services"

	"github.com/gin-gonic/gin"
)

// ─── ÁREA INTERNA (funcionários) ─────────────────────────────────────────────

func ListarLocaisEntregaHandler(c *gin.Context) {
	codCliente, err := strconv.Atoi(c.Param("cliente_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cliente_id inválido"})
		return
	}

	locais, err := services.ListarLocaisEntrega(codCliente)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, locais)
}

func CriarLocalEntregaHandler(c *gin.Context) {
	codCliente, err := strconv.Atoi(c.Param("cliente_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cliente_id inválido"})
		return
	}

	var l models.LocalEntrega
	if err := c.ShouldBindJSON(&l); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload inválido: " + err.Error()})
		return
	}
	l.CodCliente = codCliente

	criado, err := services.CriarLocalEntrega(l)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, criado)
}

func AtualizarLocalEntregaHandler(c *gin.Context) {
	codCliente, err := strconv.Atoi(c.Param("cliente_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cliente_id inválido"})
		return
	}

	codigo, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	var l models.LocalEntrega
	if err := c.ShouldBindJSON(&l); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload inválido: " + err.Error()})
		return
	}
	l.CodCliente = codCliente
	l.Codigo = codigo

	if err := services.AtualizarLocalEntrega(l); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, l)
}

func DesativarLocalEntregaHandler(c *gin.Context) {
	codCliente, err := strconv.Atoi(c.Param("cliente_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cliente_id inválido"})
		return
	}

	codigo, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	if err := services.DesativarLocalEntrega(codCliente, codigo); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "local desativado com sucesso"})
}

// ─── ÁREA DO CLIENTE (portal) ─────────────────────────────────────────────────

func ListarLocaisEntregaClienteHandler(c *gin.Context) {
	codCliente, ok := codClienteDoToken(c)
	if !ok {
		return
	}

	resp, err := services.ListarLocaisEntregaCliente(codCliente)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func CriarLocalEntregaClienteHandler(c *gin.Context) {
	codCliente, ok := codClienteDoToken(c)
	if !ok {
		return
	}

	var req struct {
		Nome       string `json:"nome"`
		Cep        string `json:"cep"`
		Endereco   string `json:"endereco"`
		Numero     string `json:"numero"`
		Bairro     string `json:"bairro"`
		Uf         string `json:"uf"`
		CidadeNome string `json:"cidade_nome"`
		CodCidade  *int   `json:"cod_cidade"`
		Referencia string `json:"referencia"`
		Ativo      string `json:"ativo"`
		Padrao     string `json:"padrao"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload inválido: " + err.Error()})
		return
	}
	if req.Nome == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nome é obrigatório"})
		return
	}

	l := models.LocalEntrega{
		Descricao: req.Nome,
		Cep:       req.Cep,
		Endereco:  req.Endereco,
		Numero:    req.Numero,
		Bairro:    req.Bairro,
		Uf:        req.Uf,
		CodCidade: req.CodCidade,
		Obs:       req.Referencia,
		Ativo:     defaultFlag(req.Ativo, "S"),
		Padrao:    defaultFlag(req.Padrao, "N"),
	}

	resp, err := services.CriarLocalEntregaCliente(codCliente, l)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func AtualizarLocalEntregaClienteHandler(c *gin.Context) {
	codCliente, ok := codClienteDoToken(c)
	if !ok {
		return
	}

	codigo, err := strconv.Atoi(c.Param("id"))
	if err != nil || codigo <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	var req struct {
		Nome       string `json:"nome"`
		Cep        string `json:"cep"`
		Endereco   string `json:"endereco"`
		Numero     string `json:"numero"`
		Bairro     string `json:"bairro"`
		Uf         string `json:"uf"`
		CidadeNome string `json:"cidade_nome"`
		CodCidade  *int   `json:"cod_cidade"`
		Referencia string `json:"referencia"`
		Ativo      string `json:"ativo"`
		Padrao     string `json:"padrao"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload inválido: " + err.Error()})
		return
	}

	l := models.LocalEntrega{
		Descricao: req.Nome,
		Cep:       req.Cep,
		Endereco:  req.Endereco,
		Numero:    req.Numero,
		Bairro:    req.Bairro,
		Uf:        req.Uf,
		CodCidade: req.CodCidade,
		Obs:       req.Referencia,
		Ativo:     defaultFlag(req.Ativo, "S"),
		Padrao:    defaultFlag(req.Padrao, "N"),
	}

	resp, err := services.AtualizarLocalEntregaCliente(codCliente, codigo, l)
	if err != nil {
		switch err.Error() {
		case "acesso negado":
			c.JSON(http.StatusForbidden, gin.H{"error": "acesso negado"})
		case "local não encontrado":
			c.JSON(http.StatusNotFound, gin.H{"error": "local não encontrado"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, resp)
}

func DesativarLocalEntregaClienteHandler(c *gin.Context) {
	codCliente, ok := codClienteDoToken(c)
	if !ok {
		return
	}

	codigo, err := strconv.Atoi(c.Param("id"))
	if err != nil || codigo <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	if err := services.DesativarLocalEntregaCliente(codCliente, codigo); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "local desativado com sucesso"})
}