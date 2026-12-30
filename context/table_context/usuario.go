package table_context

import (
	"context"
	"opa-gerenciator-go/context/request"
	"opa-gerenciator-go/models/usuario"
)

type UsuarioContext struct{ baseContext }

func NewUsuarioContext(ctx context.Context, m *request.Manager) *UsuarioContext {
	return &UsuarioContext{baseContext{ctx: ctx, manager: m, path: "usuario"}}
}
func (c *UsuarioContext) ListarUsuarios(b *usuario.BodyList) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
