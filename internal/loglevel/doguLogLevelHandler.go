package loglevel

import (
	"context"
	"fmt"

	"github.com/cloudogu/ces-commons-lib/dogu"
	v2 "github.com/cloudogu/k8s-dogu-lib/v2/api/v2"
	"github.com/cloudogu/k8s-registry-lib/config"
	"github.com/sirupsen/logrus"
)

const (
	loggingKey              = "logging/root"
	doguLogLevelHandlerType = "dogu"
)

type DoguLogLevelHandler struct {
	doguConfigRepository DoguConfigRepository
}

func NewDoguLogLevelHandler(doguConfigRepository DoguConfigRepository) *DoguLogLevelHandler {
	return &DoguLogLevelHandler{
		doguConfigRepository: doguConfigRepository,
	}
}

func (r *DoguLogLevelHandler) Kind() string {
	return doguLogLevelHandlerType
}

// GetLogLevel returns the configured log level, or an empty string if none is configured.
// The default from the dogu descriptor is deliberately ignored: if it were restored, it would be written
// to the config, and later changes of the default would have no effect.
func (r *DoguLogLevelHandler) GetLogLevel(ctx context.Context, element any) (string, error) {
	doguConfig, err := r.getDoguConfig(ctx, element)
	if err != nil {
		return "", err
	}

	logLevel, _ := doguConfig.Get(loggingKey)

	return logLevel.String(), nil
}

// SetLogLevel writes the log level to the config. An empty log level removes it, so that the default applies.
func (r *DoguLogLevelHandler) SetLogLevel(ctx context.Context, element any, logLevel string) error {
	doguConfig, err := r.getDoguConfig(ctx, element)
	if err != nil {
		return err
	}

	var updated config.Config
	if logLevel == "" {
		updated = doguConfig.Delete(loggingKey)
	} else {
		updated, err = doguConfig.Set(loggingKey, config.Value(logLevel))
		if err != nil {
			return fmt.Errorf("could not write to dogu config: %w", err)
		}
	}

	_, err = r.doguConfigRepository.Update(ctx, config.DoguConfig{DoguName: doguConfig.DoguName, Config: updated})
	if err != nil {
		return fmt.Errorf("could not update dogu config for dogu %q: %w", doguConfig.DoguName, err)
	}

	logrus.Debugf("written new log level %q for dogu %s", logLevel, doguConfig.DoguName)

	return nil
}

func (r *DoguLogLevelHandler) getDoguConfig(ctx context.Context, element any) (config.DoguConfig, error) {
	d, ok := element.(v2.Dogu)
	if !ok {
		return config.DoguConfig{}, fmt.Errorf("unexpected type of element: %v", element)
	}

	doguConfig, err := r.doguConfigRepository.Get(ctx, dogu.SimpleName(d.Name))
	if err != nil {
		return config.DoguConfig{}, fmt.Errorf("could not get dogu config for dogu %q: %w", d.Name, err)
	}

	return doguConfig, nil
}
