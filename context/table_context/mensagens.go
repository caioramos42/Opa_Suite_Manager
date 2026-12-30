package table_context

import (
	"context"
	"github.com/caioramos42/Opa_Suite_Manager/context/request"
	"github.com/caioramos42/Opa_Suite_Manager/models/mensagens"
)

type MensagensContext struct{ baseContext }

func NewMensagensContext(ctx context.Context, m *request.Manager) *MensagensContext {
	return &MensagensContext{baseContext{ctx: ctx, manager: m, path: "atendimento/mensagem"}}
}
func (c *MensagensContext) BuscarMensagemAtendimentoPupulada(id string) (any, error) {
	return c.call(idPath(id))
}
func (c *MensagensContext) ListarMensagensAtendimento(b *mensagens.BodyList) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
func (c *MensagensContext) EnviarMensagemEmAtendimentoEmAndamento(b mensagens.MensagemEmAndamentoBody) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
