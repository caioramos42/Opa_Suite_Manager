package usuario

type OptionsList struct {
	Skip  *int `json:"skip,omitempty"`
	Limit *int `json:"limit,omitempty"`
}
type Filter struct {
	Nome   *string `json:"nome,omitempty"`
	Status *string `json:"status,omitempty"`
	Tipo   *string `json:"tipo,omitempty"`
}
type BodyList struct {
	Filter  *Filter      `json:"filter,omitempty"`
	Options *OptionsList `json:"options,omitempty"`
}
