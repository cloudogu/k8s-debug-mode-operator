package loglevel

import (
	"context"
	"fmt"
	"strings"

	cescommons "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-dogu-lib/v3/api/v3beta1"
	"github.com/cloudogu/k8s-registry-lib/config"
	"github.com/sirupsen/logrus"
)

const (
	loggingKey = "logging/root"
	// doguV2LogLevelHandlerType has no version, because older versions of the operator stored log levels with this prefix.
	doguV2LogLevelHandlerType = "dogu"
)

// DoguV2LogLevelHandler reads and writes the log level of v2 dogus, which is part of the dogu config.
type DoguV2LogLevelHandler struct {
	doguConfigRepository DoguConfigRepository
}

func NewDoguV2LogLevelHandler(doguConfigRepository DoguConfigRepository) *DoguV2LogLevelHandler {
	return &DoguV2LogLevelHandler{
		doguConfigRepository: doguConfigRepository,
	}
}

func (r *DoguV2LogLevelHandler) Kind(*v3beta1.Dogu) string {
	return doguV2LogLevelHandlerType
}

// CheckSupport never returns an error, because the log level can be set for all v2 dogus.
func (r *DoguV2LogLevelHandler) CheckSupport(*v3beta1.Dogu) error {
	return nil
}

// RaisedLogLevel keeps the current value if it only differs in case, because v2 dogus accept any case.
func (r *DoguV2LogLevelHandler) RaisedLogLevel(_ *v3beta1.Dogu, currentLevel string, targetLevel LogLevel) string {
	if strings.EqualFold(currentLevel, targetLevel.String()) {
		return currentLevel
	}

	return targetLevel.String()
}

// GetLogLevel returns the configured log level, or an empty string if none is configured.
// The default from the dogu descriptor is deliberately ignored: if it were restored, it would be written
// to the config, and later changes of the default would have no effect.
func (r *DoguV2LogLevelHandler) GetLogLevel(ctx context.Context, dogu *v3beta1.Dogu) (string, error) {
	doguConfig, err := r.getDoguConfig(ctx, dogu)
	if err != nil {
		return "", err
	}

	logLevel, _ := doguConfig.Get(loggingKey)

	return logLevel.String(), nil
}

// SetLogLevel writes the log level to the config. An empty log level removes it, so that the default applies.
func (r *DoguV2LogLevelHandler) SetLogLevel(ctx context.Context, dogu *v3beta1.Dogu, logLevel string) error {
	doguConfig, err := r.getDoguConfig(ctx, dogu)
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

func (r *DoguV2LogLevelHandler) getDoguConfig(ctx context.Context, dogu *v3beta1.Dogu) (config.DoguConfig, error) {
	doguConfig, err := r.doguConfigRepository.Get(ctx, cescommons.SimpleName(dogu.Name))
	if err != nil {
		return config.DoguConfig{}, fmt.Errorf("could not get dogu config for dogu %q: %w", dogu.Name, err)
	}

	return doguConfig, nil
}
