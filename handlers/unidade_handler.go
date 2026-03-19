// handlers/unidade_handler.go
package handlers

import (
	"api_backend_go/models"
	"api_backend_go/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UnidadeHandler struct {
	Service *services.UnidadeService
}

func NewUnidadeHandler(service *services.UnidadeService) *UnidadeHandler {
	return &UnidadeHandler{Service: service}
}

// GET /unidades
func (h *UnidadeHandler) GetAll(c *gin.Context) {
	unidades, err := h.Service.GetAllUnidades(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": err.Error()})
		return
	}
	c.JSON(http.StatusOK, unidades)
}

// GET /unidades/:id
func (h *UnidadeHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "ID inválido"})
		return
	}

	unidade, err := h.Service.GetUnidadeByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})
		return
	}

	c.JSON(http.StatusOK, unidade)
}

// POST /unidades
func (h *UnidadeHandler) Create(c *gin.Context) {
	var u models.Unidade

	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido"})
		return
	}

	if err := h.Service.CreateUnidade(c.Request.Context(), &u); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, u)
}

// PUT /unidades/:id
func (h *UnidadeHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "ID inválido"})
		return
	}

	var u models.Unidade
	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido"})
		return
	}

	u.CodUnidade = id

	if err := h.Service.UpdateUnidade(c.Request.Context(), &u); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Unidade atualizada com sucesso"})
}

// DELETE /unidades/:id
func (h *UnidadeHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "ID inválido"})
		return
	}

	if err := h.Service.DeleteUnidade(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Unidade removida com sucesso"})
}
