package controller

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/cloudogu/k8s-debug-mode-operator/internal/logging"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	k8sCRLib "github.com/cloudogu/k8s-debug-mode-cr-lib/api/v1"
	"github.com/cloudogu/k8s-debug-mode-operator/internal/loglevel"
	"github.com/cloudogu/k8s-dogu-lib/v3/api/v3beta1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	reconcilerTimeoutInSec = 60
	phaseErrorString       = "ERROR failed to set phase %s: %w"
	conditionErrorString   = "ERROR failed to set condition %s: %w"
)

var (
	defLogger = ctrl.Log.WithName("debug-mode-operator")
)

// DebugModeReconciler reconciles a DebugMode object
type DebugModeReconciler struct {
	debugModeInterface  debugModeInterface
	doguInterface       doguInterface
	configMapInterface  configurationMap
	doguLogLevelHandler LogLevelHandler
}

func NewDebugModeReconciler(debugModeInterface debugModeInterface,
	doguInterface doguInterface,
	configMapInterface configurationMap,
	doguLogLevelHandler LogLevelHandler) *DebugModeReconciler {
	return &DebugModeReconciler{
		debugModeInterface:  debugModeInterface,
		doguInterface:       doguInterface,
		configMapInterface:  configMapInterface,
		doguLogLevelHandler: doguLogLevelHandler,
	}
}

// +kubebuilder:rbac:groups=k8s.cloudogu.com.k8s.cloudogu.com,resources=debugmodes,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=k8s.cloudogu.com.k8s.cloudogu.com,resources=debugmodes/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=k8s.cloudogu.com.k8s.cloudogu.com,resources=debugmodes/finalizers,verbs=update

func (r *DebugModeReconciler) Reconcile(ctx context.Context, req ctrl.Request) (res ctrl.Result, err error) {
	logger := logging.FromContext(ctx)

	defer func() {
		logger.Info(fmt.Sprintf("Finished Reconcile %v : %v", res, err))
	}()

	cr, err := r.debugModeInterface.Get(ctx, req.Name, metav1.GetOptions{})
	if err != nil {
		if !apierrors.IsNotFound(err) {
			logger.Error(fmt.Sprintf("ERROR: failed to get CR with name %s, %v", req.Name, err))
			return ctrl.Result{}, ctrlclient.IgnoreNotFound(err)
		}
		cr = nil
	}
	logger.Info(fmt.Sprintf("Starting Reconcile for DebugMode: %v", cr))

	// nothing left to do, unless the deactivation timestamp was moved to the future to start the debug mode again
	if r.isCompleted(cr) && !r.isActive(cr) {
		var updateerror error
		_, updateerror = r.debugModeInterface.AddOrUpdateFailed(ctx, cr, false, "Debugmode completed successfully", "Failed")
		if updateerror != nil {
			return ctrl.Result{}, updateerror
		}
		return ctrl.Result{}, nil
	}

	result, err := r.applyDebugMode(ctx, cr)
	if err != nil {
		logger.Error(fmt.Sprintf("Reconciling failed: %v", err))
		if cr != nil {
			var updateError error
			cr, updateError = r.debugModeInterface.AddOrUpdateFailed(ctx, cr, true, err.Error(), "Failed")
			if updateError != nil {
				return ctrl.Result{}, updateError
			}
			_, updateError = r.debugModeInterface.UpdateStatusFailed(ctx, cr)
			if updateError != nil {
				return ctrl.Result{}, updateError
			}
		}

		return ctrl.Result{}, err
	}

	if cr != nil {
		_, updateError := r.debugModeInterface.AddOrUpdateFailed(ctx, cr, false, "Reconcilation Successfull", "Failed")
		if updateError != nil {
			return ctrl.Result{}, updateError
		}
	}

	return result, nil
}

func (r *DebugModeReconciler) applyDebugMode(ctx context.Context, cr *k8sCRLib.DebugMode) (ctrl.Result, error) {
	if cr == nil {
		return r.resetAfterDeletion(ctx)
	}

	stateMap, err := loadOrCreateStateMap(ctx, cr, r.configMapInterface)
	if err != nil {
		return ctrl.Result{}, err
	}

	if r.isActive(cr) {
		return r.activateDebugMode(ctx, cr, stateMap)
	}

	return r.deactivateDebugMode(ctx, cr, stateMap)
}

// resetAfterDeletion resets the dogus if the CR was deleted while the debug mode was still running.
func (r *DebugModeReconciler) resetAfterDeletion(ctx context.Context) (ctrl.Result, error) {
	stateMap, found, err := loadStateMap(ctx, r.configMapInterface)
	if err != nil {
		return ctrl.Result{}, err
	}

	if !found {
		logging.FromContext(ctx).Info("CR deleted and no stored log levels found - nothing to reset")
		return ctrl.Result{}, nil
	}

	return r.deactivateDebugMode(ctx, nil, stateMap)
}

func (r *DebugModeReconciler) activateDebugMode(ctx context.Context, cr *k8sCRLib.DebugMode, stateMap *StateMap) (ctrl.Result, error) {
	logger := logging.FromContext(ctx)
	logger.Info("Activate DebugMode")

	cr, err := r.debugModeInterface.UpdateStatusDebugModeSet(ctx, cr)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf(phaseErrorString, k8sCRLib.DebugModeStatusSet, err)
	}

	cr, err = r.debugModeInterface.AddOrUpdateLogLevelsSet(ctx, cr, false, "Activating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusSet))
	if err != nil {
		return ctrl.Result{}, fmt.Errorf(conditionErrorString, k8sCRLib.DebugModeStatusSet, err)
	}

	change := false
	targetLevel, err := loglevel.CreateLogLevelFromString(cr.Spec.TargetLogLevel)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("ERROR: invalid target log level %s", cr.Spec.TargetLogLevel)
	}

	change, err = r.iterateElementsForDebugMode(ctx, true, stateMap, targetLevel, logger)
	if err != nil {
		return ctrl.Result{}, err
	}

	if change {
		// Trigger reconcile with timeout
		logger.Info(fmt.Sprintf("Change detected - reconcile in %d seconds", reconcilerTimeoutInSec))
		return ctrl.Result{RequeueAfter: reconcilerTimeoutInSec * time.Second}, nil
	}

	logger.Info(fmt.Sprintf("Done setting debug mode - reconcile at %s", cr.Spec.DeactivateTimestamp))

	cr, err = r.debugModeInterface.AddOrUpdateLogLevelsSet(ctx, cr, true, "Debug-Mode set for all supported dogus", string(k8sCRLib.DebugModeStatusSet))
	if err != nil {
		return ctrl.Result{}, fmt.Errorf(conditionErrorString, k8sCRLib.DebugModeStatusSet, err)
	}
	cr, err = r.debugModeInterface.UpdateStatusWaitForRollback(ctx, cr)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf(phaseErrorString, k8sCRLib.DebugModeStatusWaitForRollback, err)
	}

	// there were no log level changes, so we wait for the debugMode to end
	return ctrl.Result{RequeueAfter: time.Until(cr.Spec.DeactivateTimestamp.Time)}, nil
}

func (r *DebugModeReconciler) activateDebugModeForDogu(ctx context.Context, dogu *v3beta1.Dogu, stateMap *StateMap, targetLogLevel loglevel.LogLevel, logger logging.Logger) (bool, error) {
	kind := r.doguLogLevelHandler.Kind(dogu)
	e := r.doguLogLevelHandler.CheckSupport(dogu)
	if e != nil {
		logger.Warn(fmt.Sprintf("Skip raising log level for %s '%s': %v", kind, dogu.Name, e))
		return false, nil
	}

	key := fmt.Sprintf("%s.%s", kind, dogu.Name)
	logLevel, e := r.doguLogLevelHandler.GetLogLevel(ctx, dogu)
	if e != nil {
		return false, fmt.Errorf("ERROR: Failed to get LogLevel for %s %s: %w", kind, dogu.Name, e)
	}

	originalLevel, stored := stateMap.getValueFromMap(key)

	logger.Info(fmt.Sprintf("Loglevel for %s '%s' - current:%q - cr-state: %q", kind, dogu.Name, logLevel, originalLevel))

	// this is the first time this dogu is checked -> store current level in configMap
	if !stored {
		logger.Info(fmt.Sprintf("Update state map for %s '%s': %q", kind, dogu.Name, logLevel))
		e = stateMap.updateStateMap(ctx, key, logLevel)
		if e != nil {
			return false, fmt.Errorf("ERROR: failed to update configmap for %s with level: %q :%w", key, logLevel, e)
		}
	}

	return r.changeLogLevel(ctx, dogu, logLevel, r.doguLogLevelHandler.RaisedLogLevel(dogu, logLevel, targetLogLevel), logger)
}

// changeLogLevel sets the wanted log level if it differs from the current one, and returns whether it was changed.
func (r *DebugModeReconciler) changeLogLevel(ctx context.Context, dogu *v3beta1.Dogu, currentLevel string, wantedLevel string, logger logging.Logger) (bool, error) {
	// compare exactly, so that the original value is restored even if it only differs in case
	if currentLevel == wantedLevel {
		return false, nil
	}

	logger.Info(fmt.Sprintf("Change loglevel for '%s': from %q to %q", dogu.Name, currentLevel, wantedLevel))
	err := r.doguLogLevelHandler.SetLogLevel(ctx, dogu, wantedLevel)
	if err != nil {
		return false, fmt.Errorf("ERROR: failed to set log level %q for %s: %s :%w", wantedLevel, r.doguLogLevelHandler.Kind(dogu), dogu.Name, err)
	}

	return true, nil
}

func (r *DebugModeReconciler) deactivateDebugMode(ctx context.Context, cr *k8sCRLib.DebugMode, stateMap *StateMap) (ctrl.Result, error) {
	logger := logging.FromContext(ctx)
	logger.Info("Deactivate DebugMode")
	var err error
	var targetLevel loglevel.LogLevel
	// if the CR is deleted, the status must not be set
	if cr != nil {
		cr, err = r.debugModeInterface.UpdateStatusRollback(ctx, cr)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf(phaseErrorString, k8sCRLib.DebugModeStatusRollback, err)
		}

		cr, err = r.debugModeInterface.AddOrUpdateLogLevelsSet(ctx, cr, false, "Deactivating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusRollback))
		if err != nil {
			return ctrl.Result{}, fmt.Errorf(conditionErrorString, k8sCRLib.DebugModeStatusRollback, err)
		}

		targetLevel, err = loglevel.CreateLogLevelFromString(cr.Spec.TargetLogLevel)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("ERROR: invalid target log level %s", cr.Spec.TargetLogLevel)
		}
	}
	change := false

	change, err = r.iterateElementsForDebugMode(ctx, false, stateMap, targetLevel, logger)
	if err != nil {
		return ctrl.Result{}, err
	}

	if change {
		// Trigger reconcile with timeout
		logger.Info(fmt.Sprintf("Change detected - reconcile in %d seconds", reconcilerTimeoutInSec))
		return ctrl.Result{RequeueAfter: reconcilerTimeoutInSec * time.Second}, nil
	}

	// the current statemap stores the values of this debugmode - if the debug mode is deactivated, the statemap is no longer needed
	destroy, err := stateMap.Destroy(ctx)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("ERROR failed to delete configmap: %w", err)
	}
	if destroy {
		logger.Debug("StateMap deleted")
	}

	// if the CR is deleted, the status must not be set
	if cr != nil {
		logger.Info(fmt.Sprintf("Done unsetting debug mode - reconcile at %s", cr.Spec.DeactivateTimestamp))
		cr, err = r.debugModeInterface.AddOrUpdateLogLevelsSet(ctx, cr, false, "Debug-Mode deactivated", string(k8sCRLib.DebugModeStatusCompleted))
		if err != nil {
			return ctrl.Result{}, fmt.Errorf(conditionErrorString, k8sCRLib.DebugModeStatusCompleted, err)
		}
		_, err = r.debugModeInterface.UpdateStatusCompleted(ctx, cr)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf(phaseErrorString, k8sCRLib.DebugModeStatusCompleted, err)
		}
	}
	// there were no log level changes, so we wait for the debugMode to end
	return ctrl.Result{}, nil
}

func (r *DebugModeReconciler) deactivateDebugModeForDogu(ctx context.Context, dogu *v3beta1.Dogu, stateMap *StateMap, logger logging.Logger) (bool, error) {
	kind := r.doguLogLevelHandler.Kind(dogu)
	key := fmt.Sprintf("%s.%s", kind, dogu.Name)
	originalLevel, stored := stateMap.getValueFromMap(key)
	if !stored {
		logger.Warn(fmt.Sprintf("Skip resetting log level for %s '%s': no stored log level", kind, dogu.Name))
		return false, nil
	}

	// older versions stored UNKNOWN if they could not determine the original level -> fall back to the default of the dogu
	if originalLevel == loglevel.LevelUnknown.String() {
		logger.Warn(fmt.Sprintf("Original log level for %s '%s' is unknown - reset to default", kind, dogu.Name))
		originalLevel = ""
	}

	logLevel, e := r.doguLogLevelHandler.GetLogLevel(ctx, dogu)
	if e != nil {
		return false, fmt.Errorf("ERROR: Failed to get LogLevel for %s %s: %w", kind, dogu.Name, e)
	}

	logger.Info(fmt.Sprintf("Loglevel for %s '%s' - current:%q - cr-state: %q", kind, dogu.Name, logLevel, originalLevel))

	return r.changeLogLevel(ctx, dogu, logLevel, originalLevel, logger)
}

func (r *DebugModeReconciler) isActive(debugCR *k8sCRLib.DebugMode) bool {
	if debugCR == nil {
		defLogger.Info(fmt.Sprintf("CR deleted, active: %t", false))
		return false
	}
	if debugCR.DeletionTimestamp != nil {
		defLogger.Info(fmt.Sprintf("CR marked for deletion, active: %s: %t", debugCR.DeletionTimestamp, false))
	}
	after := debugCR.Spec.DeactivateTimestamp.After(time.Now())
	defLogger.Info(fmt.Sprintf("Check if active: %s: %t", debugCR.Spec.DeactivateTimestamp, after))
	return after
}

func (r *DebugModeReconciler) isCompleted(debugCR *k8sCRLib.DebugMode) bool {
	if debugCR == nil {
		defLogger.Info(fmt.Sprintf("CR deleted, completed: %t", false))
		return false
	}
	for _, cond := range debugCR.Status.Conditions {
		if cond.Reason == string(k8sCRLib.DebugModeStatusCompleted) {
			return true
		}
	}
	return false
}

func (r *DebugModeReconciler) iterateElementsForDebugMode(ctx context.Context, activate bool, stateMap *StateMap, targetLogLevel loglevel.LogLevel, logger logging.Logger) (bool, error) {
	doguChange, err := r.iterateDogusForDebugMode(ctx, activate, stateMap, targetLogLevel, logger)
	if err != nil {
		return doguChange, fmt.Errorf("ERROR failed to iterate dogus: %w", err)
	}

	return doguChange, nil
}

func (r *DebugModeReconciler) iterateDogusForDebugMode(ctx context.Context, activate bool, stateMap *StateMap, targetLogLevel loglevel.LogLevel, logger logging.Logger) (bool, error) {
	change := false
	// Dogus
	doguList, err := r.doguInterface.List(ctx, metav1.ListOptions{})
	if err != nil {
		return false, fmt.Errorf("ERROR: Failed to list dogus: %w", err)
	}
	if doguList == nil {
		return false, nil
	}

	var errs []error
	for i := range doguList.Items {
		dogu := &doguList.Items[i]
		var doguChange bool
		if activate {
			doguChange, err = r.activateDebugModeForDogu(ctx, dogu, stateMap, targetLogLevel, logger)
		} else {
			doguChange, err = r.deactivateDebugModeForDogu(ctx, dogu, stateMap, logger)
		}
		change = change || doguChange
		if err != nil {
			errs = append(errs, err)
		}
	}

	return change, errors.Join(errs...)
}

// SetupWithManager sets up the controller with the Manager.
func (r *DebugModeReconciler) SetupWithManager(mgr controllerManager) error {
	controllerOptions := mgr.GetControllerOptions()
	options := controller.TypedOptions[reconcile.Request]{
		SkipNameValidation: controllerOptions.SkipNameValidation,
		RecoverPanic:       controllerOptions.RecoverPanic,
	}
	return ctrl.NewControllerManagedBy(mgr).
		WithEventFilter(predicate.GenerationChangedPredicate{}).
		WithOptions(options).
		For(&k8sCRLib.DebugMode{}).
		Complete(r)
}
