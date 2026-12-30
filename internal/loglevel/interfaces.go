package loglevel

import (
	"context"

	"github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-registry-lib/config"
)

type DoguConfigRepository interface {
	Get(context.Context, dogu.SimpleName) (config.DoguConfig, error)
	Update(context.Context, config.DoguConfig) (config.DoguConfig, error)
}

// LogLevelHandler reads and writes the log level exactly as it is configured, so that every original value
// can be restored, even one the operator does not know. An empty log level means that none is configured.
type LogLevelHandler interface {
	GetLogLevel(ctx context.Context, element any) (string, error)
	SetLogLevel(ctx context.Context, element any, logLevel string) error
	Kind() string
}
