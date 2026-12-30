package notificacao

type NotificacaoBody struct {
	Type        string   `json:"type"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Users       []string `json:"users,omitempty"`
	Link        *string  `json:"link,omitempty"`
}
