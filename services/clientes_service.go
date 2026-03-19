// services/clientes_service.go
package services

import (
	"api_backend_go/models"
	"context"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
)

// nullStr converte string vazia para nil (útil para colunas NULL no banco)
func nullStr(s *string) interface{} {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}

// ─── SELECT base (sem senha — expõe tem_senha como bool) ──────────────────────
const selectClienteFields = `
	SELECT
		cod_cliente, nome, cpf_cnpj, telefone, email,
		endereco, numero, bairro, cod_cidade,
		alterado, ativo, usuario,
		CASE WHEN senha IS NOT NULL AND senha != '' THEN true ELSE false END AS tem_senha,
		parametro_verpreco,
		celular_cliente_1, celular_cliente_2, celular_cliente_3,
		celular_cliente_4, celular_cliente_5
	FROM clientes`

func scanCliente(row interface {
	Scan(dest ...interface{}) error
}) (models.Cliente, error) {
	var c models.Cliente
	err := row.Scan(
		&c.CodCliente, &c.Nome, &c.CPF_CNPJ, &c.Telefone, &c.Email,
		&c.Endereco, &c.Numero, &c.Bairro, &c.CodCidade,
		&c.Alterado, &c.Ativo, &c.Usuario,
		&c.TemSenha,
		&c.ParametroVerpreco,
		&c.CelularCliente1, &c.CelularCliente2, &c.CelularCliente3,
		&c.CelularCliente4, &c.CelularCliente5,
	)
	return c, err
}

// ─── CREATE ───────────────────────────────────────────────────────────────────
func CreateClienteComCobranca(c models.Cliente, cobranca models.ClienteCobranca) (int, error) {
	ctx := context.Background()

	// validação mínima
	if c.Usuario == "" || c.Senha == "" {
		return 0, fmt.Errorf("usuario e senha são obrigatórios")
	}

	// 🔍 Verifica se o usuário já existe
	var exists bool
	err := PostgresPool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM clientes WHERE usuario = $1)`, c.Usuario,
	).Scan(&exists)
	if err != nil {
		return 0, fmt.Errorf("erro ao verificar usuário: %v", err)
	}
	if exists {
		return 0, fmt.Errorf("usuário '%s' já está em uso", c.Usuario)
	}

	// criptografar senha
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(c.Senha), bcrypt.DefaultCost)
	if err != nil {
		return 0, fmt.Errorf("erro ao criptografar senha: %v", err)
	}

	// inicia transação
	tx, err := PostgresPool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("erro ao iniciar transação: %v", err)
	}
	defer tx.Rollback(ctx)

	// 1️⃣ Inserir cliente
	var codCliente int
	err = tx.QueryRow(ctx, `
		INSERT INTO clientes
        (nome, cpf_cnpj, telefone, email, endereco, numero, bairro, cod_cidade,
		 alterado, ativo, usuario, senha, parametro_verpreco,
		 celular_cliente_1, celular_cliente_2, celular_cliente_3,
		 celular_cliente_4, celular_cliente_5)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)
        RETURNING cod_cliente`,
		c.Nome, c.CPF_CNPJ, c.Telefone, c.Email,
		c.Endereco, c.Numero, c.Bairro, c.CodCidade,
		c.Alterado, c.Ativo, c.Usuario, string(hashedPassword),
		nullStr(c.ParametroVerpreco),
		nullStr(c.CelularCliente1), nullStr(c.CelularCliente2), nullStr(c.CelularCliente3),
		nullStr(c.CelularCliente4), nullStr(c.CelularCliente5),
	).Scan(&codCliente)
	if err != nil {
		log.Println("Erro ao criar cliente:", err)
		return 0, fmt.Errorf("erro ao criar cliente: %v", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO clientes_cobranca
        (cod_cliente, descricao, cep, cod_cidade, numero, bairro, obs)
        VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		codCliente, cobranca.Descricao, cobranca.CEP,
		cobranca.CodCidade, cobranca.Numero, cobranca.Bairro, cobranca.Obs,
	)
	if err != nil {
		log.Println("Erro ao criar cliente_cobranca:", err)
		return 0, fmt.Errorf("erro ao criar cliente_cobranca: %v", err)
	}

	// 3️⃣ Commit
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("erro ao commitar transação: %v", err)
	}

	return codCliente, nil
}

// ─── UPDATE ───────────────────────────────────────────────────────────────────
func UpdateCliente(c models.Cliente) error {
	ctx := context.Background()

	// sem senha
	query := `
		UPDATE clientes
		SET nome=$1, cpf_cnpj=$2, telefone=$3, email=$4, endereco=$5,
		    numero=$6, bairro=$7, cod_cidade=$8, alterado=$9, ativo=$10, usuario=$11,
		    parametro_verpreco=$12,
		    celular_cliente_1=$13, celular_cliente_2=$14, celular_cliente_3=$15,
		    celular_cliente_4=$16, celular_cliente_5=$17
		WHERE cod_cliente=$18`

	params := []interface{}{
		c.Nome, c.CPF_CNPJ, c.Telefone, c.Email,
		c.Endereco, c.Numero, c.Bairro, c.CodCidade,
		c.Alterado, c.Ativo, c.Usuario,
		nullStr(c.ParametroVerpreco),
		nullStr(c.CelularCliente1), nullStr(c.CelularCliente2), nullStr(c.CelularCliente3),
		nullStr(c.CelularCliente4), nullStr(c.CelularCliente5),
		c.CodCliente,
	}

	if c.Senha != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(c.Senha), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("erro ao criptografar senha: %v", err)
		}
		query = `
			UPDATE clientes
			SET nome=$1, cpf_cnpj=$2, telefone=$3, email=$4, endereco=$5,
			    numero=$6, bairro=$7, cod_cidade=$8, alterado=$9, ativo=$10, usuario=$11,
			    parametro_verpreco=$12,
			    celular_cliente_1=$13, celular_cliente_2=$14, celular_cliente_3=$15,
			    celular_cliente_4=$16, celular_cliente_5=$17,
			    senha=$18
			WHERE cod_cliente=$19`
		params = append(params[:17], string(hashedPassword), c.CodCliente)
	}

	_, err := PostgresPool.Exec(ctx, query, params...)
	if err != nil {
		return fmt.Errorf("erro ao atualizar cliente: %v", err)
	}
	return nil
}

// ─── LISTAGENS ────────────────────────────────────────────────────────────────
func GetClientes() ([]models.Cliente, error) {
	ctx := context.Background()
	rows, err := PostgresPool.Query(ctx, selectClienteFields+` ORDER BY nome`)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar clientes: %v", err)
	}
	defer rows.Close()

	var clientes []models.Cliente
	for rows.Next() {
		c, err := scanCliente(rows)
		if err != nil {
			return nil, fmt.Errorf("erro ao scanear cliente: %v", err)
		}
		clientes = append(clientes, c)
	}
	return clientes, nil
}

// Busca clientes ativos
func GetClientesAtivos() ([]models.Cliente, error) {
	ctx := context.Background()
	rows, err := PostgresPool.Query(ctx, selectClienteFields+` WHERE ativo='1' ORDER BY nome`)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar clientes ativos: %v", err)
	}
	defer rows.Close()

	var clientes []models.Cliente
	for rows.Next() {
		c, err := scanCliente(rows)
		if err != nil {
			return nil, fmt.Errorf("erro ao scanear cliente: %v", err)
		}
		clientes = append(clientes, c)
	}
	return clientes, nil
}

// Busca clientes inativos
func GetClientesInativos() ([]models.Cliente, error) {
	ctx := context.Background()
	rows, err := PostgresPool.Query(ctx, selectClienteFields+` WHERE ativo='0' ORDER BY nome`)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar clientes inativos: %v", err)
	}
	defer rows.Close()

	var clientes []models.Cliente
	for rows.Next() {
		c, err := scanCliente(rows)
		if err != nil {
			return nil, fmt.Errorf("erro ao scanear cliente: %v", err)
		}
		clientes = append(clientes, c)
	}
	return clientes, nil
}

// Busca cliente por ID COM COBRANÇA (INCLUINDO CEP)
func GetClienteComCobrancaPorID(codCliente int) (models.Cliente, models.ClienteCobranca, error) {
	ctx := context.Background()

	var cliente models.Cliente
	var cobranca models.ClienteCobranca

	c, err := scanCliente(PostgresPool.QueryRow(ctx,
		selectClienteFields+` WHERE cod_cliente=$1`, codCliente,
	))
	if err != nil {
		return models.Cliente{}, models.ClienteCobranca{}, fmt.Errorf("erro ao buscar cliente: %v", err)
	}
	cliente = c

	// 2. Busca cobrança (COM CEP) - CORRIGIDO: cod_cliente_cobranca -> codigo
	err = PostgresPool.QueryRow(ctx, `
		SELECT codigo, descricao, cep, cod_cidade, numero, bairro, obs
		FROM clientes_cobranca 
		WHERE cod_cliente=$1
		LIMIT 1`, codCliente,
	).Scan(
		&cobranca.Codigo, &cobranca.Descricao, &cobranca.CEP,
		&cobranca.CodCidade, &cobranca.Numero, &cobranca.Bairro, &cobranca.Obs,
	)
	if err != nil {
		// Se não tiver cobrança, retorna vazio mas sem erro
		log.Printf("Cliente %d sem cobrança cadastrada: %v", codCliente, err)
	}

	return cliente, cobranca, nil
}

// ─── DELETE / ATIVAR / DESATIVAR / TOGGLE ─────────────────────────────────────
func DeleteCliente(codCliente int) error {
	ctx := context.Background()
	_, err := PostgresPool.Exec(ctx, `DELETE FROM clientes WHERE cod_cliente=$1`, codCliente)
	if err != nil {
		return fmt.Errorf("erro ao deletar cliente: %v", err)
	}
	return nil
}

func AtivarCliente(codCliente int) error {
	ctx := context.Background()
	_, err := PostgresPool.Exec(ctx, `UPDATE clientes SET ativo='1' WHERE cod_cliente=$1`, codCliente)
	return err
}

func DesativarCliente(codCliente int) error {
	ctx := context.Background()
	_, err := PostgresPool.Exec(ctx, `UPDATE clientes SET ativo='0' WHERE cod_cliente=$1`, codCliente)
	return err
}

func ToggleStatusCliente(codCliente int) (string, error) {
	ctx := context.Background()

	// Primeiro, busca o status atual
	var ativoAtual string
	err := PostgresPool.QueryRow(ctx,
		`SELECT ativo FROM clientes WHERE cod_cliente=$1`, codCliente,
	).Scan(&ativoAtual)
	if err != nil {
		return "", fmt.Errorf("erro ao buscar status do cliente: %v", err)
	}

	// Inverte o status
	novoStatus := "0"
	if ativoAtual == "0" {
		novoStatus = "1"
	}

	_, err = PostgresPool.Exec(ctx,
		`UPDATE clientes SET ativo=$1 WHERE cod_cliente=$2`, novoStatus, codCliente,
	)
	if err != nil {
		return "", fmt.Errorf("erro ao alterar status do cliente: %v", err)
	}
	return novoStatus, nil
}

// Verifica se um cliente está ativo
func IsClienteAtivo(codCliente int) (bool, error) {
	ctx := context.Background()
	var ativo string
	err := PostgresPool.QueryRow(ctx,
		`SELECT ativo FROM clientes WHERE cod_cliente=$1`, codCliente,
	).Scan(&ativo)
	if err != nil {
		return false, fmt.Errorf("erro ao verificar status: %v", err)
	}
	return ativo == "1", nil
}

// ─── COBRANÇA ─────────────────────────────────────────────────────────────────
func UpdateClienteCobranca(c models.ClienteCobranca) error {
	ctx := context.Background()
	_, err := PostgresPool.Exec(ctx, `
        UPDATE clientes_cobranca
        SET descricao=$1, cep=$2, cod_cidade=$3, numero=$4, bairro=$5, obs=$6
		WHERE codigo=$7 AND cod_cliente=$8`,
		c.Descricao, c.CEP, c.CodCidade, c.Numero, c.Bairro, c.Obs,
		c.Codigo, c.CodCliente,
	)
	if err != nil {
		return fmt.Errorf("erro ao atualizar cliente_cobranca: %v", err)
	}
	return nil
}