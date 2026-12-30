package periodos

type OptionsList struct {
	Skip  *int `json:"skip,omitempty"`
	Limit *int `json:"limit,omitempty"`
}
type Filter struct {
	Segunda    *bool   `json:"segunda,omitempty"`
	Terca      *bool   `json:"terca,omitempty"`
	Quarta     *bool   `json:"quarta,omitempty"`
	Quinta     *bool   `json:"quinta,omitempty"`
	Sexta      *bool   `json:"sexta,omitempty"`
	Sabado     *bool   `json:"sabado,omitempty"`
	Domingo    *bool   `json:"domingo,omitempty"`
	Feriado    *bool   `json:"feriado,omitempty"`
	Nome       *string `json:"nome,omitempty"`
	HoraInicio *string `json:"horaInicio,omitempty"`
	HoraFim    *string `json:"horaFim,omitempty"`
}
type BodyList struct {
	Filter  *Filter      `json:"filter,omitempty"`
	Options *OptionsList `json:"options,omitempty"`
}
