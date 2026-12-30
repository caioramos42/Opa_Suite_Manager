package table_context

import (
	"context"
	"github.com/caioramos42/Opa_Suite_Manager/context/request"
	"github.com/caioramos42/Opa_Suite_Manager/models/atendimento"
)

type AtendimentoContext struct{ baseContext }

func NewAtendimentoContext(ctx context.Context, m *request.Manager) *AtendimentoContext {
	return &AtendimentoContext{baseContext{ctx: ctx, manager: m, path: "atendimento"}}
}
func (c *AtendimentoContext) BuscarAtendimentoPopulado(id string) (any, error) {
	return c.call(idPath(id))
}
func (c *AtendimentoContext) ListarAtendimentos(body *atendimento.BodyList) (any, error) {
	return c.call(request.RequestModel{Body: body})
}
func (c *AtendimentoContext) CriarObservacao(id string, body atendimento.ObservacaoBody) (any, error) {
	return c.call(request.RequestModel{URLData: id + "/observacao", Body: body})
}
func (c *AtendimentoContext) AdicionarEtiqueta(id string, body atendimento.EtiquetaAtendimentoBody) (any, error) {
	return c.call(request.RequestModel{URLData: id + "/etiqueta", Body: body})
}
func (c *AtendimentoContext) AdicionarMotivo(id string, body atendimento.MotivoAtendimentoBody) (any, error) {
	return c.call(request.RequestModel{URLData: id + "/motivo", Body: body})
}
func (c *AtendimentoContext) RemoverEtiqueta(id, tagID string) (any, error) {
	return c.call(idPath(id + "/etiqueta/" + tagID))
}
