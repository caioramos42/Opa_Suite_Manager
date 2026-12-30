package table_context

import (
	"context"
	"opa-gerenciator-go/context/request"
	"opa-gerenciator-go/models/notificacao"
)

type NotificacaoContext struct{ baseContext }

func NewNotificacaoContext(ctx context.Context, m *request.Manager) *NotificacaoContext {
	return &NotificacaoContext{baseContext{ctx: ctx, manager: m, path: "notificacao"}}
}
func (c *NotificacaoContext) EnviarNotificacao(b notificacao.NotificacaoBody) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
