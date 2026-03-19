package handlers

import (
	"api_backend_go/models"
	"api_backend_go/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ✅ REMOVE A ESTRUTURA COMPLEXA DE PERMISSÕES
// type FuncionarioRequest struct {
//     Funcionario models.Funcionario           `json:"funcionario"`
//     Permissoes  models.PermissoesFuncionario `json:"permissoes"`
// }

// ✅ Handler simplificado - Só recebe funcionário
func CriarFuncionarioHandler(c *gin.Context) {
	var funcionario models.Funcionario

	if err := c.BindJSON(&funcionario); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	err := services.CriarFuncionario(funcionario)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Funcionário cadastrado com sucesso!"})
}

// ✅ Handler mantém igual - Listar funcionários
func ListarFuncionariosHandler(c *gin.Context) {
	funcionarios, err := services.ListarFuncionarios()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": err.Error()})
		return
	}

	c.JSON(http.StatusOK, funcionarios)
}

// ✅ Handler mantém igual - Buscar funcionário
func BuscarFuncionarioHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	funcionario, err := services.BuscarFuncionario(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Funcionário não encontrado"})
		return
	}

	c.JSON(http.StatusOK, funcionario)
}

// ✅ Handler simplificado - Só recebe funcionário para atualizar
func AtualizarFuncionarioHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var funcionario models.Funcionario
	if err := c.BindJSON(&funcionario); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	err := services.AtualizarFuncionario(id, funcionario)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Funcionário atualizado com sucesso!"})
}

// ✅ Handler mantém igual - Deletar funcionário
func DeletarFuncionarioHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	err := services.DeletarFuncionario(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Funcionário removido!"})
}
