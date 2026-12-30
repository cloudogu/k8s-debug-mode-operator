package loglevel

import (
	"context"

	"github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-dogu-lib/v3/api/v3beta1"
	"github.com/cloudogu/k8s-registry-lib/config"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

type DoguConfigRepository interface {
	Get(context.Context, dogu.SimpleName) (config.DoguConfig, error)
	Update(context.Context, config.DoguConfig) (config.DoguConfig, error)
}

type DoguPatcher interface {
	Patch(ctx context.Context, name string, pt types.PatchType, data []byte, opts metav1.PatchOptions, subresources ...string) (*v3beta1.Dogu, error)
}

// LogLevelHandler reads and writes the log level exactly as it is configured, so that every original value
// can be restored, even one the operator does not know. An empty log level means that none is configured.
type LogLevelHandler interface {
	// Kind returns the prefix of the key under which the log level of the dogu is stored.
	Kind(dogu *v3beta1.Dogu) string
	// CheckSupport returns an error with the reason if the log level of the dogu cannot be raised.
	CheckSupport(dogu *v3beta1.Dogu) error
	// RaisedLogLevel returns the value to configure so that the target level applies.
	// It returns the current value if that already has the same effect.
	RaisedLogLevel(dogu *v3beta1.Dogu, currentLevel string, targetLevel LogLevel) string
	GetLogLevel(ctx context.Context, dogu *v3beta1.Dogu) (string, error)
	SetLogLevel(ctx context.Context, dogu *v3beta1.Dogu, logLevel string) error
}
