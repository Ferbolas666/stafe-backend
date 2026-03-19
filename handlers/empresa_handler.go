package handlers

import (
	"api_backend_go/models"
	"api_backend_go/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func CreateEmpresaHandler(c *gin.Context) {
	var empresa models.Empresa
	if err := c.ShouldBindJSON(&empresa); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.CreateEmpresa(empresa); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível criar a empresa"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Empresa criada com sucesso"})
}

func GetEmpresasHandler(c *gin.Context) {
	empresas, err := services.GetEmpresas()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível listar empresas"})
		return
	}

	c.JSON(http.StatusOK, empresas)
}

func UpdateEmpresaHandler(c *gin.Context) {
	var empresa models.Empresa
	if err := c.ShouldBindJSON(&empresa); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.UpdateEmpresa(empresa); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível atualizar a empresa"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Empresa atualizada com sucesso"})
}

func DeleteEmpresaHandler(c *gin.Context) {
	idParam := c.Param("id")
	codEmpresa, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	if err := services.DeleteEmpresa(codEmpresa); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível deletar a empresa"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Empresa deletada com sucesso"})
}
