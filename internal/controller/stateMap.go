package controller

import (
	"context"
	"fmt"

	k8sCRLib "github.com/cloudogu/k8s-debug-mode-cr-lib/api/v1"
	"github.com/cloudogu/k8s-debug-mode-operator/internal/logging"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const DEFAULT_CM_NAME = "debugmode-state"

type StateMap struct {
	configMapInterface configurationMap
	logger             logging.Logger
	configMap          *corev1.ConfigMap
}

// loadStateMap loads the stored log levels. It returns false if there are none.
func loadStateMap(ctx context.Context, configMapInterface configurationMap) (*StateMap, bool, error) {
	configMap, err := configMapInterface.Get(ctx, DEFAULT_CM_NAME, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("ERROR: failed to read configmap %s: %w", DEFAULT_CM_NAME, err)
	}

	return newStateMap(ctx, configMapInterface, configMap), true, nil
}

// loadOrCreateStateMap loads the stored log levels, or creates an empty state for the given CR if there are none yet.
func loadOrCreateStateMap(ctx context.Context, cr *k8sCRLib.DebugMode, configMapInterface configurationMap) (*StateMap, error) {
	stateMap, found, err := loadStateMap(ctx, configMapInterface)
	if err != nil {
		return nil, err
	}
	if found {
		return stateMap, nil
	}

	configMap, err := configMapInterface.Create(ctx, &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      DEFAULT_CM_NAME,
			Namespace: cr.Namespace,
			Labels: map[string]string{
				"debugmode.k8s.cloudogu.com/owner": cr.Name,
			},
		},
		Data: map[string]string{},
	}, metav1.CreateOptions{})
	if err != nil {
		return nil, fmt.Errorf("ERROR: failed to create configmap %s: %w", DEFAULT_CM_NAME, err)
	}

	return newStateMap(ctx, configMapInterface, configMap), nil
}

func newStateMap(ctx context.Context, configMapInterface configurationMap, configMap *corev1.ConfigMap) *StateMap {
	return &StateMap{
		configMapInterface: configMapInterface,
		logger:             logging.FromContext(ctx),
		configMap:          configMap,
	}
}

func (s *StateMap) Destroy(ctx context.Context) (bool, error) {
	cmName := DEFAULT_CM_NAME
	_, err := s.configMapInterface.Get(ctx, cmName, metav1.GetOptions{})
	if err != nil {
		if !apierrors.IsNotFound(err) {
			// generic error - not would be ok
			return false, err
		}
		// statemap does not exists
		return false, nil
	}

	err = s.configMapInterface.Delete(ctx, cmName, metav1.DeleteOptions{})
	if err != nil {
		return false, err
	}
	return true, nil
}

// getValueFromMap returns the stored value and whether there is one. A stored value can be empty.
func (s *StateMap) getValueFromMap(key string) (string, bool) {
	val, ok := s.configMap.Data[key]
	return val, ok
}

func (s *StateMap) updateStateMap(ctx context.Context, key string, value string) error {
	s.logger.Debug(fmt.Sprintf("Update state map %s:%s", key, value))

	// work on a copy, so that the stored values stay usable if the update fails
	updated := s.configMap.DeepCopy()
	if updated.Data == nil {
		s.logger.Debug("- create new configmap data")
		updated.Data = map[string]string{}
	}

	updated.Data[key] = value

	s.logger.Debug("- start update")

	newMap, err := s.configMapInterface.Update(ctx, updated, metav1.UpdateOptions{})
	if err != nil {
		s.logger.Error(fmt.Sprintf("Failed to Update configMap: %v", err))
		return err
	}

	s.logger.Debug(fmt.Sprintf("- updated map %s:%s to %v", key, value, newMap))
	s.configMap = newMap

	return nil
}
