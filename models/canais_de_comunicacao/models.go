package canais_de_comunicacao

type OptionsList struct {
	Skip  *int `json:"skip,omitempty"`
	Limit *int `json:"limit,omitempty"`
}
type Filter struct {
	Nome        *string `json:"nome,omitempty"`
	IDAtendente *string `json:"id_atendente,omitempty"`
	Status      *string `json:"status,omitempty"`
	Canal       *string `json:"canal,omitempty"`
	Integracao  *string `json:"integracao,omitempty"`
}
type BodyList struct {
	Filter  *Filter      `json:"filter,omitempty"`
	Options *OptionsList `json:"options,omitempty"`
}
