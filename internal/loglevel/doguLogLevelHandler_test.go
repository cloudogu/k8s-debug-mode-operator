package loglevel

import (
	"testing"

	"github.com/cloudogu/k8s-dogu-lib/v3/api/v3beta1"
	"github.com/stretchr/testify/assert"
)

func Test_DoguLogLevelHandler_delegatesByGeneration(t *testing.T) {
	v2Handler, v3Handler := NewMockLogLevelHandler(t), NewMockLogLevelHandler(t)
	handler := NewDoguLogLevelHandler(v2Handler, v3Handler)

	tests := map[string]struct {
		apiVersion v3beta1.DoguApiVersion
		delegate   *MockLogLevelHandler
	}{
		"v2":                     {apiVersion: v3beta1.DoguApiVersionV2, delegate: v2Handler},
		"v2 without api version": {apiVersion: "", delegate: v2Handler},
		"v3":                     {apiVersion: v3beta1.DoguApiVersionV3, delegate: v3Handler},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dogu := &v3beta1.Dogu{Spec: v3beta1.DoguSpec{DoguApiVersion: tt.apiVersion}}
			tt.delegate.EXPECT().Kind(dogu).Return("kind").Once()
			tt.delegate.EXPECT().CheckSupport(dogu).Return(assert.AnError).Once()
			tt.delegate.EXPECT().RaisedLogLevel(dogu, "info", LevelDebug).Return("raised").Once()
			tt.delegate.EXPECT().GetLogLevel(t.Context(), dogu).Return("current", nil).Once()
			tt.delegate.EXPECT().SetLogLevel(t.Context(), dogu, "warn").Return(assert.AnError).Once()

			assert.Equal(t, "kind", handler.Kind(dogu))
			assert.ErrorIs(t, handler.CheckSupport(dogu), assert.AnError)
			assert.Equal(t, "raised", handler.RaisedLogLevel(dogu, "info", LevelDebug))
			level, err := handler.GetLogLevel(t.Context(), dogu)
			assert.NoError(t, err)
			assert.Equal(t, "current", level)
			assert.ErrorIs(t, handler.SetLogLevel(t.Context(), dogu, "warn"), assert.AnError)
		})
	}
}
