package handlers

import (
	"context"
	"io"
	"log"
	"net/http"
	"path"
	"time"

	"api_backend_go/services"

	"github.com/gin-gonic/gin"
	"golang.org/x/text/encoding/charmap"
)

var smbConfig services.SMBConfig

// InitSMBConfig deve ser chamada no main para passar a configuração do SMB
func InitSMBConfig(config services.SMBConfig) {
	smbConfig = config
}

// ListSMBFilesHandler lista arquivos/pastas em um diretório do SMB
func ListSMBFilesHandler(c *gin.Context) {
	folder := c.Query("folder")
	if folder == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "parâmetro 'folder' obrigatório"})
		return
	}

	files, err := services.ListFiles(smbConfig, folder)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"files": files})
}

// CreateSMBFileHandler cria ou sobrescreve um arquivo no SMB com o conteúdo fornecido
func CreateSMBFileHandler(c *gin.Context) {
	var body struct {
		Path    string `json:"path" binding:"required"`
		Content string `json:"content"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "path obrigatório"})
		return
	}

	encoder := charmap.Windows1252.NewEncoder()
	cp1252Bytes, err := encoder.Bytes([]byte(body.Content))
	if err != nil {
		log.Printf("Erro ao converter para CP1252: %v, usando UTF-8", err)
		cp1252Bytes = []byte(body.Content)
	}

	err = services.WriteFile(smbConfig, body.Path, cp1252Bytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok", "path": body.Path})
}

// UploadSMBFileHandler faz upload de um arquivo via multipart/form-data para o SMB
func UploadSMBFileHandler(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "arquivo não enviado"})
		return
	}

	remotePath := c.PostForm("path")
	if remotePath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "path obrigatório"})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer src.Close()

	data, err := io.ReadAll(src)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err = services.WriteFile(smbConfig, remotePath, data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok", "path": remotePath})
}

// DownloadSMBFileHandler força o download de um arquivo do SMB
func DownloadSMBFileHandler(c *gin.Context) {
	remotePath := c.Query("path")
	if remotePath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "path obrigatório"})
		return
	}

	data, err := services.ReadFile(smbConfig, remotePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	filename := path.Base(remotePath)
	c.Header("Content-Disposition", "attachment; filename=\""+filename+"\"")
	c.Data(http.StatusOK, "application/octet-stream", data)
}

// ================== HANDLER DE IMPRESSÃO COM FILA ==================
// PrintPedidoHandler processa a impressão de um pedido com validação de grupo e horário
func PrintPedidoHandler(c *gin.Context) {
	var req struct {
		CodProduto int    `json:"cod_produto" binding:"required"`
		Conteudo   string `json:"conteudo"` // conteúdo opcional (se não enviado, gera padrão)
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido: " + err.Error()})
		return
	}

	// 1. Consulta o grupo do produto no banco de dados
	var codGrupo int
	err := services.PostgresPool.QueryRow(context.Background(),
		"SELECT cod_grupo FROM produtos WHERE cod_produto = $1", req.CodProduto).Scan(&codGrupo)
	if err != nil {
		log.Printf("Erro ao buscar grupo do produto %d: %v", req.CodProduto, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "produto não encontrado ou erro no banco"})
		return
	}

	// 2. Gera o conteúdo do arquivo (se não enviado, cria um padrão)
	conteudo := req.Conteudo
	if conteudo == "" {
		conteudo = "PEDIDO DE IMPRESSÃO\n" +
			"Código do produto: " + string(rune(req.CodProduto)) + "\n" +
			"Data/hora: " + time.Now().Format("02/01/2006 15:04:05")
	}

	// 3. Define o caminho base no SMB (será usado se for impressão imediata)
	nomeArquivo := "pedido_" + time.Now().Format("20060102150405") + ".txt"
	remotePath := "conv/" + nomeArquivo

	// 4. Lógica de grupo e horário
	horaAtual := time.Now()
	// Define o horário limite como hoje às 17h no fuso local do servidor
	horaLimite := time.Date(horaAtual.Year(), horaAtual.Month(), horaAtual.Day(), 17, 0, 0, 0, horaAtual.Location())

	// Se for grupo 3 e ainda não passou das 17h, agenda
	if codGrupo == 3 && horaAtual.Before(horaLimite) {
		// Insere na fila para impressão às 17h
		_, err := services.PostgresPool.Exec(context.Background(),
			`INSERT INTO fila_impressao (cod_produto, conteudo, caminho_arquivo, horario_agendado)
			 VALUES ($1, $2, $3, $4)`,
			req.CodProduto, conteudo, remotePath, horaLimite)
		if err != nil {
			log.Printf("Erro ao inserir na fila de impressão: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao agendar impressão"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  "agendado",
			"message": "Impressão agendada para as 17h",
			"grupo":   codGrupo,
			"arquivo": remotePath,
		})
		return
	}

	// Caso contrário (grupo diferente de 3, ou grupo 3 após 17h), imprime imediatamente
	encoder := charmap.Windows1252.NewEncoder()
	cp1252Bytes, err := encoder.Bytes([]byte(conteudo))
	if err != nil {
		log.Printf("Erro na conversão CP1252 (usando UTF-8): %v", err)
		cp1252Bytes = []byte(conteudo)
	}

	err = services.WriteFile(smbConfig, remotePath, cp1252Bytes)
	if err != nil {
		log.Printf("Erro ao salvar arquivo SMB: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao salvar arquivo: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "ok",
		"path":     remotePath,
		"grupo":    codGrupo,
		"mensagem": "Impresso imediatamente",
	})
}
