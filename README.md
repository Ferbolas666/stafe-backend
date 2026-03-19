# stafe-backend-api

Backend API do sistema Appetite (Santa Fé Refeições) escrita em Go, consumida pelo frontend web e pelo aplicativo mobile.

**Créditos:** Desenvolvido pela Versatil Informatica — @Ferbolas666

**Descrição**: Esta API fornece os endpoints necessários para gerenciar empresas, cidades, clientes, produtos, unidades, cardápio, vendas, disponibilidade e autenticação do sistema Appetite.

**Principais Tecnologias**
- Go (Golang)
- PostgreSQL

**Estrutura do Projeto**
- `handlers/` - handlers HTTP que processam requests e responses
- `models/` - definições das estruturas de dados (models)
- `routes/` - definição das rotas e agrupamento de endpoints
- `services/` - lógica de negócio e integração com o banco (inclui `postgres.go`)
- `main.go` - ponto de entrada da aplicação

**Pré-requisitos**
- Go 1.18+ (ou a versão usada no projeto)
- PostgreSQL

**Variáveis de ambiente (exemplo)**
- `DATABASE_URL` - string de conexão com o PostgreSQL
- `PORT` - porta onde a API vai rodar (padrão: 8080)
- `JWT_SECRET` - secret para geração/validação de tokens JWT

Exemplo de `DATABASE_URL`:

postgres://user:password@localhost:5432/dbname?sslmode=disable

**Instalação & Execução**
1. Baixe as dependências:

```bash
go mod download
```

2. Ajuste as variáveis de ambiente (ex.: export DATABASE_URL=...)

3. Execute a aplicação em modo desenvolvimento:

```bash
go run main.go
```

ou buildar e executar:

```bash
go build -o stafe-backend-api ./
./stafe-backend-api
```

**Banco de Dados**
- Este projeto usa PostgreSQL. Garanta que o banco esteja criado e que a string de conexão esteja correta em `DATABASE_URL`.
- Se houver migrations (não incluídas neste repositório), rode-as antes de iniciar a API.

**Rotas principais**
- As rotas estão organizadas em `routes/`. Exemplos de recursos: `auth`, `clientes`, `produtos`, `vendas`, `unidade`, `cidade`, `empresa`, `cardapio`, `disponibilidade`.

**Testes**
- Se existirem testes no projeto, rode `go test ./...` para executá-los.

**Contribuição**
- Abra uma issue ou envie um pull request com melhorias.
- Mantenha o padrão de código existente e adicione testes para funcionalidades novas.

**Licença**
- Informe a licença do projeto aqui (ex.: MIT) ou adicione um arquivo `LICENSE`.

**Contato / Autor**
- Projeto criado pela Versatil Informatica · Desenvolvedor: @Ferbolas666
