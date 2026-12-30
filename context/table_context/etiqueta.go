package table_context

import (
	"context"
	"github.com/caioramos42/Opa_Suite_Manager/context/request"
	"github.com/caioramos42/Opa_Suite_Manager/models/etiqueta"
)

type EtiquetaContext struct{ baseContext }

func NewEtiquetaContext(ctx context.Context, m *request.Manager) *EtiquetaContext {
	return &EtiquetaContext{baseContext{ctx: ctx, manager: m, path: "etiqueta"}}
}
func (c *EtiquetaContext) ListarEtiquetas(b *etiqueta.BodyList) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
func (c *EtiquetaContext) CriarEtiqueta(b etiqueta.CriarEtiquetaBody) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
