package handlers

import (
	"api_backend_go/models"
	"api_backend_go/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Listar todos os grupos
func ListarGruposHandler(c *gin.Context) {
	grupos, err := services.ListarGrupos()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, grupos)
}

// Buscar grupo por ID
func BuscarGrupoHandler(c *gin.Context) {
	cod := c.Query("cod_grupo")
	id, _ := strconv.Atoi(cod)
	if id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cod_grupo é obrigatório"})
		return
	}

	grupo, err := services.BuscarGrupo(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, grupo)
}

// Criar grupo (AGORA aceita imagem)
func CriarGrupoHandler(c *gin.Context) {
	var g models.Grupo
	if err := c.ShouldBindJSON(&g); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Valida tamanho da imagem (3MB = 3.145.728 bytes)
	if len(g.ImagemBytea) > 3145728 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Imagem muito grande. Máximo 3MB"})
		return
	}

	if err := services.CriarGrupo(g); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusCreated)
}

// Atualizar grupo (AGORA aceita imagem)
func AtualizarGrupoHandler(c *gin.Context) {
	var g models.Grupo
	if err := c.ShouldBindJSON(&g); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Valida tamanho da imagem
	if len(g.ImagemBytea) > 3145728 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Imagem muito grande. Máximo 3MB"})
		return
	}

	if err := services.AtualizarGrupo(g); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusOK)
}

// Deletar grupo (mantido igual)
func DeletarGrupoHandler(c *gin.Context) {
	cod := c.Query("cod_grupo")
	id, _ := strconv.Atoi(cod)
	if id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cod_grupo é obrigatório"})
		return
	}

	if err := services.DeletarGrupo(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusOK)
}
