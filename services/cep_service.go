package services

import (
	"api_backend_go/models"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// Estrutura para receber do ViaCEP
type viaCepResponse struct {
	CEP        string `json:"cep"`
	Logradouro string `json:"logradouro"`
	Bairro     string `json:"bairro"`
	Localidade string `json:"localidade"` // nome da cidade
	UF         string `json:"uf"`
	Erro       bool   `json:"erro,omitempty"`
}

// Service que retorna todos os dados do CEP + cod_cidade
func GetCepService(cep string) (*models.CepResponse, error) {
	// 1️⃣ Busca os dados do CEP via ViaCEP
	resp, err := http.Get("https://viacep.com.br/ws/" + cep + "/json/")
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar CEP: %w", err)
	}
	defer resp.Body.Close()

	var vc viaCepResponse
	if err := json.NewDecoder(resp.Body).Decode(&vc); err != nil {
		return nil, fmt.Errorf("erro ao decodificar resposta do CEP: %w", err)
	}

	if vc.Erro {
		return nil, fmt.Errorf("CEP não encontrado")
	}

	// 2️⃣ Busca cod_cidade pelo nome da cidade
	var codCidade int
	ctx := context.Background()

	err = PostgresPool.QueryRow(ctx,
		`SELECT cod_cidade 
		 FROM cidades 
		 WHERE nome = $1
		 LIMIT 1`,
		vc.Localidade,
	).Scan(&codCidade)
	if err != nil {
		codCidade = 0 // não achou, mas não quebra
	}

	// 3️⃣ Monta e retorna o resultado completo
	return &models.CepResponse{
		CEP:        vc.CEP,
		Logradouro: vc.Logradouro,
		Bairro:     vc.Bairro,
		Cidade:     vc.Localidade,
		UF:         vc.UF,
		CodCidade:  codCidade,
	}, nil
}
