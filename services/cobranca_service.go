package services

import (
	"api_backend_go/models"
	"context"
	"fmt"
)

// CreateCobranca insere um novo local de entrega para um cliente
func CreateCobranca(c models.ClienteCobranca) (int, error) {
	ctx := context.Background()

	// Verifica se o cliente existe (opcional, mas recomendado)
	var exists bool
	err := PostgresPool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM clientes WHERE cod_cliente = $1)`, c.CodCliente).Scan(&exists)
	if err != nil {
		return 0, fmt.Errorf("erro ao verificar cliente: %v", err)
	}
	if !exists {
		return 0, fmt.Errorf("cliente %d não encontrado", c.CodCliente)
	}

	var codigo int
	err = PostgresPool.QueryRow(ctx, `
		INSERT INTO clientes_cobranca
			(cod_cliente, descricao, padrao, cod_cidade, numero, bairro, obs, cep)
		VALUES
			($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING codigo
	`,
		c.CodCliente, c.Descricao, c.Padrao, c.CodCidade,
		c.Numero, c.Bairro, c.Obs, c.CEP,
	).Scan(&codigo)
	if err != nil {
		return 0, fmt.Errorf("erro ao criar local de entrega: %v", err)
	}
	return codigo, nil
}

// GetCobrancaByID retorna um local de entrega pelo ID
func GetCobrancaByID(codigo int) (models.ClienteCobranca, error) {
	ctx := context.Background()
	var c models.ClienteCobranca

	err := PostgresPool.QueryRow(ctx, `
		SELECT codigo, cod_cliente, descricao, padrao, cod_cidade, numero, bairro, obs, cep
		FROM clientes_cobranca
		WHERE codigo = $1
	`, codigo).Scan(
		&c.Codigo, &c.CodCliente, &c.Descricao, &c.Padrao,
		&c.CodCidade, &c.Numero, &c.Bairro, &c.Obs, &c.CEP,
	)
	if err != nil {
		return models.ClienteCobranca{}, fmt.Errorf("erro ao buscar local de entrega: %v", err)
	}
	return c, nil
}

// GetCobrancasByCliente retorna todos os locais de entrega de um cliente
func GetCobrancasByCliente(codCliente int) ([]models.ClienteCobranca, error) {
	ctx := context.Background()

	rows, err := PostgresPool.Query(ctx, `
		SELECT codigo, cod_cliente, descricao, padrao, cod_cidade, numero, bairro, obs, cep
		FROM clientes_cobranca
		WHERE cod_cliente = $1
		ORDER BY padrao DESC, descricao
	`, codCliente)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar locais de entrega: %v", err)
	}
	defer rows.Close()

	var lista []models.ClienteCobranca
	for rows.Next() {
		var c models.ClienteCobranca
		err := rows.Scan(
			&c.Codigo, &c.CodCliente, &c.Descricao, &c.Padrao,
			&c.CodCidade, &c.Numero, &c.Bairro, &c.Obs, &c.CEP,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao escanear local de entrega: %v", err)
		}
		lista = append(lista, c)
	}
	return lista, nil
}

// UpdateCobranca atualiza um local de entrega existente
func UpdateCobranca(c models.ClienteCobranca) error {
	ctx := context.Background()

	// Verifica se o registro existe
	var exists bool
	err := PostgresPool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM clientes_cobranca WHERE codigo = $1)`, c.Codigo).Scan(&exists)
	if err != nil {
		return fmt.Errorf("erro ao verificar local de entrega: %v", err)
	}
	if !exists {
		return fmt.Errorf("local de entrega %d não encontrado", c.Codigo)
	}

	_, err = PostgresPool.Exec(ctx, `
		UPDATE clientes_cobranca
		SET descricao = $1, padrao = $2, cod_cidade = $3, numero = $4,
		    bairro = $5, obs = $6, cep = $7
		WHERE codigo = $8
	`,
		c.Descricao, c.Padrao, c.CodCidade, c.Numero,
		c.Bairro, c.Obs, c.CEP, c.Codigo,
	)
	if err != nil {
		return fmt.Errorf("erro ao atualizar local de entrega: %v", err)
	}
	return nil
}

// DeleteCobranca remove um local de entrega
func DeleteCobranca(codigo int) error {
	ctx := context.Background()

	// Opcional: verifica se existe antes
	var exists bool
	err := PostgresPool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM clientes_cobranca WHERE codigo = $1)`, codigo).Scan(&exists)
	if err != nil {
		return fmt.Errorf("erro ao verificar local de entrega: %v", err)
	}
	if !exists {
		return fmt.Errorf("local de entrega %d não encontrado", codigo)
	}

	_, err = PostgresPool.Exec(ctx, `DELETE FROM clientes_cobranca WHERE codigo = $1`, codigo)
	if err != nil {
		return fmt.Errorf("erro ao deletar local de entrega: %v", err)
	}
	return nil
}
