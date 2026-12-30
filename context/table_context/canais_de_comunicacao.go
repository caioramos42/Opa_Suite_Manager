package table_context

import (
	"context"
	"github.com/caioramos42/Opa_Suite_Manager/context/request"
	"github.com/caioramos42/Opa_Suite_Manager/models/canais_de_comunicacao"
)

type CanaisDeComunicacaoContext struct{ baseContext }

func NewCanaisDeComunicacaoContext(ctx context.Context, m *request.Manager) *CanaisDeComunicacaoContext {
	return &CanaisDeComunicacaoContext{baseContext{ctx: ctx, manager: m, path: "canal-comunicacao"}}
}
func (c *CanaisDeComunicacaoContext) ListarCanaisDeComunicacao(b *canais_de_comunicacao.BodyList) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
func (c *CanaisDeComunicacaoContext) BuscarCanalDeComunicacaoPopulado(id string) (any, error) {
	return c.call(idPath(id))
}
func (c *CanaisDeComunicacaoContext) BuscarOsTemplatesDeMensagemPorCanal(id string) (any, error) {
	return c.call(idPath(id + "/template"))
}
func (c *CanaisDeComunicacaoContext) BuscarLimitesDiariosDeEnvioDeTemplatesDeMensagem(id string) (any, error) {
	return c.call(idPath(id + "/template/limites-diarios-envio"))
}
