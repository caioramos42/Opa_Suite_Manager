package etiqueta

type OptionsList struct {
	Skip  *int `json:"skip,omitempty"`
	Limit *int `json:"limit,omitempty"`
}
type Filter struct {
	Nome      *string `json:"nome,omitempty"`
	IDCriador *string `json:"id_criador,omitempty"`
	Empresa   *string `json:"empresa,omitempty"`
}
type BodyList struct {
	Filter  *Filter      `json:"filter,omitempty"`
	Options *OptionsList `json:"options,omitempty"`
}
type CriarEtiquetaBody struct {
	Nome      string  `json:"nome"`
	Cor       string  `json:"cor"`
	Tipo      string  `json:"tipo"`
	IDCriador *string `json:"id_criador,omitempty"`
}
