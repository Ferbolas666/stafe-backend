// services/locais_entrega_service.go
package services

import (
	"context"
	"errors"
	"time"

	"api_backend_go/models"
)

func toLocalEntregaClienteResponse(l models.LocalEntrega) models.LocalEntregaClienteResponse {
	return models.LocalEntregaClienteResponse{
		CodLocalEntrega: l.Codigo,
		Nome:            l.Descricao,
		Padrao:          l.Padrao,
		CodCidade:       l.CodCidade,
		CidadeNome:      "", // preenchido abaixo quando necessário
		Numero:          l.Numero,
		Bairro:          l.Bairro,
		Referencia:      l.Obs,
		Cep:             l.Cep,
		Endereco:        l.Endereco,
		Uf:              l.Uf,
		Ativo:           l.Ativo,
		Origem:          l.Origem,
	}
}

// ─── ÁREA INTERNA (funcionários) ─────────────────────────────────────────────

func ListarLocaisEntrega(codCliente int) ([]models.LocalEntrega, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := PostgresPool.Query(ctx, `
		SELECT
			cc.codigo, cc.cod_cliente, cc.descricao, cc.padrao,
			cc.cod_cidade, cc.numero, cc.bairro, cc.obs,
			cc.cep, cc.endereco, cc.uf, cc.ativo, cc.origem
		FROM public.clientes_cobranca cc
		WHERE cc.cod_cliente = $1
		ORDER BY cc.padrao DESC, cc.descricao
	`, codCliente)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []models.LocalEntrega
	for rows.Next() {
		var l models.LocalEntrega
		if err := rows.Scan(
			&l.Codigo, &l.CodCliente, &l.Descricao, &l.Padrao,
			&l.CodCidade, &l.Numero, &l.Bairro, &l.Obs,
			&l.Cep, &l.Endereco, &l.Uf, &l.Ativo, &l.Origem,
		); err != nil {
			return nil, err
		}
		lista = append(lista, l)
	}
	return lista, nil
}

func CriarLocalEntrega(l models.LocalEntrega) (models.LocalEntrega, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := PostgresPool.QueryRow(ctx, `
		INSERT INTO public.clientes_cobranca
			(cod_cliente, descricao, padrao, cod_cidade, numero, bairro, obs, cep, endereco, uf, ativo, origem)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		RETURNING codigo
	`,
		l.CodCliente, l.Descricao, l.Padrao, l.CodCidade,
		l.Numero, l.Bairro, l.Obs, l.Cep, l.Endereco,
		l.Uf, l.Ativo, l.Origem,
	).Scan(&l.Codigo)
	if err != nil {
		return models.LocalEntrega{}, err
	}

	if l.Padrao == "S" {
		_, _ = PostgresPool.Exec(ctx, `
			UPDATE public.clientes_cobranca
			SET padrao = 'N'
			WHERE cod_cliente = $1 AND codigo <> $2
		`, l.CodCliente, l.Codigo)
	}

	return l, nil
}

func AtualizarLocalEntrega(l models.LocalEntrega) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tag, err := PostgresPool.Exec(ctx, `
		UPDATE public.clientes_cobranca
		SET descricao=$1, padrao=$2, cod_cidade=$3, numero=$4,
		    bairro=$5, obs=$6, cep=$7, endereco=$8, uf=$9, ativo=$10
		WHERE codigo=$11 AND cod_cliente=$12
	`,
		l.Descricao, l.Padrao, l.CodCidade, l.Numero,
		l.Bairro, l.Obs, l.Cep, l.Endereco, l.Uf, l.Ativo,
		l.Codigo, l.CodCliente,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("local não encontrado")
	}

	if l.Padrao == "S" {
		_, _ = PostgresPool.Exec(ctx, `
			UPDATE public.clientes_cobranca
			SET padrao = 'N'
			WHERE cod_cliente = $1 AND codigo <> $2
		`, l.CodCliente, l.Codigo)
	}

	return nil
}

func DesativarLocalEntrega(codCliente, codigo int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tag, err := PostgresPool.Exec(ctx, `
		UPDATE public.clientes_cobranca
		SET ativo = 'N'
		WHERE codigo = $1 AND cod_cliente = $2
	`, codigo, codCliente)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("local não encontrado")
	}
	return nil
}

// ─── ÁREA DO CLIENTE (portal) ─────────────────────────────────────────────────

func ListarLocaisEntregaCliente(codCliente int) ([]models.LocalEntregaClienteResponse, error) {
	locais, err := ListarLocaisEntrega(codCliente)
	if err != nil {
		return nil, err
	}

	resp := make([]models.LocalEntregaClienteResponse, 0, len(locais))
	for _, l := range locais {
		resp = append(resp, toLocalEntregaClienteResponse(l))
	}
	return resp, nil
}

func CriarLocalEntregaCliente(codCliente int, l models.LocalEntrega) (models.LocalEntregaClienteResponse, error) {
	l.CodCliente = codCliente
	l.Origem = "cliente"

	criado, err := CriarLocalEntrega(l)
	if err != nil {
		return models.LocalEntregaClienteResponse{}, err
	}
	return toLocalEntregaClienteResponse(criado), nil
}

func AtualizarLocalEntregaCliente(codCliente, codigo int, l models.LocalEntrega) (models.LocalEntregaClienteResponse, error) {
	// ownership check: só pode editar o próprio local
	l.CodCliente = codCliente
	l.Codigo = codigo

	if err := AtualizarLocalEntrega(l); err != nil {
		if err.Error() == "local não encontrado" {
			return models.LocalEntregaClienteResponse{}, errors.New("acesso negado")
		}
		return models.LocalEntregaClienteResponse{}, err
	}
	return toLocalEntregaClienteResponse(l), nil
}

func DesativarLocalEntregaCliente(codCliente, codigo int) error {
	return DesativarLocalEntrega(codCliente, codigo)
}