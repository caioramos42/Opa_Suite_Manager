package table_context

import (
	"context"
	"github.com/caioramos42/Opa_Suite_Manager/context/request"
	"github.com/caioramos42/Opa_Suite_Manager/models/departamentos"
)

type DepartamentosContext struct{ baseContext }

func NewDepartamentosContext(ctx context.Context, m *request.Manager) *DepartamentosContext {
	return &DepartamentosContext{baseContext{ctx: ctx, manager: m, path: "departamento"}}
}
func (c *DepartamentosContext) ListarDepartamentos(b *departamentos.BodyList) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
func (c *DepartamentosContext) BuscarDepartamentoPopulado(id string) (any, error) {
	return c.call(idPath(id))
}
func (c *DepartamentosContext) CriarDepartamento(b departamentos.DepartamentoBody) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
func (c *DepartamentosContext) EditarDepartamento(id string, b departamentos.DepartamentoBody) (any, error) {
	return c.call(request.RequestModel{URLData: id, Body: b})
}
