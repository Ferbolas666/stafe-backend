// handlers/produtos.go
package handlers

import (
	"api_backend_go/models"
	"api_backend_go/services"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type ProdutoHandler struct {
	Service *services.ProdutoService
}

func NewProdutoHandler(service *services.ProdutoService) *ProdutoHandler {
	return &ProdutoHandler{Service: service}
}

// validarImagemBytes valida formato (magic bytes) e tamanho da imagem já decodificada.
func validarImagemBytes(imgBytes []byte) (int, string) {
	if len(imgBytes) < 4 {
		return http.StatusBadRequest, "Imagem inválida"
	}

	isJPEG := imgBytes[0] == 0xFF && imgBytes[1] == 0xD8
	isPNG := imgBytes[0] == 0x89 && imgBytes[1] == 0x50 && imgBytes[2] == 0x4E && imgBytes[3] == 0x47
	isWebP := len(imgBytes) >= 12 && string(imgBytes[0:4]) == "RIFF" && string(imgBytes[8:12]) == "WEBP"

	if !isJPEG && !isPNG && !isWebP {
		return http.StatusBadRequest, "Formato não suportado. Use JPEG, PNG ou WebP."
	}

	if len(imgBytes) > 3145728 {
		return http.StatusBadRequest, "Thumbnail muito grande. Máximo 3MB. Tamanho atual: " +
			strconv.Itoa(len(imgBytes)/1024) + "KB"
	}

	return 0, ""
}

// decodificarImagemBase64 remove o prefixo data URL se existir e decodifica o base64.
func decodificarImagemBase64(imgStr string) ([]byte, error) {
	if idx := strings.Index(imgStr, ";base64,"); idx != -1 {
		imgStr = imgStr[idx+8:]
	}
	return base64.StdEncoding.DecodeString(imgStr)
}

func (h *ProdutoHandler) GetAll(c *gin.Context) {
	produtos, err := h.Service.GetAllProdutos(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, produtos)
}

func (h *ProdutoHandler) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	produto, err := h.Service.GetProdutoByID(c, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, produto)
}

func (h *ProdutoHandler) Create(c *gin.Context) {
	var req struct {
		Descricao        string   `json:"descricao" binding:"required"`
		CodGrupo         *int     `json:"cod_grupo,omitempty"`
		CodUnidade       *int     `json:"cod_unidade,omitempty"`
		Preco            *float64 `json:"preco,omitempty"`
		Alterado         *int     `json:"alterado,omitempty"`
		Ativo            int      `json:"ativo"`
		ImagemThumbBytea *string  `json:"imagem_thumb_bytea,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p := models.Produto{
		Descricao:  req.Descricao,
		CodGrupo:   req.CodGrupo,
		CodUnidade: req.CodUnidade,
		Preco:      req.Preco,
		Alterado:   req.Alterado,
		Ativo:      req.Ativo,
	}

	if p.Ativo == 0 {
		p.Ativo = 1
	}

	if req.ImagemThumbBytea != nil && *req.ImagemThumbBytea != "" {
		imgBytes, err := decodificarImagemBase64(*req.ImagemThumbBytea)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Imagem em formato inválido"})
		return
	}
		if status, msg := validarImagemBytes(imgBytes); status != 0 {
			c.JSON(status, gin.H{"error": msg})
			return
		}
		p.ImagemThumbBytea = imgBytes
	}

	if err := h.Service.CreateProduto(c, &p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *ProdutoHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		Descricao        string   `json:"descricao" binding:"required"`
		CodGrupo         *int     `json:"cod_grupo,omitempty"`
		CodUnidade       *int     `json:"cod_unidade,omitempty"`
		Preco            *float64 `json:"preco,omitempty"`
		Alterado         *int     `json:"alterado,omitempty"`
		Ativo            int      `json:"ativo"`
		ImagemThumbBytea *string  `json:"imagem_thumb_bytea,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p := models.Produto{
		CodProduto: id,
		Descricao:  req.Descricao,
		CodGrupo:   req.CodGrupo,
		CodUnidade: req.CodUnidade,
		Preco:      req.Preco,
		Alterado:   req.Alterado,
		Ativo:      req.Ativo,
	}

	if req.ImagemThumbBytea != nil && *req.ImagemThumbBytea != "" {
		imgBytes, err := decodificarImagemBase64(*req.ImagemThumbBytea)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Imagem em formato inválido"})
			return
		}
		if status, msg := validarImagemBytes(imgBytes); status != 0 {
			c.JSON(status, gin.H{"error": msg})
		return
		}
		p.ImagemThumbBytea = imgBytes
	}

	if err := h.Service.UpdateProduto(c, &p); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *ProdutoHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.Service.DeleteProduto(c, id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "produto deletado"})
}

// 🔥 NOVO: Ativar produto
func (h *ProdutoHandler) Ativar(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.Service.AtivarProduto(c, id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "produto ativado", "id": id, "ativo": 1})
}

// 🔥 NOVO: Desativar produto
func (h *ProdutoHandler) Desativar(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.Service.DesativarProduto(c, id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "produto desativado", "id": id, "ativo": 0})
}

// 🔥 NOVO: Alternar status do produto (toggle)
func (h *ProdutoHandler) AlternarStatus(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.Service.AlternarStatusProduto(c, id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// Busca o produto atualizado para retornar o novo status
	produto, err := h.Service.GetProdutoByID(c, id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "status alternado", "id": id})
		return
	}

	// CORREÇÃO: Go não tem operador ternário!
	novoStatus := "inativo"
	if produto.Ativo == 1 {
		novoStatus = "ativo"
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "status alternado",
		"id":          id,
		"ativo":       produto.Ativo,
		"novo_status": novoStatus,
	})
}

// UploadImagemProdutoHandler - Rota específica só para imagem
func (h *ProdutoHandler) UploadImagemProduto(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var request struct {
		ImagemBase64 string `json:"imagem_base64" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	imgBytes, err := decodificarImagemBase64(request.ImagemBase64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Formato de imagem inválido"})
		return
	}

	if status, msg := validarImagemBytes(imgBytes); status != 0 {
		c.JSON(status, gin.H{"error": msg})
		return
	}

	if err := h.Service.UpdateImagemProduto(c, id, imgBytes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Imagem atualizada com sucesso"})
}
