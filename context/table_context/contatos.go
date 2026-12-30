package table_context

import (
	"context"
	"fmt"
	"github.com/caioramos42/Opa_Suite_Manager/context/request"
	"github.com/caioramos42/Opa_Suite_Manager/models/contatos"
)

type ContatosContext struct{ baseContext }

func NewContatosContext(ctx context.Context, m *request.Manager) *ContatosContext {
	return &ContatosContext{baseContext{ctx: ctx, manager: m, path: "contato"}}
}
func (c *ContatosContext) ListarContatos(b *contatos.BodyList) (any, error) {
	return c.call(request.RequestModel{Body: b})
}
func (c *ContatosContext) BuscarContatoPopulado(id string) (any, error) {
	return c.call(idPath(id))
}
func (c *ContatosContext) CriarContato(b contatos.ContatoBody) (any, error) {
	if b.Senha == nil || b.RepetirSenha == nil {
		return nil, fmt.Errorf("informe senha e repetir_senha para criar um contato")
	}
	return c.call(request.RequestModel{Body: b})
}
func (c *ContatosContext) EditarContato(id string, b contatos.ContatoBody) (any, error) {
	return c.call(request.RequestModel{URLData: id, Body: b})
}
func (c *ContatosContext) RemoverContato(id string) (any, error) {
	return c.call(idPath(id))
}
