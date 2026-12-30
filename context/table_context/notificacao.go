package table_context

import (
	"context"
	"github.com/caioramos42/Opa_Suite_Manager/context/request"
	"github.com/caioramos42/Opa_Suite_Manager/models/notificacao"
)

type NotificacaoContext struct{ baseContext }

func NewNotificacaoContext(ctx context.Context, m *request.Manager) *NotificacaoContext {
	return &NotificacaoContext{baseContext{ctx: ctx, manager: m, path: "notificacao"}}
}
func (c *NotificacaoContext) EnviarNotificacao(b notificacao.NotificacaoBody) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
