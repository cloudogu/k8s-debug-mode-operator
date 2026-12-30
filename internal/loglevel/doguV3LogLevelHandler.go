package loglevel

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/cloudogu/dogu-lib/doguv3"
	"github.com/cloudogu/k8s-dogu-lib/v3/api/v3beta1"
	"github.com/sirupsen/logrus"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

const (
	mainLogLevelKey           = "mainLogLevel"
	doguV3LogLevelHandlerType = "dogu-v3"
)

// DoguV3LogLevelHandler reads and writes the log level of v3 dogus, which is a mapped value in the dogu resource.
type DoguV3LogLevelHandler struct {
	doguPatcher DoguPatcher
}

func NewDoguV3LogLevelHandler(doguPatcher DoguPatcher) *DoguV3LogLevelHandler {
	return &DoguV3LogLevelHandler{doguPatcher: doguPatcher}
}

func (r *DoguV3LogLevelHandler) Kind(*v3beta1.Dogu) string {
	return doguV3LogLevelHandlerType
}

// CheckSupport returns an error if the descriptor of the dogu does not name the log level as configurable.
func (r *DoguV3LogLevelHandler) CheckSupport(dogu *v3beta1.Dogu) error {
	descriptor, err := doguv3.Parse(dogu.Status.Descriptor)
	if err != nil {
		return fmt.Errorf("could not read dogu descriptor: %w", err)
	}

	if !slices.Contains(descriptor.ConfigurableKeys, mainLogLevelKey) {
		return fmt.Errorf("dogu descriptor does not name %s as configurable key", mainLogLevelKey)
	}

	return nil
}

func (r *DoguV3LogLevelHandler) GetLogLevel(_ context.Context, dogu *v3beta1.Dogu) (string, error) {
	return dogu.Spec.MappedValues[mainLogLevelKey], nil
}

// RaisedLogLevel always returns the target level in lower case, because the charts only map lower case values.
func (r *DoguV3LogLevelHandler) RaisedLogLevel(_ *v3beta1.Dogu, _ string, targetLevel LogLevel) string {
	return strings.ToLower(targetLevel.String())
}

// SetLogLevel patches only the log level, so that all other values stay as they are.
// An empty log level removes it, so that the default applies.
func (r *DoguV3LogLevelHandler) SetLogLevel(ctx context.Context, dogu *v3beta1.Dogu, logLevel string) error {
	// null removes the key in a JSON merge patch
	var value any
	if logLevel != "" {
		value = logLevel
	}
	patch, err := json.Marshal(map[string]any{
		"spec": map[string]any{
			"mappedValues": map[string]any{mainLogLevelKey: value},
		},
	})
	if err != nil {
		return fmt.Errorf("could not create patch for dogu %q: %w", dogu.Name, err)
	}

	_, err = r.doguPatcher.Patch(ctx, dogu.Name, types.MergePatchType, patch, metav1.PatchOptions{})
	if err != nil {
		return fmt.Errorf("could not patch %s of dogu %q: %w", mainLogLevelKey, dogu.Name, err)
	}

	logrus.Debugf("written new log level %q for v3 dogu %s", logLevel, dogu.Name)

	return nil
}
