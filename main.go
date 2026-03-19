// main.go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
	"golang.org/x/text/encoding/charmap"

	"api_backend_go/auth"
	"api_backend_go/handlers"
	"api_backend_go/routes"
	"api_backend_go/services"
)

// Variável global para a configuração SMB (será usada pelos handlers)
var smbConfig services.SMBConfig

func main() {
	log.Println("Iniciando API...")

	// Respeita GIN_MODE via ENV (release/debug/test)
	if mode := strings.TrimSpace(os.Getenv("GIN_MODE")); mode != "" {
		gin.SetMode(mode)
	}

	// AVISO cedo se JWT_SECRET não estiver configurado
	if strings.TrimSpace(os.Getenv("JWT_SECRET")) == "" {
		log.Println("⚠️  AVISO: JWT_SECRET não configurado (login vai falhar até configurar).")
	}

	// Conecta ao banco de dados
	if err := services.ConnectPostgres(); err != nil {
		log.Fatal("Erro ao conectar no Postgres:", err)
	}

	// ------------------- CONFIGURAÇÃO FIXA DO SMB -------------------
	smbConfig = services.SMBConfig{
		Host:     "103.199.185.125",
		Port:     "445",
		User:     "api_samba",
		Password: "senha4253",
		Domain:   "WORKGROUP",
		Share:    "arquivos-kipao",
	}

	handlers.InitSMBConfig(smbConfig)
	log.Printf("📁 Configuração SMB carregada para host: %s, share: %s", smbConfig.Host, smbConfig.Share)
	// ----------------------------------------------------------------

	// ------------------- CRON JOBS -------------------
	tzName := strings.TrimSpace(os.Getenv("TZ"))
	if tzName == "" {
		tzName = "UTC"
	}

	loc, err := time.LoadLocation(tzName)
	if err != nil {
		log.Printf("⚠️  TZ inválido (%s). Usando UTC. Erro: %v", tzName, err)
		loc = time.UTC
	}

	c := cron.New(cron.WithLocation(loc))

	// Job 1: Atualização de status — todos os dias às 05:00
	_, err = c.AddFunc("0 5 * * *", func() {
		log.Printf("⏰ Executando job de atualização de status (05:00 %s)...", tzName)
		linhas, err := services.AtualizarPedidosParaProducao()
		if err != nil {
			log.Printf("❌ Erro no job automático: %v", err)
			return
		}
		log.Printf("✅ Job concluído. %d pedidos atualizados.", linhas)
	})
	if err != nil {
		log.Fatal("Erro ao agendar job AtualizarPedidosParaProducao:", err)
	}

	// Job 2: Limpeza de tokens revogados expirados — diário às 05:10
	_, err = c.AddFunc("10 5 * * *", func() {
		log.Printf("🧹 Limpando auth_token_revoked expirados (05:10 %s)...", tzName)

		if services.PostgresPool == nil {
			log.Println("❌ PostgresPool não disponível (cleanup tokens)")
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		cmdTag, err := services.PostgresPool.Exec(ctx, `
			DELETE FROM public.auth_token_revoked
			WHERE expires_at <= now()
		`)
		if err != nil {
			log.Printf("❌ Erro limpando tokens revogados: %v", err)
			return
		}

		log.Printf("✅ Cleanup tokens revogados: %d removidos.", cmdTag.RowsAffected())
	})
	if err != nil {
		log.Fatal("Erro ao agendar job cleanup auth_token_revoked:", err)
	}

	// Job 3: Processamento da fila de impressão – TODOS OS DIAS ÀS 14:00 (horário local)
	_, err = c.AddFunc("0 14 * * *", func() {
		log.Println("🖨️ Executando job de impressão agendada (14:00)...")

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		rows, err := services.PostgresPool.Query(ctx,
			`SELECT id, conteudo, caminho_arquivo
			 FROM fila_impressao
			 WHERE horario_agendado <= now()
			   AND processado = false`)
		if err != nil {
			log.Printf("❌ Erro ao consultar fila de impressão: %v", err)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var id int
			var conteudo, caminhoArquivo string
			if err := rows.Scan(&id, &conteudo, &caminhoArquivo); err != nil {
				log.Printf("❌ Erro ao ler registro da fila: %v", err)
				continue
			}

			encoder := charmap.Windows1252.NewEncoder()
			cp1252Bytes, err := encoder.Bytes([]byte(conteudo))
			if err != nil {
				log.Printf("⚠️ Erro conversão CP1252 (ID %d): %v, usando UTF-8", id, err)
				cp1252Bytes = []byte(conteudo)
			}

			if err := services.WriteFile(smbConfig, caminhoArquivo, cp1252Bytes); err != nil {
				log.Printf("❌ Erro ao escrever arquivo SMB para ID %d: %v", id, err)
				continue
			}

			_, err = services.PostgresPool.Exec(ctx,
				`UPDATE fila_impressao SET processado = true, processado_em = now() WHERE id = $1`, id)
			if err != nil {
				log.Printf("❌ Erro ao marcar ID %d como processado: %v", id, err)
			} else {
				log.Printf("✅ Impressão processada: ID %d, arquivo %s", id, caminhoArquivo)
			}
		}
	})
	if err != nil {
		log.Fatal("Erro ao agendar job fila_impressao:", err)
	}

	c.Start()
	log.Printf("🕒 Cron jobs ativos com timezone %s (TZ=%s)", loc.String(), tzName)
	// -------------------------------------------------

	// Configuração do Gin
	r := gin.Default()

	trusted := parseTrustedProxies(os.Getenv("TRUSTED_PROXIES"))
	if err := r.SetTrustedProxies(trusted); err != nil {
		log.Fatal("Erro SetTrustedProxies:", err)
	}
	log.Printf("✅ Trusted proxies: %v", trusted)

	// CORS
	corsAllowedOrigins := parseCSV(os.Getenv("CORS_ALLOWED_ORIGINS"))

	corsCfg := cors.Config{
		AllowMethods: []string{
			"GET", "POST", "PUT", "DELETE", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin", "Content-Type", "Authorization",
		},
		ExposeHeaders: []string{
			"Content-Length",
		},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}

	if len(corsAllowedOrigins) == 0 {
		corsCfg.AllowAllOrigins = true
	} else {
		corsCfg.AllowOrigins = corsAllowedOrigins
	}

	r.Use(cors.New(corsCfg))

	// Rotas públicas
	r.GET("/ping-db", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	auth.RegisterAuthRoutes(r)

	// Middleware de autenticação
	r.Use(auth.RequireAuthExcept(
		"/ping-db",
		"/auth/login",
		"/auth/logout",
	))

	// Rotas protegidas
	r.POST("/query", handlers.ExecQuery)
	r.POST("/exec", handlers.ExecCommand)

	// Demais rotas
	routes.ClientesRoutes(r)
	routes.RegistroRotasFuncionarios(r)
	routes.RegistroRotasProdutos(r)
	routes.RegisterCardapioRoutes(r)
	routes.RegistroRotasDisponibilidade(r)

	// ⚠️ REMOVER/COMENTAR ESTA LINHA POR ENQUANTO
	// routes.RegistroRotasAuth(r)

	routes.EmpresaRoutes(r)
	routes.CidadeRoutes(r)
	routes.CepRoutes(r)
	routes.RegisterVendaRoutes(r)
	routes.RegistroRotasGrupos(r)
	routes.RegistroRotasUnidades(r)
	routes.SMBRoutes(r) // Rotas SMB (já configuradas globalmente)
	routes.HistoricoRoutes(r)
	routes.RegistroRotasAtualizarStatus(r)
	routes.RegisterUsuarioRoutes(r)
	routes.RegistroRotasFuncionariosCliente(r)
	routes.RegisterLocaisEntregaRoutes(r)
	routes.RegistroRotasLocaisEntregaCliente(r)

	log.Println("Servidor rodando em: http://localhost:3000")
	if err := r.Run("0.0.0.0:3000"); err != nil {
		log.Fatal(err)
	}
}

func parseTrustedProxies(env string) []string {
	proxies := parseCSV(env)
	if len(proxies) > 0 {
		return proxies
	}
	// Default seguro p/ ambiente atrás de LB/rede privada
	return []string{
		"10.100.76.191",
	}
}

func parseCSV(env string) []string {
	env = strings.TrimSpace(env)
	if env == "" {
		return nil
	}
	parts := strings.Split(env, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		v := strings.TrimSpace(p)
		if v != "" {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
