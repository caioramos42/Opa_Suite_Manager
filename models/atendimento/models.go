package atendimento

type OptionsList struct {
	Skip  *int `json:"skip,omitempty"`
	Limit *int `json:"limit,omitempty"`
}
type Filter struct {
	Protocolo               *string `json:"protocolo,omitempty"`
	DataInicialAbertura     *string `json:"dataInicialAbertura,omitempty"`
	DataFinalAbertura       *string `json:"dataFinalAbertura,omitempty"`
	DataInicialEncerramento *string `json:"dataInicialEncerramento,omitempty"`
	DataFinalEncerramento   *string `json:"dataFinalEncerramento,omitempty"`
	IDAtendente             *string `json:"id_atendente,omitempty"`
	Status                  *string `json:"status,omitempty"`
	CanalID                 *string `json:"canal_id,omitempty"`
	Setor                   *string `json:"setor,omitempty"`
	IDCliente               *string `json:"id_cliente,omitempty"`
	MotivosIDMotivo         *string `json:"motivos_idMotivo,omitempty"`
	EvaluationsAIRating     *string `json:"evaluations_ai_rating,omitempty"`
	EvaluationsLikertRating *string `json:"evaluations_likert_rating,omitempty"`
}
type BodyList struct {
	Filter  *Filter      `json:"filter,omitempty"`
	Options *OptionsList `json:"options,omitempty"`
}
type ObservacaoBody struct {
	Message string `json:"message"`
}
type EtiquetaAtendimentoBody struct {
	TagID string `json:"tagId"`
}
type MotivoAtendimentoBody struct {
	ReasonID string `json:"reasonId"`
}
