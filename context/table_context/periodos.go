package table_context

import (
	"context"
	"github.com/caioramos42/Opa_Suite_Manager/context/request"
	"github.com/caioramos42/Opa_Suite_Manager/models/periodos"
)

type PeriodosContext struct{ baseContext }

func NewPeriodosContext(ctx context.Context, m *request.Manager) *PeriodosContext {
	return &PeriodosContext{baseContext{ctx: ctx, manager: m, path: "atendimento/periodo"}}
}
func (c *PeriodosContext) ListarPeriodos(b *periodos.BodyList) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
func (c *PeriodosContext) BuscarPeriodo(id string) (any, error) {
	return c.call(idPath(id))
}
