package table_context

import (
	"context"
	"fmt"
	"runtime"
	"strings"

	"github.com/caioramos42/Opa_Suite_Manager/context/request"
)

type baseContext struct {
	ctx     context.Context
	manager *request.Manager
	path    string
}

func (b baseContext) call(model request.RequestModel) (any, error) {
	name, err := callingMethodName()
	if err != nil {
		return nil, err
	}
	return b.manager.Execute(b.ctx, "", model, name, b.path)
}
func (b baseContext) callAs(action request.Actions, model request.RequestModel) (any, error) {
	name, err := callingMethodName()
	if err != nil {
		return nil, err
	}
	return b.manager.Execute(b.ctx, action, model, name, b.path)
}

func callingMethodName() (string, error) {
	pc, _, _, ok := runtime.Caller(2)
	if !ok {
		return "", fmt.Errorf("não foi possível identificar o método chamador")
	}
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		return "", fmt.Errorf("não foi possível identificar o método chamador")
	}
	fullName := fn.Name()
	if separator := strings.LastIndex(fullName, "."); separator >= 0 {
		fullName = fullName[separator+1:]
	}
	return fullName, nil
}

func idPath(id string) request.RequestModel { return request.RequestModel{URLData: id} }
