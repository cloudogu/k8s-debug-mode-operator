package loglevel

import (
	"testing"

	"github.com/cloudogu/k8s-dogu-lib/v3/api/v3beta1"
	"github.com/cloudogu/k8s-dogu-lib/v3/client/fake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clienttesting "k8s.io/client-go/testing"
)

func v3Dogu(mappedValues map[string]string) *v3beta1.Dogu {
	return &v3beta1.Dogu{
		ObjectMeta: metav1.ObjectMeta{Name: "mydogu", Namespace: "ecosystem"},
		Spec: v3beta1.DoguSpec{
			DoguApiVersion: v3beta1.DoguApiVersionV3,
			Version:        "1.2.3-4",
			Values:         apiextensionsv1.JSON{Raw: []byte(`{"replicas":2}`)},
			MappedValues:   mappedValues,
		},
	}
}

func Test_DoguV3LogLevelHandler_Kind(t *testing.T) {
	// a separate kind keeps the stored log levels of both dogu generations apart
	assert.Equal(t, "dogu-v3", NewDoguV3LogLevelHandler(nil).Kind(nil))
}

func Test_DoguV3LogLevelHandler_CheckSupport(t *testing.T) {
	tests := map[string]struct {
		descriptor string
		wantErr    string
	}{
		"supported":              {descriptor: `{"ConfigurableKeys":["other","mainLogLevel"]}`},
		"mainLogLevel not named": {descriptor: `{"ConfigurableKeys":["other"]}`, wantErr: "mainLogLevel"},
		"no configurable keys":   {descriptor: `{}`, wantErr: "mainLogLevel"},
		"no descriptor":          {descriptor: "", wantErr: "descriptor is empty"},
		"invalid descriptor":     {descriptor: `{"ConfigurableKeys":`, wantErr: "failed to parse"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dogu := v3Dogu(nil)
			dogu.Status.Descriptor = tt.descriptor

			err := NewDoguV3LogLevelHandler(nil).CheckSupport(dogu)

			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func Test_DoguV3LogLevelHandler_GetLogLevel(t *testing.T) {
	tests := map[string]struct {
		mappedValues map[string]string
		want         string
	}{
		"set":                 {mappedValues: map[string]string{"mainLogLevel": "info"}, want: "info"},
		"unknown to operator": {mappedValues: map[string]string{"mainLogLevel": "trace"}, want: "trace"},
		"different case":      {mappedValues: map[string]string{"mainLogLevel": "WaRn"}, want: "WaRn"},
		"not set":             {mappedValues: map[string]string{"other": "value"}, want: ""},
		"no mapped values":    {want: ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := NewDoguV3LogLevelHandler(nil).GetLogLevel(t.Context(), v3Dogu(tt.mappedValues))

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_DoguV3LogLevelHandler_RaisedLogLevel(t *testing.T) {
	handler := NewDoguV3LogLevelHandler(nil)

	// the charts only map lower case values, so an upper case value must be replaced as well
	for _, current := range []string{"", "trace", "debug", "DEBUG"} {
		assert.Equal(t, "debug", handler.RaisedLogLevel(nil, current, LevelDebug))
	}
}

func Test_DoguV3LogLevelHandler_SetLogLevel(t *testing.T) {
	tests := map[string]struct {
		before map[string]string
		level  string
		after  map[string]string
	}{
		"replaces the value":                  {before: map[string]string{"mainLogLevel": "info", "other": "value"}, level: "debug", after: map[string]string{"mainLogLevel": "debug", "other": "value"}},
		"adds the value":                      {before: nil, level: "debug", after: map[string]string{"mainLogLevel": "debug"}},
		"writes the value unchanged":          {before: map[string]string{"mainLogLevel": "debug"}, level: "WaRn", after: map[string]string{"mainLogLevel": "WaRn"}},
		"removes the value if level is empty": {before: map[string]string{"mainLogLevel": "debug", "other": "value"}, level: "", after: map[string]string{"other": "value"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			client := fake.NewSimpleClientset(v3Dogu(tt.before)).DoguV3beta1().Dogus("ecosystem")
			// the dogu may have been changed since it was read
			stale := v3Dogu(map[string]string{"stale": "value"})
			stale.Spec.Version = "1.0.0-1"

			err := NewDoguV3LogLevelHandler(client).SetLogLevel(t.Context(), stale, tt.level)

			require.NoError(t, err)
			got, err := client.Get(t.Context(), "mydogu", metav1.GetOptions{})
			require.NoError(t, err)
			assert.Equal(t, tt.after, got.Spec.MappedValues)
			assert.JSONEq(t, `{"replicas":2}`, string(got.Spec.Values.Raw))
			assert.Equal(t, "1.2.3-4", got.Spec.Version)
		})
	}

	t.Run("returns an error if the patch fails", func(t *testing.T) {
		clientSet := fake.NewSimpleClientset(v3Dogu(nil))
		clientSet.PrependReactor("patch", "dogus", func(clienttesting.Action) (bool, runtime.Object, error) {
			return true, nil, assert.AnError
		})

		err := NewDoguV3LogLevelHandler(clientSet.DoguV3beta1().Dogus("ecosystem")).SetLogLevel(t.Context(), v3Dogu(nil), "debug")

		require.ErrorIs(t, err, assert.AnError)
		assert.ErrorContains(t, err, "mydogu")
	})
}
