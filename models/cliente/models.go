package cliente

import "fmt"

type OptionsList struct {
	Skip  *int `json:"skip,omitempty"`
	Limit *int `json:"limit,omitempty"`
}
type Filter struct {
	ID           *string `json:"id,omitempty"`
	IDFornecedor *string `json:"id_fornecedor,omitempty"`
	IDFilial     *string `json:"id_filial,omitempty"`
	Nome         *string `json:"nome,omitempty"`
	Fantasia     *string `json:"fantasia,omitempty"`
	CPFCNPJ      *string `json:"cpf_cnpj,omitempty"`
	Status       *string `json:"status,omitempty"`
	Prospect     *bool   `json:"prospect,omitempty"`
	Cliente      *bool   `json:"cliente,omitempty"`
	Fornecedor   *bool   `json:"fornecedor,omitempty"`
}
type BodyList struct {
	Filter  *Filter      `json:"filter,omitempty"`
	Options *OptionsList `json:"options,omitempty"`
}
type ClienteBody struct {
	Nome             string   `json:"nome"`
	Status           string   `json:"status"`
	Prospect         bool     `json:"prospect"`
	Cliente          bool     `json:"cliente"`
	Fornecedor       bool     `json:"fornecedor"`
	PrestadorServico bool     `json:"prestadorServico"`
	CPFCNPJ          *string  `json:"cpf_cnpj,omitempty"`
	Fantasia         *string  `json:"fantasia,omitempty"`
	Tags             []string `json:"tags,omitempty"`
	IDFornecedor     *string  `json:"id_fornecedor,omitempty"`
	IDFilial         *string  `json:"id_filial,omitempty"`
}
type ClientePatchBody struct {
	Nome             *string  `json:"nome,omitempty"`
	Status           *string  `json:"status,omitempty"`
	Prospect         *bool    `json:"prospect,omitempty"`
	Cliente          *bool    `json:"cliente,omitempty"`
	Fornecedor       *bool    `json:"fornecedor,omitempty"`
	PrestadorServico *bool    `json:"prestadorServico,omitempty"`
	CPFCNPJ          *string  `json:"cpf_cnpj,omitempty"`
	Fantasia         *string  `json:"fantasia,omitempty"`
	Tags             []string `json:"tags,omitempty"`
	IDFornecedor     *string  `json:"id_fornecedor,omitempty"`
	IDFilial         *string  `json:"id_filial,omitempty"`
}

func (b ClientePatchBody) Validate() error {
	if b.Nome == nil && b.Status == nil && b.Prospect == nil && b.Cliente == nil && b.Fornecedor == nil && b.PrestadorServico == nil && b.CPFCNPJ == nil && b.Fantasia == nil && b.Tags == nil && b.IDFornecedor == nil && b.IDFilial == nil {
		return fmt.Errorf("informe ao menos um campo para atualizar o cliente")
	}
	return nil
}
