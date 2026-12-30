package table_context

import (
	"context"
	"opa-gerenciator-go/context/request"
	"opa-gerenciator-go/models/motivos"
)

type MotivosContext struct{ baseContext }

func NewMotivosContext(ctx context.Context, m *request.Manager) *MotivosContext {
	return &MotivosContext{baseContext{ctx: ctx, manager: m, path: "motivo"}}
}
func (c *MotivosContext) ListarMotivos(b *motivos.BodyList) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
func (c *MotivosContext) BuscarMotivo(id string) (any, error) {
	return c.call(idPath(id))
}
