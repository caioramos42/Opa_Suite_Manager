package table_context

import (
	"context"
	"github.com/caioramos42/Opa_Suite_Manager/context/request"
	"github.com/caioramos42/Opa_Suite_Manager/models/templates_de_mensagem"
)

type TemplateDeMensagemContext struct{ baseContext }

func NewTemplateDeMensagemContext(ctx context.Context, m *request.Manager) *TemplateDeMensagemContext {
	return &TemplateDeMensagemContext{baseContext{ctx: ctx, manager: m, path: "template"}}
}
func (c *TemplateDeMensagemContext) ListarTemplates(b *templates_de_mensagem.BodyList) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
func (c *TemplateDeMensagemContext) BuscarTemplatePopulado(id string) (any, error) {
	return c.call(idPath(id))
}
func (c *TemplateDeMensagemContext) EnviarTemplate(b templates_de_mensagem.EnvioTemplateBody) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
