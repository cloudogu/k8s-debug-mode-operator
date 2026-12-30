package loglevel

import (
	"context"

	"github.com/cloudogu/k8s-dogu-lib/v3/api/v3beta1"
)

// DoguLogLevelHandler delegates to the handler for the generation of the dogu.
type DoguLogLevelHandler struct {
	v2Handler LogLevelHandler
	v3Handler LogLevelHandler
}

func NewDoguLogLevelHandler(v2Handler LogLevelHandler, v3Handler LogLevelHandler) *DoguLogLevelHandler {
	return &DoguLogLevelHandler{v2Handler: v2Handler, v3Handler: v3Handler}
}

func (r *DoguLogLevelHandler) Kind(dogu *v3beta1.Dogu) string {
	return r.handlerFor(dogu).Kind(dogu)
}

func (r *DoguLogLevelHandler) CheckSupport(dogu *v3beta1.Dogu) error {
	return r.handlerFor(dogu).CheckSupport(dogu)
}

func (r *DoguLogLevelHandler) RaisedLogLevel(dogu *v3beta1.Dogu, currentLevel string, targetLevel LogLevel) string {
	return r.handlerFor(dogu).RaisedLogLevel(dogu, currentLevel, targetLevel)
}

func (r *DoguLogLevelHandler) GetLogLevel(ctx context.Context, dogu *v3beta1.Dogu) (string, error) {
	return r.handlerFor(dogu).GetLogLevel(ctx, dogu)
}

func (r *DoguLogLevelHandler) SetLogLevel(ctx context.Context, dogu *v3beta1.Dogu, logLevel string) error {
	return r.handlerFor(dogu).SetLogLevel(ctx, dogu, logLevel)
}

func (r *DoguLogLevelHandler) handlerFor(dogu *v3beta1.Dogu) LogLevelHandler {
	if dogu.IsV3() {
		return r.v3Handler
	}

	return r.v2Handler
}
