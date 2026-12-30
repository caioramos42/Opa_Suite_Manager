package departamentos

type OptionsList struct {
	Skip  *int `json:"skip,omitempty"`
	Limit *int `json:"limit,omitempty"`
}
type Filter struct {
	Nome               *string `json:"nome,omitempty"`
	Token              *string `json:"token,omitempty"`
	CodPABX            *string `json:"cod_pabx,omitempty"`
	RealizaAtendimento *bool   `json:"realizaAtendimento,omitempty"`
}
type BodyList struct {
	Filter  *Filter      `json:"filter,omitempty"`
	Options *OptionsList `json:"options,omitempty"`
}
type DepartamentoBody struct {
	Nome                              string   `json:"nome"`
	Status                            string   `json:"status"`
	TipoEncaminhamentoLigacoes        string   `json:"tipoEncaminhamentoLigacoes"`
	Token                             *string  `json:"token,omitempty"`
	Ordem                             *int     `json:"ordem,omitempty"`
	Parametros                        []string `json:"parametros,omitempty"`
	FlowAvaliacao                     *string  `json:"flowAvaliacao,omitempty"`
	EncerramentoInatividadeAvaliacao  *int     `json:"encerramentoInatividadeAvaliacao,omitempty"`
	MensagemEncerramentoInatividade   *string  `json:"mensagemEncerramentoInatividade,omitempty"`
	CodPABX                           *string  `json:"cod_pabx,omitempty"`
	DepartamentoTransbordoAlternativo *string  `json:"departamentoTransbordoAlternativo,omitempty"`
	EncaminharLigacao                 *int     `json:"encaminharLigacao,omitempty"`
	EncerrarAtendPABXAoDesligar       *bool    `json:"encerrarAtendPabxAoDesligar,omitempty"`
}
