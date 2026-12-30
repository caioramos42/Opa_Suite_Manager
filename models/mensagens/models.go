package mensagens

type OptionsList struct {
	Skip  *int `json:"skip,omitempty"`
	Limit *int `json:"limit,omitempty"`
}
type Filter struct {
	IDRota *string `json:"id_rota,omitempty"`
}
type BodyList struct {
	Filter  *Filter      `json:"filter,omitempty"`
	Options *OptionsList `json:"options,omitempty"`
}
type MensagemEmAndamentoBody struct {
	Content           map[string]any `json:"content"`
	CustomerServiceID string         `json:"customerServiceId"`
}
