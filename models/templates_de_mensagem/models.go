package templates_de_mensagem

type OptionsList struct {
	Skip  *int `json:"skip,omitempty"`
	Limit *int `json:"limit,omitempty"`
}
type Filter struct {
	Atalho       *string `json:"atalho,omitempty"`
	TipoMensagem *string `json:"tipo_mensagem,omitempty"`
}
type BodyList struct {
	Filter  *Filter      `json:"filter,omitempty"`
	Options *OptionsList `json:"options,omitempty"`
}
type EnvioTemplateBody struct {
	Contato                              map[string]any `json:"contato"`
	Template                             map[string]any `json:"template"`
	Canal                                string         `json:"canal"`
	AllowSendingToStartedCustomerService *bool          `json:"allowSendingToStartedCustomerService,omitempty"`
	OpenCustomerService                  *bool          `json:"openCustomerService,omitempty"`
	Metadata                             map[string]any `json:"metadata,omitempty"`
}
