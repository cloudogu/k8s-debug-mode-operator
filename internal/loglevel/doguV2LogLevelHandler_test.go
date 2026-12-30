package loglevel

import (
	"context"
	"testing"

	"github.com/cloudogu/k8s-registry-lib/config"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	dogulib "github.com/cloudogu/ces-commons-lib/dogu"
	"github.com/cloudogu/k8s-dogu-lib/v3/api/v3beta1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	_ "github.com/stretchr/testify/require"
)

func Test_DoguV2LogLevelHandler_NewComponentLogLevelHandler(t *testing.T) {
	t.Run("should create new component log level handler", func(t *testing.T) {

		// given
		doguConfigRepository := NewMockDoguConfigRepository(t)

		// when
		dllh := NewDoguV2LogLevelHandler(doguConfigRepository)

		// then
		assert.NotEmpty(t, dllh)
	})
}

func Test_DoguV2LogLevelHandler_Kind(t *testing.T) {
	t.Run("should get component as kind", func(t *testing.T) {

		// given
		doguConfigRepository := NewMockDoguConfigRepository(t)

		// when
		dllh := NewDoguV2LogLevelHandler(doguConfigRepository)

		// then
		assert.NotEmpty(t, dllh)
		assert.Equal(t, "dogu", dllh.Kind(nil))
	})
}

func Test_DoguV2LogLevelHandler_GetLogLevel(t *testing.T) {
	ctx := t.Context()
	t.Run("success", func(t *testing.T) {
		// given
		doguConfigRepository := NewMockDoguConfigRepository(t)
		dogu := v3beta1.Dogu{
			ObjectMeta: metav1.ObjectMeta{
				Name: "mydogu",
			},
		}
		entries := config.Entries{}
		entries[loggingKey] = "warn"
		dogucConfig := config.DoguConfig{
			DoguName: dogulib.SimpleName(dogu.Name),
			Config:   config.CreateConfig(entries),
		}

		doguConfigRepository.EXPECT().Get(ctx, dogucConfig.DoguName).Return(dogucConfig, nil)

		// when
		dllh := NewDoguV2LogLevelHandler(doguConfigRepository)

		level, err := dllh.GetLogLevel(ctx, &dogu)

		// then
		assert.NoError(t, err)
		assert.Equal(t, "warn", level)
	})
	t.Run("error getting loglevel key from config", func(t *testing.T) {
		// given
		doguConfigRepository := NewMockDoguConfigRepository(t)
		dogu := v3beta1.Dogu{
			ObjectMeta: metav1.ObjectMeta{
				Name: "mydogu",
			},
		}
		entries := config.Entries{}
		entries[loggingKey] = "warn"
		dogucConfig := config.DoguConfig{
			DoguName: dogulib.SimpleName(dogu.Name),
		}

		doguConfigRepository.EXPECT().Get(ctx, dogucConfig.DoguName).Return(dogucConfig, assert.AnError)
		// when
		dllh := NewDoguV2LogLevelHandler(doguConfigRepository)

		level, err := dllh.GetLogLevel(ctx, &dogu)

		// then
		assert.ErrorIs(t, err, assert.AnError)
		assert.Empty(t, level)
	})
	t.Run("not set in config", func(t *testing.T) {
		// given
		doguConfigRepository := NewMockDoguConfigRepository(t)
		dogu := v3beta1.Dogu{
			ObjectMeta: metav1.ObjectMeta{
				Name: "mydogu",
			},
		}
		entries := config.Entries{}
		entries[loggingKey] = ""
		dogucConfig := config.DoguConfig{
			DoguName: dogulib.SimpleName(dogu.Name),
			Config:   config.CreateConfig(entries),
		}

		doguConfigRepository.EXPECT().Get(ctx, dogucConfig.DoguName).Return(dogucConfig, nil)

		// when
		dllh := NewDoguV2LogLevelHandler(doguConfigRepository)

		level, err := dllh.GetLogLevel(ctx, &dogu)

		// then
		assert.NoError(t, err)
		assert.Empty(t, level)
	})
	t.Run("returns a value the operator does not know unchanged", func(t *testing.T) {
		// given
		doguConfigRepository := NewMockDoguConfigRepository(t)
		dogu := v3beta1.Dogu{
			ObjectMeta: metav1.ObjectMeta{
				Name: "mydogu",
			},
		}
		entries := config.Entries{}
		entries[loggingKey] = "Trace"
		dogucConfig := config.DoguConfig{
			DoguName: dogulib.SimpleName(dogu.Name),
			Config:   config.CreateConfig(entries),
		}

		doguConfigRepository.EXPECT().Get(ctx, dogucConfig.DoguName).Return(dogucConfig, nil)

		// when
		dllh := NewDoguV2LogLevelHandler(doguConfigRepository)

		level, err := dllh.GetLogLevel(ctx, &dogu)

		// then
		assert.NoError(t, err)
		assert.Equal(t, "Trace", level)
	})
}

func Test_DoguV2LogLevelHandler_SetLogLevel(t *testing.T) {
	ctx := t.Context()
	t.Run("success", func(t *testing.T) {
		// given
		doguConfigRepository := NewMockDoguConfigRepository(t)
		dogu := v3beta1.Dogu{
			ObjectMeta: metav1.ObjectMeta{
				Name: "mydogu",
			},
		}
		entries := config.Entries{}
		entries[loggingKey] = "info"
		dogucConfig := config.DoguConfig{
			DoguName: dogulib.SimpleName(dogu.Name),
			Config:   config.CreateConfig(entries),
		}
		warnentries := config.Entries{}
		warnentries[loggingKey] = "warn"
		expectedConfig := config.DoguConfig{
			DoguName: dogulib.SimpleName(dogu.Name),
			Config:   config.CreateConfig(warnentries),
		}
		var err error
		expectedConfig.Config, err = expectedConfig.Set(loggingKey, "WARN")
		assert.NoError(t, err)

		doguConfigRepository.EXPECT().Get(ctx, dogucConfig.DoguName).Return(dogucConfig, nil)

		doguConfigRepository.EXPECT().Update(ctx, config.DoguConfig{DoguName: dogucConfig.DoguName, Config: expectedConfig.Config}).Return(dogucConfig, nil)

		// when
		dllh := NewDoguV2LogLevelHandler(doguConfigRepository)
		err = dllh.SetLogLevel(ctx, &dogu, "WARN")

		assert.NoError(t, err)

	})
	t.Run("error getting config", func(t *testing.T) {
		// given
		doguConfigRepository := NewMockDoguConfigRepository(t)
		dogu := v3beta1.Dogu{
			ObjectMeta: metav1.ObjectMeta{
				Name: "mydogu",
			},
		}
		entries := config.Entries{}
		entries[loggingKey] = "info"
		dogucConfig := config.DoguConfig{
			DoguName: dogulib.SimpleName(dogu.Name),
			Config:   config.CreateConfig(entries),
		}

		doguConfigRepository.EXPECT().Get(ctx, dogucConfig.DoguName).Return(dogucConfig, assert.AnError)

		// when
		dllh := NewDoguV2LogLevelHandler(doguConfigRepository)
		err := dllh.SetLogLevel(ctx, &dogu, "WARN")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "could not get dogu config")
	})
	t.Run("error setting config key", func(t *testing.T) {
		// given
		doguConfigRepository := NewMockDoguConfigRepository(t)
		dogu := v3beta1.Dogu{
			ObjectMeta: metav1.ObjectMeta{
				Name: "mydogu",
			},
		}
		entries := config.Entries{}
		entries[loggingKey] = "info"
		entries[loggingKey+"/mapMe"] = "info"
		dogucConfig := config.DoguConfig{
			DoguName: dogulib.SimpleName(dogu.Name),
			Config:   config.CreateConfig(entries),
		}

		doguConfigRepository.EXPECT().Get(ctx, dogucConfig.DoguName).Return(dogucConfig, nil)

		// when
		dllh := NewDoguV2LogLevelHandler(doguConfigRepository)
		err := dllh.SetLogLevel(ctx, &dogu, "WARN")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "could not write to dogu config")
	})
	t.Run("error on update", func(t *testing.T) {
		// given
		doguConfigRepository := NewMockDoguConfigRepository(t)
		dogu := v3beta1.Dogu{
			ObjectMeta: metav1.ObjectMeta{
				Name: "mydogu",
			},
		}
		entries := config.Entries{}
		entries[loggingKey] = "info"
		dogucConfig := config.DoguConfig{
			DoguName: dogulib.SimpleName(dogu.Name),
			Config:   config.CreateConfig(entries),
		}
		warnentries := config.Entries{}
		warnentries[loggingKey] = "warn"
		expectedConfig := config.DoguConfig{
			DoguName: dogulib.SimpleName(dogu.Name),
			Config:   config.CreateConfig(warnentries),
		}
		var err error
		expectedConfig.Config, err = expectedConfig.Set(loggingKey, "WARN")
		assert.NoError(t, err)

		doguConfigRepository.EXPECT().Get(ctx, dogucConfig.DoguName).Return(dogucConfig, nil)

		doguConfigRepository.EXPECT().Update(ctx, config.DoguConfig{DoguName: dogucConfig.DoguName, Config: expectedConfig.Config}).Return(dogucConfig, assert.AnError)

		// when
		dllh := NewDoguV2LogLevelHandler(doguConfigRepository)
		err = dllh.SetLogLevel(ctx, &dogu, "WARN")

		assert.ErrorIs(t, err, assert.AnError)

	})
}

func Test_DoguV2LogLevelHandler_SetLogLevel_notSet(t *testing.T) {
	ctx := t.Context()
	dogu := v3beta1.Dogu{ObjectMeta: metav1.ObjectMeta{Name: "mydogu"}}
	doguConfigRepository := NewMockDoguConfigRepository(t)
	doguConfigRepository.EXPECT().Get(ctx, dogulib.SimpleName("mydogu")).Return(config.DoguConfig{
		DoguName: "mydogu",
		Config:   config.CreateConfig(config.Entries{loggingKey: "DEBUG", "other": "value"}),
	}, nil)
	var updated config.Entries
	doguConfigRepository.EXPECT().Update(ctx, mock.Anything).RunAndReturn(
		func(_ context.Context, doguConfig config.DoguConfig) (config.DoguConfig, error) {
			updated = doguConfig.GetAll()
			return doguConfig, nil
		})

	err := NewDoguV2LogLevelHandler(doguConfigRepository).SetLogLevel(ctx, &dogu, "")

	assert.NoError(t, err)
	assert.Equal(t, config.Entries{"other": "value"}, updated)
}

func Test_DoguV2LogLevelHandler_CheckSupport(t *testing.T) {
	assert.NoError(t, NewDoguV2LogLevelHandler(nil).CheckSupport(&v3beta1.Dogu{}))
}

func Test_DoguV2LogLevelHandler_RaisedLogLevel(t *testing.T) {
	handler := NewDoguV2LogLevelHandler(nil)

	assert.Equal(t, "DEBUG", handler.RaisedLogLevel(nil, "", LevelDebug))
	assert.Equal(t, "DEBUG", handler.RaisedLogLevel(nil, "TRACE", LevelDebug))
	// v2 dogus accept any case, so there is no need to change the value
	assert.Equal(t, "debug", handler.RaisedLogLevel(nil, "debug", LevelDebug))
}
