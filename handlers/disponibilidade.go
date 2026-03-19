package handlers

import (
	"api_backend_go/models"
	"api_backend_go/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type DisponibilidadeHandler struct {
	Service *services.DisponibilidadeService
}

func NewDisponibilidadeHandler(service *services.DisponibilidadeService) *DisponibilidadeHandler {
	return &DisponibilidadeHandler{Service: service}
}

// GET /disponibilidades
func (h *DisponibilidadeHandler) Listar(c *gin.Context) {
	lista, err := h.Service.GetAll(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": err.Error()})
		return
	}
	c.JSON(http.StatusOK, lista)
}

// POST /disponibilidades
func (h *DisponibilidadeHandler) Criar(c *gin.Context) {
	var d models.Disponibilidade

	if err := c.ShouldBindJSON(&d); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	if err := h.Service.Create(c, &d); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, d)
}

// DELETE /disponibilidades/:id
func (h *DisponibilidadeHandler) Deletar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "id inválido"})
		return
	}

	if err := h.Service.Delete(c, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
