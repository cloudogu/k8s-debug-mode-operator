package controller

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	k8sCRLib "github.com/cloudogu/k8s-debug-mode-cr-lib/api/v1"
	"github.com/cloudogu/k8s-debug-mode-operator/internal/loglevel"
	"github.com/cloudogu/k8s-dogu-lib/v3/api/v3beta1"
	"github.com/cloudogu/k8s-dogu-lib/v3/client/fake"
	"github.com/go-logr/logr/funcr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/config"
)

func Test_DebugModeReconciler_New(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		// when
		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		// then
		assert.NotNil(t, dmc)
	})
}

func Test_DebugModeReconciler_isActive(t *testing.T) {
	t.Run("success active", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
			},
		}
		// when
		active := dmc.isActive(cr)

		// then
		assert.True(t, active)

	})
	t.Run("success inactive", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(-5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
			},
		}
		// when
		active := dmc.isActive(cr)

		// then
		assert.False(t, active)

	})
	t.Run("success no deactivationtimestamp", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		cr := &k8sCRLib.DebugMode{}
		// when
		active := dmc.isActive(cr)

		// then
		assert.False(t, active)

	})
	t.Run("success no no cr", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		// when
		active := dmc.isActive(nil)

		// then
		assert.False(t, active)

	})
	t.Run("success inactive with deletionTimestamp", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deletionTime := metav1.NewTime(time.Now().Add(-5 * time.Minute))

		cr := &k8sCRLib.DebugMode{
			ObjectMeta: metav1.ObjectMeta{
				DeletionTimestamp: &deletionTime,
			},
		}
		// when
		active := dmc.isActive(cr)

		// then
		assert.False(t, active)

	})
}

func Test_DebugModeReconciler_ActivateDebugMode(t *testing.T) {
	ctx := t.Context()
	t.Run("success active", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)
		doguLevelHandler.EXPECT().Kind(mock.Anything).Return("dogu")

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusDebugModeSet(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusSet),
				Message:            "Activating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Activating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusSet)).Return(crWithState2, nil)

		// - iterate dogu list

		doguList := &v3beta1.DoguList{
			Items: []v3beta1.Dogu{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguA",
						Namespace: "ecosystem",
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguB",
						Namespace: "ecosystem",
					},
				},
			},
		}

		doguClient.EXPECT().List(ctx, metav1.ListOptions{}).Return(doguList, nil)

		// - doguA
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[0]).Return("INFO", nil)

		cm = &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "INFO",
			},
		}

		configMapClient.EXPECT().Update(ctx, cm, metav1.UpdateOptions{}).Return(cm, nil).Once()

		// - set log level
		doguLevelHandler.EXPECT().SetLogLevel(ctx, &doguList.Items[0], "DEBUG").Return(nil)

		// - doguB
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[1]).Return("WARN", nil)
		cm2 := cm.DeepCopy()
		cm2.Data["dogu.doguB"] = "WARN"
		configMapClient.EXPECT().Update(ctx, cm2, metav1.UpdateOptions{}).Return(cm2, nil).Once()

		// - set log level
		doguLevelHandler.EXPECT().SetLogLevel(ctx, &doguList.Items[1], "DEBUG").Return(nil)

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, false, "Reconcilation Successfull", "Failed").Return(cr, nil).Once()

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: reconcilerTimeoutInSec * time.Second}, reconcile)
		assert.NoError(t, err)
	})
	t.Run("success active with already set debug mode", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)
		doguLevelHandler.EXPECT().Kind(mock.Anything).Return("dogu")

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusDebugModeSet(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusSet),
				Message:            "Activating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Activating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusSet)).Return(crWithState2, nil).Once()

		// - iterate dogu list

		doguList := &v3beta1.DoguList{
			Items: []v3beta1.Dogu{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguA",
						Namespace: "ecosystem",
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguB",
						Namespace: "ecosystem",
					},
				},
			},
		}

		doguClient.EXPECT().List(ctx, metav1.ListOptions{}).Return(doguList, nil)

		// - doguA
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[0]).Return("DEBUG", nil)

		cm = &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "DEBUG",
			},
		}

		configMapClient.EXPECT().Update(ctx, cm, metav1.UpdateOptions{}).Return(cm, nil).Once()

		// - doguB
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[1]).Return("DEBUG", nil)
		cm2 := cm.DeepCopy()
		cm2.Data["dogu.doguB"] = "DEBUG"
		configMapClient.EXPECT().Update(ctx, cm2, metav1.UpdateOptions{}).Return(cm2, nil).Once()

		// - all levels should be set to debug - so the mode is done.
		// - update condition
		crWithState3 := crWithState2.DeepCopy()
		crWithState3.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "true",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusSet),
				Message:            "Debug-Mode set for all supported dogus",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState2, true, "Debug-Mode set for all supported dogus", string(k8sCRLib.DebugModeStatusSet)).Return(crWithState3, nil).Once()

		crWithState4 := crWithState3.DeepCopy()
		crWithState4.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusWaitForRollback(ctx, crWithState3).Return(crWithState4, nil)

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, false, "Reconcilation Successfull", "Failed").Return(cr, nil).Once()

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		// the timestamp differs from run to run - it is impossible to test the correct result
		assert.NotNil(t, reconcile)
		assert.NoError(t, err)
	})
	t.Run("error setting first phase active", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)

		configMapClient := newMockConfigurationMap(t)
		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusDebugModeSet(ctx, cr).Return(crWithState1, assert.AnError)

		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "Failed",
		}

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, true, mock.Anything, "Failed").Return(cr, nil).Once()

		debugModeClient.EXPECT().UpdateStatusFailed(ctx, cr).Return(crWithState1, nil)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)

	})
	t.Run("error setting first condition active", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)

		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusDebugModeSet(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusSet),
				Message:            "Activating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Activating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusSet)).Return(crWithState2, assert.AnError)

		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "Failed",
		}

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, true, mock.Anything, "Failed").Return(cr, nil).Once()

		debugModeClient.EXPECT().UpdateStatusFailed(ctx, cr).Return(crWithState1, nil)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)

	})
	t.Run("error creating log level from spec active", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)

		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "invalid",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusDebugModeSet(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusSet),
				Message:            "Activating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Activating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusSet)).Return(crWithState2, nil)

		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "Failed",
		}

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, true, mock.Anything, "Failed").Return(cr, nil).Once()

		debugModeClient.EXPECT().UpdateStatusFailed(ctx, cr).Return(crWithState1, nil)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)
	})
	t.Run("success active with already set debug mode", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)

		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)
		doguLevelHandler.EXPECT().Kind(mock.Anything).Return("dogu")

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusDebugModeSet(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusSet),
				Message:            "Activating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Activating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusSet)).Return(crWithState2, nil).Once()

		// - iterate dogu list

		doguList := &v3beta1.DoguList{
			Items: []v3beta1.Dogu{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguA",
						Namespace: "ecosystem",
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguB",
						Namespace: "ecosystem",
					},
				},
			},
		}

		doguClient.EXPECT().List(ctx, metav1.ListOptions{}).Return(doguList, nil)

		// - doguA
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[0]).Return("DEBUG", nil)

		cm = &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "DEBUG",
			},
		}

		configMapClient.EXPECT().Update(ctx, cm, metav1.UpdateOptions{}).Return(cm, nil).Once()

		// - doguB
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[1]).Return("DEBUG", nil)
		cm2 := cm.DeepCopy()
		cm2.Data["dogu.doguB"] = "DEBUG"
		configMapClient.EXPECT().Update(ctx, cm2, metav1.UpdateOptions{}).Return(cm2, nil).Once()

		// - all levels should be set to debug - so the mode is done.
		// - update condition
		crWithState3 := crWithState2.DeepCopy()
		crWithState3.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "true",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusSet),
				Message:            "Debug-Mode set for all supported dogus",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState2, true, "Debug-Mode set for all supported dogus", string(k8sCRLib.DebugModeStatusSet)).Return(crWithState3, assert.AnError).Once()

		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "Failed",
		}

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, true, mock.Anything, "Failed").Return(cr, nil).Once()

		debugModeClient.EXPECT().UpdateStatusFailed(ctx, cr).Return(crWithState1, nil)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)

	})
	t.Run("success active with already set debug mode", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)

		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)
		doguLevelHandler.EXPECT().Kind(mock.Anything).Return("dogu")

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusDebugModeSet(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusSet),
				Message:            "Activating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Activating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusSet)).Return(crWithState2, nil).Once()

		// - iterate dogu list

		doguList := &v3beta1.DoguList{
			Items: []v3beta1.Dogu{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguA",
						Namespace: "ecosystem",
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguB",
						Namespace: "ecosystem",
					},
				},
			},
		}

		doguClient.EXPECT().List(ctx, metav1.ListOptions{}).Return(doguList, nil)

		// - doguA
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[0]).Return("DEBUG", nil)

		cm = &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "DEBUG",
			},
		}

		configMapClient.EXPECT().Update(ctx, cm, metav1.UpdateOptions{}).Return(cm, nil).Once()

		// - doguB
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[1]).Return("DEBUG", nil)
		cm2 := cm.DeepCopy()
		cm2.Data["dogu.doguB"] = "DEBUG"
		configMapClient.EXPECT().Update(ctx, cm2, metav1.UpdateOptions{}).Return(cm2, nil).Once()

		// - all levels should be set to debug - so the mode is done.
		// - update condition
		crWithState3 := crWithState2.DeepCopy()
		crWithState3.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "true",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusSet),
				Message:            "Debug-Mode set for all supported dogus",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState2, true, "Debug-Mode set for all supported dogus", string(k8sCRLib.DebugModeStatusSet)).Return(crWithState3, nil).Once()

		crWithState4 := crWithState3.DeepCopy()
		crWithState4.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusWaitForRollback(ctx, crWithState3).Return(crWithState4, assert.AnError)

		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "Failed",
		}

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, true, mock.Anything, "Failed").Return(cr, nil).Once()

		debugModeClient.EXPECT().UpdateStatusFailed(ctx, cr).Return(crWithState1, nil)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)
	})
	t.Run("error getting debuglist in active", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)

		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusDebugModeSet(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusSet),
				Message:            "Activating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Activating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusSet)).Return(crWithState2, nil)

		// - iterate dogu list

		doguList := &v3beta1.DoguList{
			Items: []v3beta1.Dogu{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguA",
						Namespace: "ecosystem",
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguB",
						Namespace: "ecosystem",
					},
				},
			},
		}

		doguClient.EXPECT().List(ctx, metav1.ListOptions{}).Return(doguList, assert.AnError)

		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "Failed",
		}

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, true, mock.Anything, "Failed").Return(cr, nil).Once()

		debugModeClient.EXPECT().UpdateStatusFailed(ctx, cr).Return(crWithState1, nil)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)
	})
	t.Run("raises the other dogus and reports all errors if single dogus fail", func(t *testing.T) {
		errRead, errStore, errWrite := errors.New("read failed"), errors.New("store failed"), errors.New("write failed")
		cluster := &debugModeCluster{
			cr:        debugModeEndingIn(time.Hour),
			doguNames: []string{"cas", "ldap", "postfix", "redmine", "scm"},
			levels:    map[string]string{"cas": "INFO", "ldap": "INFO", "postfix": "WARN", "redmine": "INFO", "scm": "ERROR"},
			// redmine was stored by an earlier run
			state:          map[string]string{"dogu.redmine": "ERROR"},
			getLevelErrs:   map[string]error{"cas": errRead},
			storeLevelErrs: map[string]error{"ldap": errStore},
			setLevelErrs:   map[string]error{"postfix": errWrite},
		}

		_, err := cluster.reconcile(t)

		for _, expected := range []error{errRead, errStore, errWrite} {
			require.ErrorIs(t, err, expected)
			assert.Contains(t, cluster.failedMessage, expected.Error())
		}
		assert.Equal(t, k8sCRLib.DebugModeStatusFailed, cluster.cr.Status.Phase)
		assert.Equal(t, map[string]string{"cas": "INFO", "ldap": "INFO", "postfix": "WARN", "redmine": "DEBUG", "scm": "DEBUG"}, cluster.levels)
		assert.Equal(t, map[string]string{"dogu.postfix": "WARN", "dogu.redmine": "ERROR", "dogu.scm": "ERROR"}, cluster.state)
	})
	t.Run("stores the original log levels unchanged", func(t *testing.T) {
		cluster := &debugModeCluster{
			cr:        debugModeEndingIn(time.Hour),
			doguNames: []string{"cas", "ldap", "scm"},
			levels:    map[string]string{"cas": "", "ldap": "INFO", "scm": "TRACE"},
			// older versions stored UNKNOWN
			state: map[string]string{"dogu.ldap": "UNKNOWN"},
		}

		// the second run must not overwrite the stored levels with the raised ones
		for range 2 {
			_, err := cluster.reconcile(t)
			require.NoError(t, err)
		}

		assert.Equal(t, map[string]string{"cas": "DEBUG", "ldap": "DEBUG", "scm": "DEBUG"}, cluster.levels)
		assert.Equal(t, map[string]string{"dogu.cas": "", "dogu.ldap": "UNKNOWN", "dogu.scm": "TRACE"}, cluster.state)
		assert.Equal(t, k8sCRLib.DebugModeStatusWaitForRollback, cluster.cr.Status.Phase)
	})
	t.Run("aborts without changes if the state cannot be created", func(t *testing.T) {
		cluster := &debugModeCluster{
			cr:             debugModeEndingIn(time.Hour),
			doguNames:      []string{"cas"},
			levels:         map[string]string{"cas": "INFO"},
			createStateErr: assert.AnError,
		}

		_, err := cluster.reconcile(t)

		require.ErrorIs(t, err, assert.AnError)
		assert.Equal(t, k8sCRLib.DebugModeStatusFailed, cluster.cr.Status.Phase)
		assert.Equal(t, "INFO", cluster.levels["cas"])
	})
}

func Test_DebugModeReconciler_DeactivateDebugMode(t *testing.T) {
	ctx := t.Context()
	t.Run("success deactive", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)

		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)
		doguLevelHandler.EXPECT().Kind(mock.Anything).Return("dogu")

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(-5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "INFO",
				"dogu.doguB": "WARN",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusRollback(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusRollback),
				Message:            "Deactivating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Deactivating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusRollback)).Return(crWithState2, nil)

		// - iterate dogu list

		doguList := &v3beta1.DoguList{
			Items: []v3beta1.Dogu{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguA",
						Namespace: "ecosystem",
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguB",
						Namespace: "ecosystem",
					},
				},
			},
		}

		doguClient.EXPECT().List(ctx, metav1.ListOptions{}).Return(doguList, nil)

		// - doguA
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[0]).Return("DEBUG", nil).Once()

		// - set log level
		doguLevelHandler.EXPECT().SetLogLevel(ctx, &doguList.Items[0], "INFO").Return(nil).Once()

		// - doguB
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[1]).Return("DEBUG", nil)

		// - set log level
		doguLevelHandler.EXPECT().SetLogLevel(ctx, &doguList.Items[1], "WARN").Return(nil)

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, false, "Reconcilation Successfull", "Failed").Return(cr, nil).Once()

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: reconcilerTimeoutInSec * time.Second}, reconcile)
		assert.NoError(t, err)
	})
	t.Run("success deactive on deleted CR", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)

		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)
		doguLevelHandler.EXPECT().Kind(mock.Anything).Return("dogu")

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		notFoundErr := apierrors.NewNotFound(
			schema.GroupResource{
				Group:    "example.com",
				Resource: "myresources",
			},
			request.Name,
		)

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(nil, notFoundErr)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "INFO",
				"dogu.doguB": "WARN",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - iterate dogu list

		doguList := &v3beta1.DoguList{
			Items: []v3beta1.Dogu{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguA",
						Namespace: "ecosystem",
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguB",
						Namespace: "ecosystem",
					},
				},
			},
		}

		doguClient.EXPECT().List(ctx, metav1.ListOptions{}).Return(doguList, nil)

		// - doguA
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[0]).Return("DEBUG", nil).Once()

		// - set log level
		doguLevelHandler.EXPECT().SetLogLevel(ctx, &doguList.Items[0], "INFO").Return(nil).Once()

		// - doguB
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[1]).Return("DEBUG", nil)

		// - set log level
		doguLevelHandler.EXPECT().SetLogLevel(ctx, &doguList.Items[1], "WARN").Return(nil)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: reconcilerTimeoutInSec * time.Second}, reconcile)
		assert.NoError(t, err)
	})
	t.Run("success and complete deactive", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)

		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)
		doguLevelHandler.EXPECT().Kind(mock.Anything).Return("dogu")

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(-5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "INFO",
				"dogu.doguB": "WARN",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusRollback(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusRollback),
				Message:            "Deactivating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Deactivating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusRollback)).Return(crWithState2, nil)

		// - iterate dogu list

		doguList := &v3beta1.DoguList{
			Items: []v3beta1.Dogu{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguA",
						Namespace: "ecosystem",
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguB",
						Namespace: "ecosystem",
					},
				},
			},
		}

		doguClient.EXPECT().List(ctx, metav1.ListOptions{}).Return(doguList, nil)

		// - doguA
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[0]).Return("INFO", nil).Once()

		// - doguB
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[1]).Return("WARN", nil)

		// - delete config map
		configMapClient.EXPECT().Delete(ctx, "debugmode-state", metav1.DeleteOptions{}).Return(nil)

		// - all levels should be set to normal - so the mode is done.
		// - update condition
		crWithState3 := crWithState2.DeepCopy()
		crWithState3.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusCompleted),
				Message:            "Debug-Mode deactivated",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState2, false, "Debug-Mode deactivated", string(k8sCRLib.DebugModeStatusCompleted)).Return(crWithState3, nil).Once()

		crWithState4 := crWithState3.DeepCopy()
		crWithState4.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusCompleted(ctx, crWithState3).Return(crWithState4, nil)

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, false, "Reconcilation Successfull", "Failed").Return(cr, nil).Once()

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{}, reconcile)
		assert.NoError(t, err)
	})
	t.Run("error getting loglevel deactive", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)

		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(-5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "INFO",
				"dogu.doguB": "WARN",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusRollback(ctx, cr).Return(crWithState1, assert.AnError)

		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "Failed",
		}

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, true, mock.Anything, "Failed").Return(cr, nil).Once()

		debugModeClient.EXPECT().UpdateStatusFailed(ctx, cr).Return(crWithState1, nil)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)
	})
	t.Run("success deactive", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)

		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(-5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "INFO",
				"dogu.doguB": "WARN",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusRollback(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusRollback),
				Message:            "Deactivating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Deactivating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusRollback)).Return(crWithState2, assert.AnError)

		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "Failed",
		}

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, true, mock.Anything, "Failed").Return(cr, nil).Once()

		debugModeClient.EXPECT().UpdateStatusFailed(ctx, cr).Return(crWithState1, nil)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)
	})
	t.Run("error getting loglevel from string deactive", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)

		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(-5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "invalid",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "INFO",
				"dogu.doguB": "WARN",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusRollback(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusRollback),
				Message:            "Deactivating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Deactivating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusRollback)).Return(crWithState2, nil)

		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "Failed",
		}

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, true, mock.Anything, "Failed").Return(cr, nil).Once()

		debugModeClient.EXPECT().UpdateStatusFailed(ctx, cr).Return(crWithState1, nil)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)

	})
	t.Run("error iterating dogulist deactive", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)

		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(-5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "INFO",
				"dogu.doguB": "WARN",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusRollback(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusRollback),
				Message:            "Deactivating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Deactivating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusRollback)).Return(crWithState2, nil)

		// - iterate dogu list

		doguList := &v3beta1.DoguList{
			Items: []v3beta1.Dogu{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguA",
						Namespace: "ecosystem",
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguB",
						Namespace: "ecosystem",
					},
				},
			},
		}

		doguClient.EXPECT().List(ctx, metav1.ListOptions{}).Return(doguList, assert.AnError)

		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "Failed",
		}

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, true, mock.Anything, "Failed").Return(cr, nil).Once()

		debugModeClient.EXPECT().UpdateStatusFailed(ctx, cr).Return(crWithState1, nil)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)
	})
	t.Run("success and complete deactive", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)
		doguLevelHandler.EXPECT().Kind(mock.Anything).Return("dogu")

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(-5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "INFO",
				"dogu.doguB": "WARN",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusRollback(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusRollback),
				Message:            "Deactivating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Deactivating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusRollback)).Return(crWithState2, nil)

		// - iterate dogu list

		doguList := &v3beta1.DoguList{
			Items: []v3beta1.Dogu{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguA",
						Namespace: "ecosystem",
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguB",
						Namespace: "ecosystem",
					},
				},
			},
		}

		doguClient.EXPECT().List(ctx, metav1.ListOptions{}).Return(doguList, nil)

		// - doguA
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[0]).Return("INFO", nil).Once()

		// - doguB
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[1]).Return("WARN", nil)

		// - delete config map
		configMapClient.EXPECT().Delete(ctx, "debugmode-state", metav1.DeleteOptions{}).Return(assert.AnError)

		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "Failed",
		}

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, true, mock.Anything, "Failed").Return(cr, nil).Once()

		debugModeClient.EXPECT().UpdateStatusFailed(ctx, cr).Return(crWithState1, nil)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)
	})
	t.Run("error reseting state deactive", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)
		doguLevelHandler.EXPECT().Kind(mock.Anything).Return("dogu")

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(-5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "INFO",
				"dogu.doguB": "WARN",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusRollback(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusRollback),
				Message:            "Deactivating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Deactivating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusRollback)).Return(crWithState2, nil)

		// - iterate dogu list

		doguList := &v3beta1.DoguList{
			Items: []v3beta1.Dogu{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguA",
						Namespace: "ecosystem",
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguB",
						Namespace: "ecosystem",
					},
				},
			},
		}

		doguClient.EXPECT().List(ctx, metav1.ListOptions{}).Return(doguList, nil)

		// - doguA
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[0]).Return("INFO", nil).Once()

		// - doguB
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[1]).Return("WARN", nil)

		// - delete config map
		configMapClient.EXPECT().Delete(ctx, "debugmode-state", metav1.DeleteOptions{}).Return(nil)

		// - all levels should be set to normal - so the mode is done.
		// - update condition
		crWithState3 := crWithState2.DeepCopy()
		crWithState3.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusCompleted),
				Message:            "Debug-Mode deactivated",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState2, false, "Debug-Mode deactivated", string(k8sCRLib.DebugModeStatusCompleted)).Return(crWithState3, assert.AnError).Once()

		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "Failed",
		}

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, true, mock.Anything, "Failed").Return(cr, nil).Once()

		debugModeClient.EXPECT().UpdateStatusFailed(ctx, cr).Return(crWithState1, nil)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)
	})
	t.Run("error reseting state deactive", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)
		doguLevelHandler.EXPECT().Kind(mock.Anything).Return("dogu")

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(-5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "INFO",
				"dogu.doguB": "WARN",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusRollback(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusRollback),
				Message:            "Deactivating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Deactivating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusRollback)).Return(crWithState2, nil)

		// - iterate dogu list

		doguList := &v3beta1.DoguList{
			Items: []v3beta1.Dogu{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguA",
						Namespace: "ecosystem",
					},
				},
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "doguB",
						Namespace: "ecosystem",
					},
				},
			},
		}

		doguClient.EXPECT().List(ctx, metav1.ListOptions{}).Return(doguList, nil)

		// - doguA
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[0]).Return("INFO", nil).Once()

		// - doguB
		doguLevelHandler.EXPECT().GetLogLevel(ctx, &doguList.Items[1]).Return("WARN", nil)

		// - delete config map
		configMapClient.EXPECT().Delete(ctx, "debugmode-state", metav1.DeleteOptions{}).Return(nil)

		// - all levels should be set to normal - so the mode is done.
		// - update condition
		crWithState3 := crWithState2.DeepCopy()
		crWithState3.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusCompleted),
				Message:            "Debug-Mode deactivated",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState2, false, "Debug-Mode deactivated", string(k8sCRLib.DebugModeStatusCompleted)).Return(crWithState3, nil).Once()

		crWithState4 := crWithState3.DeepCopy()
		crWithState4.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusCompleted(ctx, crWithState3).Return(crWithState4, assert.AnError)

		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "Failed",
		}

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, true, mock.Anything, "Failed").Return(cr, nil).Once()

		debugModeClient.EXPECT().UpdateStatusFailed(ctx, cr).Return(crWithState1, nil)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)
	})
	t.Run("error getting cr", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(-5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "debug",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, assert.AnError)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)
	})
	t.Run("error on setting failed state", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		deactivationTime := time.Now().Add(-5 * time.Minute)

		cr := &k8sCRLib.DebugMode{
			Spec: k8sCRLib.DebugModeSpec{
				DeactivateTimestamp: metav1.NewTime(deactivationTime),
				TargetLogLevel:      "invalid",
			},
		}

		request := ctrl.Request{
			types.NamespacedName{
				Namespace: "ecosystem",
				Name:      "my_debug_mode",
			},
		}

		// - get cr from requst
		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)

		// - create new statemap
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: "debugmode-state",
			},
			Data: map[string]string{
				"dogu.doguA": "INFO",
				"dogu.doguB": "WARN",
			},
		}
		configMapClient.EXPECT().Get(ctx, "debugmode-state", metav1.GetOptions{}).Return(cm, nil)

		// - set status  SetDebugMode
		crWithState1 := cr.DeepCopy()
		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "SetDebugMode",
		}

		debugModeClient.EXPECT().UpdateStatusRollback(ctx, cr).Return(crWithState1, nil)

		// - update condition
		crWithState2 := crWithState1.DeepCopy()
		crWithState2.Status.Conditions = []metav1.Condition{
			{
				Type:               k8sCRLib.ConditionLogLevelSet,
				Status:             "false",
				ObservedGeneration: 0,
				LastTransitionTime: metav1.Time{},
				Reason:             string(k8sCRLib.DebugModeStatusRollback),
				Message:            "Deactivating Debug-Mode in progress",
			},
		}
		debugModeClient.EXPECT().AddOrUpdateLogLevelsSet(ctx, crWithState1, false, "Deactivating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusRollback)).Return(crWithState2, nil)

		crWithState1.Status = k8sCRLib.DebugModeStatus{
			Phase: "Failed",
		}

		debugModeClient.EXPECT().AddOrUpdateFailed(ctx, cr, true, mock.Anything, "Failed").Return(cr, nil).Once()

		debugModeClient.EXPECT().UpdateStatusFailed(ctx, cr).Return(crWithState1, assert.AnError)

		// when
		reconcile, err := dmc.Reconcile(ctx, request)

		assert.Equal(t, ctrl.Result{RequeueAfter: 0}, reconcile)
		assert.Error(t, err)

	})
	t.Run("resets the other dogus and keeps the state if single dogus fail", func(t *testing.T) {
		errRead, errWrite := errors.New("read failed"), errors.New("write failed")
		state := map[string]string{"dogu.cas": "INFO", "dogu.ldap": "WARN", "dogu.redmine": "ERROR"}
		cluster := &debugModeCluster{
			cr:           debugModeEndingIn(-time.Hour),
			doguNames:    []string{"cas", "ldap", "redmine"},
			levels:       map[string]string{"cas": "DEBUG", "ldap": "DEBUG", "redmine": "DEBUG"},
			state:        state,
			getLevelErrs: map[string]error{"cas": errRead},
			setLevelErrs: map[string]error{"ldap": errWrite},
		}

		_, err := cluster.reconcile(t)

		require.ErrorIs(t, err, errRead)
		require.ErrorIs(t, err, errWrite)
		assert.Equal(t, k8sCRLib.DebugModeStatusFailed, cluster.cr.Status.Phase)
		assert.Equal(t, map[string]string{"cas": "DEBUG", "ldap": "DEBUG", "redmine": "ERROR"}, cluster.levels)
		assert.Equal(t, state, cluster.state)
	})
	t.Run("restores the original log levels and skips dogus without a stored one", func(t *testing.T) {
		cluster := &debugModeCluster{
			cr:        debugModeEndingIn(-time.Hour),
			doguNames: []string{"cas", "installing", "ldap", "postfix", "scm"},
			levels:    map[string]string{"cas": "DEBUG", "ldap": "DEBUG", "postfix": "DEBUG", "scm": "DEBUG"},
			// cas had no log level, older versions stored UNKNOWN, postfix was not stored
			state: map[string]string{"dogu.cas": "", "dogu.ldap": "UNKNOWN", "dogu.scm": "TRACE"},
			// the config of a dogu does not exist until its installation is done
			getLevelErrs: map[string]error{"installing": errors.New("config not found")},
		}

		// the first run resets the log levels, the second one finds nothing left to do
		for range 2 {
			_, err := cluster.reconcile(t)
			require.NoError(t, err)
		}

		assert.Equal(t, map[string]string{"cas": "", "ldap": "", "postfix": "DEBUG", "scm": "TRACE"}, cluster.levels)
		assert.Equal(t, k8sCRLib.DebugModeStatusCompleted, cluster.cr.Status.Phase)
		assert.Nil(t, cluster.state)
	})
	for name, cr := range map[string]*k8sCRLib.DebugMode{"expired CR": debugModeEndingIn(-time.Hour), "deleted CR": nil} {
		t.Run("aborts without changes if the state cannot be read for "+name, func(t *testing.T) {
			state := map[string]string{"dogu.cas": "INFO"}
			cluster := &debugModeCluster{
				cr:          cr,
				doguNames:   []string{"cas"},
				levels:      map[string]string{"cas": "DEBUG"},
				state:       state,
				getStateErr: assert.AnError,
			}

			_, err := cluster.reconcile(t)

			require.ErrorIs(t, err, assert.AnError)
			assert.Equal(t, "DEBUG", cluster.levels["cas"])
			assert.Equal(t, state, cluster.state)
		})
	}
	t.Run("does nothing if a completed CR is deleted and the state is gone", func(t *testing.T) {
		cluster := &debugModeCluster{doguNames: []string{"cas"}, levels: map[string]string{"cas": "INFO"}}

		result, err := cluster.reconcile(t)

		require.NoError(t, err)
		assert.Equal(t, ctrl.Result{}, result)
		assert.Equal(t, "INFO", cluster.levels["cas"])
		assert.Nil(t, cluster.state)
	})
}

func Test_DebugModeReconciler_V3Dogus(t *testing.T) {
	t.Run("raises and restores the log levels of v2 and v3 dogus", func(t *testing.T) {
		original := map[string]map[string]string{
			"info":      {"mainLogLevel": "info", "other": "value"},
			"trace":     {"mainLogLevel": "trace"},
			"uppercase": {"mainLogLevel": "DEBUG"},
			"mixedcase": {"mainLogLevel": "Debug"},
			"unset":     {"other": "value"},
		}
		var dogus []runtime.Object
		for name, values := range original {
			dogus = append(dogus, v3Dogu(name, supportedDescriptor, values))
		}
		cluster := &debugModeCluster{
			cr:        debugModeEndingIn(time.Hour),
			doguNames: []string{"cas"},
			levels:    map[string]string{"cas": "WARN"},
			v3:        fake.NewSimpleClientset(dogus...),
		}

		// the second run must not overwrite the stored levels with the raised ones
		for range 2 {
			_, err := cluster.reconcile(t)
			require.NoError(t, err)
		}

		assert.Equal(t, k8sCRLib.DebugModeStatusWaitForRollback, cluster.cr.Status.Phase)
		assert.Equal(t, map[string]string{"cas": "DEBUG"}, cluster.levels)
		assert.Equal(t, map[string]map[string]string{
			"info":      {"mainLogLevel": "debug", "other": "value"},
			"trace":     {"mainLogLevel": "debug"},
			"uppercase": {"mainLogLevel": "debug"},
			"mixedcase": {"mainLogLevel": "debug"},
			"unset":     {"mainLogLevel": "debug", "other": "value"},
		}, cluster.mappedValues(t))
		assert.Equal(t, map[string]string{
			"dogu.cas":          "WARN",
			"dogu-v3.info":      "info",
			"dogu-v3.trace":     "trace",
			"dogu-v3.uppercase": "DEBUG",
			"dogu-v3.mixedcase": "Debug",
			"dogu-v3.unset":     "",
		}, cluster.state)

		cluster.cr.Spec.DeactivateTimestamp = metav1.NewTime(time.Now().Add(-time.Hour))
		for range 2 {
			_, err := cluster.reconcile(t)
			require.NoError(t, err)
		}

		assert.Equal(t, k8sCRLib.DebugModeStatusCompleted, cluster.cr.Status.Phase)
		assert.Equal(t, map[string]string{"cas": "WARN"}, cluster.levels)
		assert.Equal(t, original, cluster.mappedValues(t))
		assert.Nil(t, cluster.state)
	})
	t.Run("skips v3 dogus without support for the log level", func(t *testing.T) {
		original := map[string]map[string]string{
			"installing":  nil,
			"invalid":     {"mainLogLevel": "info"},
			"unsupported": {"mainLogLevel": "info"},
		}
		cluster := &debugModeCluster{
			cr:        debugModeEndingIn(time.Hour),
			doguNames: []string{"cas"},
			levels:    map[string]string{"cas": "INFO"},
			v3: fake.NewSimpleClientset(
				v3Dogu("installing", "", original["installing"]),
				v3Dogu("invalid", "{", original["invalid"]),
				v3Dogu("unsupported", `{"ConfigurableKeys":["other"]}`, original["unsupported"]),
			),
		}

		for range 2 {
			_, err := cluster.reconcile(t)
			require.NoError(t, err)
		}

		assert.Equal(t, k8sCRLib.DebugModeStatusWaitForRollback, cluster.cr.Status.Phase)
		assert.Equal(t, map[string]string{"cas": "DEBUG"}, cluster.levels)
		assert.Equal(t, original, cluster.mappedValues(t))
		assert.Equal(t, map[string]string{"dogu.cas": "INFO"}, cluster.state)
	})
	t.Run("logs a warning with the reason for skipped v3 dogus", func(t *testing.T) {
		cluster := &debugModeCluster{
			cr: debugModeEndingIn(time.Hour),
			v3: fake.NewSimpleClientset(v3Dogu("jenkins", `{"ConfigurableKeys":["other"]}`, nil)),
		}
		var messages []string
		logger := funcr.New(func(_, args string) { messages = append(messages, args) }, funcr.Options{})
		ctx := ctrl.LoggerInto(t.Context(), logger)

		_, err := NewDebugModeReconciler(cluster.debugModeClient(t), cluster.doguClient(t), cluster.configMapClient(t), cluster.logLevelHandler(t)).
			Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: "debug-mode"}})

		require.NoError(t, err)
		// the logger maps warnings to level -1
		assert.Contains(t, strings.Join(messages, "\n"), `"level"=-1 "msg"="Skip raising log level for dogu-v3 'jenkins': dogu descriptor does not name mainLogLevel as configurable key"`)
	})
	t.Run("resets v3 dogus even if the descriptor no longer supports the log level", func(t *testing.T) {
		cluster := &debugModeCluster{
			cr: debugModeEndingIn(-time.Hour),
			v3: fake.NewSimpleClientset(
				v3Dogu("missing", "", map[string]string{"mainLogLevel": "debug"}),
				v3Dogu("unsupported", `{"ConfigurableKeys":["other"]}`, map[string]string{"mainLogLevel": "debug"}),
			),
			state: map[string]string{"dogu-v3.missing": "warn", "dogu-v3.unsupported": "error"},
		}

		for range 2 {
			_, err := cluster.reconcile(t)
			require.NoError(t, err)
		}

		assert.Equal(t, k8sCRLib.DebugModeStatusCompleted, cluster.cr.Status.Phase)
		assert.Equal(t, map[string]map[string]string{
			"missing":     {"mainLogLevel": "warn"},
			"unsupported": {"mainLogLevel": "error"},
		}, cluster.mappedValues(t))
	})
	t.Run("does not transfer the log level of a v2 dogu to the migrated v3 dogu", func(t *testing.T) {
		cluster := &debugModeCluster{
			cr:        debugModeEndingIn(time.Hour),
			doguNames: []string{"cas"},
			levels:    map[string]string{"cas": "ERROR"},
		}
		_, err := cluster.reconcile(t)
		require.NoError(t, err)
		require.Equal(t, map[string]string{"dogu.cas": "ERROR"}, cluster.state)

		// the dogu is migrated while the debug mode is active
		cluster.doguNames = nil
		cluster.v3 = fake.NewSimpleClientset(v3Dogu("cas", supportedDescriptor, map[string]string{"mainLogLevel": "info"}))
		cluster.cr.Spec.DeactivateTimestamp = metav1.NewTime(time.Now().Add(-time.Hour))
		_, err = cluster.reconcile(t)

		require.NoError(t, err)
		assert.Equal(t, k8sCRLib.DebugModeStatusCompleted, cluster.cr.Status.Phase)
		assert.Equal(t, map[string]map[string]string{"cas": {"mainLogLevel": "info"}}, cluster.mappedValues(t))
	})
}

func Test_DebugModeReconciler_Reactivation(t *testing.T) {
	// completedCluster returns a cluster whose debug mode has been activated and has ended again.
	completedCluster := func(t *testing.T) *debugModeCluster {
		t.Helper()
		cluster := &debugModeCluster{
			cr:        debugModeEndingIn(time.Hour),
			doguNames: []string{"cas"},
			levels:    map[string]string{"cas": "WARN"},
			v3:        fake.NewSimpleClientset(v3Dogu("jenkins", supportedDescriptor, map[string]string{"mainLogLevel": "info"})),
		}
		cluster.reconcileTwice(t)
		cluster.cr.Spec.DeactivateTimestamp = metav1.NewTime(time.Now().Add(-time.Minute))
		cluster.reconcileTwice(t)
		require.Equal(t, k8sCRLib.DebugModeStatusCompleted, cluster.cr.Status.Phase)
		require.Equal(t, map[string]string{"cas": "WARN"}, cluster.levels)
		require.Nil(t, cluster.state)
		return cluster
	}

	t.Run("activates a completed debug mode again with a new timestamp", func(t *testing.T) {
		cluster := completedCluster(t)
		// the log levels were changed after the first run, so its values must not be restored
		cluster.levels["cas"] = "ERROR"
		cluster.v3 = fake.NewSimpleClientset(v3Dogu("jenkins", supportedDescriptor, map[string]string{"mainLogLevel": "warn"}))

		cluster.cr.Spec.DeactivateTimestamp = metav1.NewTime(time.Now().Add(time.Hour))
		cluster.reconcileTwice(t)

		assert.Equal(t, k8sCRLib.DebugModeStatusWaitForRollback, cluster.cr.Status.Phase)
		assert.Equal(t, map[string]string{"cas": "DEBUG"}, cluster.levels)
		assert.Equal(t, map[string]map[string]string{"jenkins": {"mainLogLevel": "debug"}}, cluster.mappedValues(t))
		assert.Equal(t, map[string]string{"dogu.cas": "ERROR", "dogu-v3.jenkins": "warn"}, cluster.state)

		cluster.cr.Spec.DeactivateTimestamp = metav1.NewTime(time.Now().Add(-time.Minute))
		cluster.reconcileTwice(t)

		assert.Equal(t, k8sCRLib.DebugModeStatusCompleted, cluster.cr.Status.Phase)
		assert.Equal(t, map[string]string{"cas": "ERROR"}, cluster.levels)
		assert.Equal(t, map[string]map[string]string{"jenkins": {"mainLogLevel": "warn"}}, cluster.mappedValues(t))
		assert.Nil(t, cluster.state)
	})
	t.Run("ignores a completed debug mode with an expired timestamp", func(t *testing.T) {
		cluster := completedCluster(t)
		cluster.levels["cas"] = "ERROR"
		before := cluster.cr.DeepCopy()

		result, err := cluster.reconcile(t)

		require.NoError(t, err)
		assert.Equal(t, ctrl.Result{}, result)
		assert.Equal(t, before, cluster.cr)
		assert.Equal(t, map[string]string{"cas": "ERROR"}, cluster.levels)
		assert.Nil(t, cluster.state)
	})
}

func Test_DebugModeReconciler_ReconcileFailedCondition(t *testing.T) {
	ctx := t.Context()
	request := ctrl.Request{NamespacedName: types.NamespacedName{Name: "my-debug-mode"}}

	t.Run("clears failed condition for completed debug mode", func(t *testing.T) {
		debugModeClient := newMockDebugModeInterface(t)
		configMapClient := newMockConfigurationMap(t)
		reconciler := NewDebugModeReconciler(debugModeClient, newMockDoguInterface(t), configMapClient, NewMockLogLevelHandler(t))
		cr := &k8sCRLib.DebugMode{Status: k8sCRLib.DebugModeStatus{Conditions: []metav1.Condition{{
			Type: k8sCRLib.ConditionLogLevelSet, Status: metav1.ConditionFalse, Reason: string(k8sCRLib.DebugModeStatusCompleted),
		}}}}

		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)
		debugModeClient.EXPECT().
			AddOrUpdateFailed(ctx, cr, false, "Debugmode completed successfully", "Failed").
			Return(cr, nil).
			Once()

		result, err := reconciler.Reconcile(ctx, request)

		assert.NoError(t, err)
		assert.Equal(t, ctrl.Result{}, result)
	})

	t.Run("returns error when clearing failed condition for completed debug mode fails", func(t *testing.T) {
		debugModeClient := newMockDebugModeInterface(t)
		configMapClient := newMockConfigurationMap(t)
		reconciler := NewDebugModeReconciler(debugModeClient, newMockDoguInterface(t), configMapClient, NewMockLogLevelHandler(t))
		cr := &k8sCRLib.DebugMode{Status: k8sCRLib.DebugModeStatus{Conditions: []metav1.Condition{{
			Type: k8sCRLib.ConditionLogLevelSet, Status: metav1.ConditionFalse, Reason: string(k8sCRLib.DebugModeStatusCompleted),
		}}}}

		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)
		debugModeClient.EXPECT().
			AddOrUpdateFailed(ctx, cr, false, "Debugmode completed successfully", "Failed").
			Return(nil, assert.AnError).
			Once()

		result, err := reconciler.Reconcile(ctx, request)

		assert.ErrorIs(t, err, assert.AnError)
		assert.Equal(t, ctrl.Result{}, result)
	})

	t.Run("returns error when setting failed condition fails", func(t *testing.T) {
		debugModeClient := newMockDebugModeInterface(t)
		configMapClient := newMockConfigurationMap(t)
		reconciler := NewDebugModeReconciler(debugModeClient, newMockDoguInterface(t), configMapClient, NewMockLogLevelHandler(t))
		cr := &k8sCRLib.DebugMode{Spec: k8sCRLib.DebugModeSpec{
			DeactivateTimestamp: metav1.NewTime(time.Now().Add(time.Minute)), TargetLogLevel: "debug",
		}}
		expectedMessage := "ERROR failed to set phase SetDebugMode: " + assert.AnError.Error()

		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)
		configMapClient.EXPECT().Get(ctx, DEFAULT_CM_NAME, metav1.GetOptions{}).Return(&corev1.ConfigMap{}, nil)
		debugModeClient.EXPECT().UpdateStatusDebugModeSet(ctx, cr).Return(nil, assert.AnError)
		debugModeClient.EXPECT().
			AddOrUpdateFailed(ctx, cr, true, expectedMessage, "Failed").
			Return(nil, apierrors.NewInternalError(assert.AnError)).
			Once()

		result, err := reconciler.Reconcile(ctx, request)

		assert.Error(t, err)
		assert.Equal(t, ctrl.Result{}, result)
	})

	t.Run("returns error when clearing failed condition after success fails", func(t *testing.T) {
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)
		reconciler := NewDebugModeReconciler(debugModeClient, doguClient, configMapClient, NewMockLogLevelHandler(t))
		cr := &k8sCRLib.DebugMode{Spec: k8sCRLib.DebugModeSpec{
			DeactivateTimestamp: metav1.NewTime(time.Now().Add(-time.Minute)), TargetLogLevel: "debug",
		}}
		crWithPhase := cr.DeepCopy()
		crWithPhase.Status.Phase = k8sCRLib.DebugModeStatusRollback
		crWithRollbackCondition := crWithPhase.DeepCopy()
		crWithRollbackCondition.Status.Conditions = []metav1.Condition{{
			Type: k8sCRLib.ConditionLogLevelSet, Status: metav1.ConditionFalse,
			Reason: string(k8sCRLib.DebugModeStatusRollback), Message: "Deactivating Debug-Mode in progress",
		}}
		crWithCompletedCondition := crWithRollbackCondition.DeepCopy()
		crWithCompletedCondition.Status.Conditions[0] = metav1.Condition{
			Type: k8sCRLib.ConditionLogLevelSet, Status: metav1.ConditionFalse,
			Reason: string(k8sCRLib.DebugModeStatusCompleted), Message: "Debug-Mode deactivated",
		}
		crCompleted := crWithCompletedCondition.DeepCopy()
		crCompleted.Status.Phase = k8sCRLib.DebugModeStatusCompleted
		stateMap := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: DEFAULT_CM_NAME}}

		debugModeClient.EXPECT().Get(ctx, request.Name, metav1.GetOptions{}).Return(cr, nil)
		configMapClient.EXPECT().Get(ctx, DEFAULT_CM_NAME, metav1.GetOptions{}).Return(stateMap, nil).Twice()
		debugModeClient.EXPECT().UpdateStatusRollback(ctx, cr).Return(crWithPhase, nil)
		debugModeClient.EXPECT().
			AddOrUpdateLogLevelsSet(ctx, crWithPhase, false, "Deactivating Debug-Mode in progress", string(k8sCRLib.DebugModeStatusRollback)).
			Return(crWithRollbackCondition, nil)
		doguClient.EXPECT().List(ctx, metav1.ListOptions{}).Return(&v3beta1.DoguList{}, nil)
		configMapClient.EXPECT().Delete(ctx, DEFAULT_CM_NAME, metav1.DeleteOptions{}).Return(nil)
		debugModeClient.EXPECT().
			AddOrUpdateLogLevelsSet(ctx, crWithRollbackCondition, false, "Debug-Mode deactivated", string(k8sCRLib.DebugModeStatusCompleted)).
			Return(crWithCompletedCondition, nil)
		debugModeClient.EXPECT().UpdateStatusCompleted(ctx, crWithCompletedCondition).Return(crCompleted, nil)
		debugModeClient.EXPECT().
			AddOrUpdateFailed(ctx, cr, false, "Reconcilation Successfull", "Failed").
			Return(nil, assert.AnError).
			Once()

		result, err := reconciler.Reconcile(ctx, request)

		assert.ErrorIs(t, err, assert.AnError)
		assert.Equal(t, ctrl.Result{}, result)
	})
}

func Test_DebugModeReconciler_Setup(t *testing.T) {
	t.Run("setupwithmananger", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		mgr := newMockControllerManager(t)
		controllerOptions := config.Controller{
			SkipNameValidation: nil,
			RecoverPanic:       nil,
		}
		mgr.EXPECT().GetControllerOptions().Return(controllerOptions)

		mgr.EXPECT().GetScheme().Return(&runtime.Scheme{})

		err := dmc.SetupWithManager(mgr)

		assert.Error(t, err)
	})
}

func Test_DebugModeReconciler_isCompleted(t *testing.T) {
	t.Run("success completed", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		cr := &k8sCRLib.DebugMode{
			Status: k8sCRLib.DebugModeStatus{Conditions: []metav1.Condition{
				{Reason: string(k8sCRLib.DebugModeStatusCompleted)},
			}},
		}
		// when
		completed := dmc.isCompleted(cr)

		// then
		assert.True(t, completed)

	})
	t.Run("not completed", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		cr := &k8sCRLib.DebugMode{
			Status: k8sCRLib.DebugModeStatus{Conditions: []metav1.Condition{
				{Reason: string(k8sCRLib.DebugModeStatusWaitForRollback)},
			}},
		}
		// when
		completed := dmc.isCompleted(cr)

		// then
		assert.False(t, completed)

	})
	t.Run("empty cr no status", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		cr := &k8sCRLib.DebugMode{}
		// when
		completed := dmc.isCompleted(cr)

		// then
		assert.False(t, completed)

	})
	t.Run("empty cr nil", func(t *testing.T) {
		// given
		debugModeClient := newMockDebugModeInterface(t)
		doguClient := newMockDoguInterface(t)
		configMapClient := newMockConfigurationMap(t)

		doguLevelHandler := newV2LogLevelHandler(t)

		dmc := NewDebugModeReconciler(
			debugModeClient,
			doguClient,
			configMapClient,
			doguLevelHandler,
		)

		// when
		completed := dmc.isCompleted(nil)

		// then
		assert.False(t, completed)

	})
}

// debugModeCluster simulates the parts of the cluster the reconciler works on,
// so that tests can compare the state before and after a reconcile.
type debugModeCluster struct {
	cr        *k8sCRLib.DebugMode
	doguNames []string
	levels    map[string]string
	// v3 holds the v3 dogus, nil if there are none. Their log level is part of the resource.
	v3 *fake.Clientset
	// state is the data of the state config map, nil if the config map does not exist.
	state map[string]string

	// errors by dogu name
	getLevelErrs   map[string]error
	storeLevelErrs map[string]error
	setLevelErrs   map[string]error

	getStateErr    error
	createStateErr error

	failedMessage string
}

func (c *debugModeCluster) reconcile(t *testing.T) (ctrl.Result, error) {
	t.Helper()
	reconciler := NewDebugModeReconciler(c.debugModeClient(t), c.doguClient(t), c.configMapClient(t), c.logLevelHandler(t))
	return reconciler.Reconcile(t.Context(), ctrl.Request{NamespacedName: types.NamespacedName{Name: "debug-mode"}})
}

// reconcileTwice changes the log levels in the first run and completes the phase in the second one.
func (c *debugModeCluster) reconcileTwice(t *testing.T) {
	t.Helper()
	for range 2 {
		_, err := c.reconcile(t)
		require.NoError(t, err)
	}
}

func (c *debugModeCluster) debugModeClient(t *testing.T) *mockDebugModeInterface {
	client := newMockDebugModeInterface(t)
	client.EXPECT().Get(mock.Anything, "debug-mode", mock.Anything).RunAndReturn(
		func(context.Context, string, metav1.GetOptions) (*k8sCRLib.DebugMode, error) {
			if c.cr == nil {
				return nil, apierrors.NewNotFound(schema.GroupResource{Resource: "debugmodes"}, "debug-mode")
			}
			return c.cr.DeepCopy(), nil
		}).Maybe()

	setPhase := func(phase k8sCRLib.StatusPhase) func(context.Context, *k8sCRLib.DebugMode) (*k8sCRLib.DebugMode, error) {
		return func(context.Context, *k8sCRLib.DebugMode) (*k8sCRLib.DebugMode, error) {
			c.cr.Status.Phase = phase
			return c.cr.DeepCopy(), nil
		}
	}
	client.EXPECT().UpdateStatusDebugModeSet(mock.Anything, mock.Anything).RunAndReturn(setPhase(k8sCRLib.DebugModeStatusSet)).Maybe()
	client.EXPECT().UpdateStatusWaitForRollback(mock.Anything, mock.Anything).RunAndReturn(setPhase(k8sCRLib.DebugModeStatusWaitForRollback)).Maybe()
	client.EXPECT().UpdateStatusRollback(mock.Anything, mock.Anything).RunAndReturn(setPhase(k8sCRLib.DebugModeStatusRollback)).Maybe()
	client.EXPECT().UpdateStatusCompleted(mock.Anything, mock.Anything).RunAndReturn(setPhase(k8sCRLib.DebugModeStatusCompleted)).Maybe()
	client.EXPECT().UpdateStatusFailed(mock.Anything, mock.Anything).RunAndReturn(setPhase(k8sCRLib.DebugModeStatusFailed)).Maybe()

	client.EXPECT().AddOrUpdateLogLevelsSet(mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).RunAndReturn(
		func(_ context.Context, _ *k8sCRLib.DebugMode, set bool, msg string, reason string) (*k8sCRLib.DebugMode, error) {
			status := metav1.ConditionFalse
			if set {
				status = metav1.ConditionTrue
			}
			meta.SetStatusCondition(&c.cr.Status.Conditions, metav1.Condition{
				Type: k8sCRLib.ConditionLogLevelSet, Status: status, Reason: reason, Message: msg,
			})
			return c.cr.DeepCopy(), nil
		}).Maybe()
	client.EXPECT().AddOrUpdateFailed(mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).RunAndReturn(
		func(_ context.Context, _ *k8sCRLib.DebugMode, failed bool, msg string, _ string) (*k8sCRLib.DebugMode, error) {
			c.failedMessage = ""
			if failed {
				c.failedMessage = msg
			}
			return c.cr.DeepCopy(), nil
		}).Maybe()
	return client
}

func (c *debugModeCluster) doguClient(t *testing.T) *mockDoguInterface {
	client := newMockDoguInterface(t)
	list := &v3beta1.DoguList{}
	for _, name := range c.doguNames {
		list.Items = append(list.Items, v3beta1.Dogu{ObjectMeta: metav1.ObjectMeta{Name: name}})
	}
	if c.v3 != nil {
		v3Dogus, err := c.v3.DoguV3beta1().Dogus("ecosystem").List(t.Context(), metav1.ListOptions{})
		require.NoError(t, err)
		list.Items = append(list.Items, v3Dogus.Items...)
	}
	client.EXPECT().List(mock.Anything, mock.Anything).Return(list, nil).Maybe()
	return client
}

func (c *debugModeCluster) logLevelHandlerV3() LogLevelHandler {
	if c.v3 == nil {
		return loglevel.NewDoguV3LogLevelHandler(nil)
	}
	return loglevel.NewDoguV3LogLevelHandler(c.v3.DoguV3beta1().Dogus("ecosystem"))
}

// mappedValues returns the mapped values of all v3 dogus by dogu name.
func (c *debugModeCluster) mappedValues(t *testing.T) map[string]map[string]string {
	t.Helper()
	dogus, err := c.v3.DoguV3beta1().Dogus("ecosystem").List(t.Context(), metav1.ListOptions{})
	require.NoError(t, err)
	values := map[string]map[string]string{}
	for _, dogu := range dogus.Items {
		values[dogu.Name] = dogu.Spec.MappedValues
	}
	return values
}

const supportedDescriptor = `{"ConfigurableKeys":["mainLogLevel"]}`

func v3Dogu(name string, descriptor string, mappedValues map[string]string) *v3beta1.Dogu {
	return &v3beta1.Dogu{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "ecosystem"},
		Spec:       v3beta1.DoguSpec{DoguApiVersion: v3beta1.DoguApiVersionV3, MappedValues: mappedValues},
		Status:     v3beta1.DoguStatus{Descriptor: descriptor},
	}
}

// newV2LogLevelHandler creates a mock that decides like the handler for v2 dogus, but has no log levels.
func newV2LogLevelHandler(t *testing.T) *MockLogLevelHandler {
	v2Handler := loglevel.NewDoguV2LogLevelHandler(nil)
	handler := NewMockLogLevelHandler(t)
	handler.EXPECT().CheckSupport(mock.Anything).RunAndReturn(v2Handler.CheckSupport).Maybe()
	handler.EXPECT().RaisedLogLevel(mock.Anything, mock.Anything, mock.Anything).RunAndReturn(v2Handler.RaisedLogLevel).Maybe()
	return handler
}

func (c *debugModeCluster) configMapClient(t *testing.T) *mockConfigurationMap {
	client := newMockConfigurationMap(t)
	configMap := func() *corev1.ConfigMap {
		cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: DEFAULT_CM_NAME}, Data: c.state}
		return cm.DeepCopy()
	}

	client.EXPECT().Get(mock.Anything, DEFAULT_CM_NAME, mock.Anything).RunAndReturn(
		func(context.Context, string, metav1.GetOptions) (*corev1.ConfigMap, error) {
			if c.getStateErr != nil {
				return nil, c.getStateErr
			}
			if c.state == nil {
				return nil, apierrors.NewNotFound(schema.GroupResource{Resource: "configmaps"}, DEFAULT_CM_NAME)
			}
			return configMap(), nil
		}).Maybe()
	client.EXPECT().Create(mock.Anything, mock.Anything, mock.Anything).RunAndReturn(
		func(context.Context, *corev1.ConfigMap, metav1.CreateOptions) (*corev1.ConfigMap, error) {
			if c.createStateErr != nil {
				return nil, c.createStateErr
			}
			c.state = map[string]string{}
			return configMap(), nil
		}).Maybe()
	client.EXPECT().Update(mock.Anything, mock.Anything, mock.Anything).RunAndReturn(
		func(_ context.Context, cm *corev1.ConfigMap, _ metav1.UpdateOptions) (*corev1.ConfigMap, error) {
			for name, err := range c.storeLevelErrs {
				if _, stored := cm.Data["dogu."+name]; stored {
					return nil, err
				}
			}
			c.state = cm.DeepCopy().Data
			return configMap(), nil
		}).Maybe()
	client.EXPECT().Delete(mock.Anything, DEFAULT_CM_NAME, mock.Anything).RunAndReturn(
		func(context.Context, string, metav1.DeleteOptions) error {
			c.state = nil
			return nil
		}).Maybe()
	return client
}

func (c *debugModeCluster) logLevelHandler(t *testing.T) LogLevelHandler {
	return loglevel.NewDoguLogLevelHandler(c.logLevelHandlerV2(t), c.logLevelHandlerV3())
}

func (c *debugModeCluster) logLevelHandlerV2(t *testing.T) *MockLogLevelHandler {
	handler := newV2LogLevelHandler(t)
	handler.EXPECT().Kind(mock.Anything).Return("dogu").Maybe()
	handler.EXPECT().GetLogLevel(mock.Anything, mock.Anything).RunAndReturn(
		func(_ context.Context, dogu *v3beta1.Dogu) (string, error) {
			name := dogu.Name
			if err := c.getLevelErrs[name]; err != nil {
				return "", err
			}
			return c.levels[name], nil
		}).Maybe()
	handler.EXPECT().SetLogLevel(mock.Anything, mock.Anything, mock.Anything).RunAndReturn(
		func(_ context.Context, dogu *v3beta1.Dogu, level string) error {
			name := dogu.Name
			if err := c.setLevelErrs[name]; err != nil {
				return err
			}
			c.levels[name] = level
			return nil
		}).Maybe()
	return handler
}

func debugModeEndingIn(d time.Duration) *k8sCRLib.DebugMode {
	return &k8sCRLib.DebugMode{
		ObjectMeta: metav1.ObjectMeta{Name: "debug-mode"},
		Spec: k8sCRLib.DebugModeSpec{
			DeactivateTimestamp: metav1.NewTime(time.Now().Add(d)),
			TargetLogLevel:      "DEBUG",
		},
	}
}
