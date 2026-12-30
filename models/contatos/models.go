package contatos

type OptionsList struct {
	Skip  *int `json:"skip,omitempty"`
	Limit *int `json:"limit,omitempty"`
}
type Filter struct {
	Nome           *string `json:"nome,omitempty"`
	EmailPrincipal *string `json:"email_principal,omitempty"`
	FonesNumero    *string `json:"fones_numero,omitempty"`
	Classificacao  *string `json:"classificacao,omitempty"`
	CliEmp         *string `json:"cli_emp,omitempty"`
}
type BodyList struct {
	Filter  *Filter      `json:"filter,omitempty"`
	Options *OptionsList `json:"options,omitempty"`
}
type ContatoBody struct {
	Nome                     string  `json:"nome"`
	Lead                     bool    `json:"lead"`
	RequerAutenticacaoSempre bool    `json:"requerAutenticacaoSempre"`
	HabilitarAlerta          bool    `json:"habilitarAlerta"`
	HistoricoEmail           bool    `json:"historico_email"`
	CelularCompleto          *string `json:"celularCompleto,omitempty"`
	Senha                    *string `json:"senha,omitempty"`
	RepetirSenha             *string `json:"repetirSenha,omitempty"`
}
