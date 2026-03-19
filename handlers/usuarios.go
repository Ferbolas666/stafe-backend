// handlers/usuarios.go
package handlers

import (
	"api_backend_go/models"
	"api_backend_go/services"
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
)

func CreateUsuarioHandler(c *gin.Context) {
    var usuario models.Usuario
    if err := c.ShouldBindJSON(&usuario); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
    codUsuario, err := services.CreateUsuario(usuario)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
    c.JSON(http.StatusOK, gin.H{"message": "Usuário criado com sucesso", "cod_usuario": codUsuario})
}

func GetUsuariosHandler(c *gin.Context) {
    usuarios, err := services.GetUsuarios()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
    c.JSON(http.StatusOK, usuarios)
}

func GetUsuarioByIDHandler(c *gin.Context) {
    codUsuario, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
    usuario, err := services.GetUsuarioByID(codUsuario)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Usuário não encontrado"})
		return
	}
    c.JSON(http.StatusOK, usuario)
}

func GetUsuariosByClienteHandler(c *gin.Context) {
    codCliente, err := strconv.Atoi(c.Param("cliente_id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "ID do cliente inválido"})
		return
	}
    usuarios, err := services.GetUsuariosByCliente(codCliente)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
    c.JSON(http.StatusOK, usuarios)
}

func UpdateUsuarioHandler(c *gin.Context) {
    var usuario models.Usuario
    if err := c.ShouldBindJSON(&usuario); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
    if err := services.UpdateUsuario(usuario); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
    c.JSON(http.StatusOK, gin.H{"message": "Usuário atualizado com sucesso"})
}

func DeleteUsuarioHandler(c *gin.Context) {
    codUsuario, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
    if err := services.DeleteUsuario(codUsuario); err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": "Usuário deletado com sucesso"})
}

func AtivarUsuarioHandler(c *gin.Context) {
    codUsuario, err := strconv.Atoi(c.Param("id"))
	if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
    if err := services.AtivarUsuario(codUsuario); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
    c.JSON(http.StatusOK, gin.H{"message": "Usuário ativado com sucesso"})
}

func DesativarUsuarioHandler(c *gin.Context) {
	codUsuario, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
    if err := services.DesativarUsuario(codUsuario); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
    c.JSON(http.StatusOK, gin.H{"message": "Usuário desativado com sucesso"})
}

func ToggleStatusUsuarioHandler(c *gin.Context) {
    codUsuario, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
    novoStatus, err := services.ToggleStatusUsuario(codUsuario)
    if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
    statusTexto := "ativado"
    if novoStatus == "N" {
        statusTexto = "desativado"
    }
    c.JSON(http.StatusOK, gin.H{"message": "Status alterado", "ativo": novoStatus, "status": statusTexto})
}

func CheckUsuarioStatusHandler(c *gin.Context) {
    codUsuario, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
        return
    }
    ativo, err := services.IsUsuarioAtivo(codUsuario)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"cod_usuario": codUsuario, "ativo": ativo})
}