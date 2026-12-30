package table_context

import (
	"context"
	"github.com/caioramos42/Opa_Suite_Manager/context/request"
	"github.com/caioramos42/Opa_Suite_Manager/models/cliente"
)

type ClienteContext struct{ baseContext }

func NewClienteContext(ctx context.Context, m *request.Manager) *ClienteContext {
	return &ClienteContext{baseContext{ctx: ctx, manager: m, path: "cliente"}}
}
func (c *ClienteContext) ListarClientes(b *cliente.BodyList) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
func (c *ClienteContext) BuscarClientePopulado(id string) (any, error) {
	return c.call(idPath(id))
}
func (c *ClienteContext) CriarCliente(b cliente.ClienteBody) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
func (c *ClienteContext) EditarCliente(id string, b cliente.ClienteBody) (any, error) {
	return c.call(request.RequestModel{URLData: id, Body: b})
}
func (c *ClienteContext) EditarParcialmenteCliente(id string, b cliente.ClientePatchBody) (any, error) {
	if err := b.Validate(); err != nil {
		return nil, err
	}
	return c.call(request.RequestModel{URLData: id, Body: b})
}
func (c *ClienteContext) RemoverCliente(id string) (any, error) {
	return c.call(idPath(id))
}
