package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPushGateway(t *testing.T) {
	gw := NewPushGateway("http://localhost:9091", "spacelift_metric", "help", "spacelift")
	require.NotNil(t, gw)
	assert.Equal(t, "http://localhost:9091", gw.pushGatewayURL)
	assert.Equal(t, "spacelift_metric", gw.targetMetric)
	assert.Equal(t, "help", gw.targetMetricHelp)
	assert.Equal(t, "spacelift", gw.jobName)
}

func TestCheckPushGatewayStatus(t *testing.T) {
	t.Run("healthy", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "/metrics", r.URL.Path)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("# HELP ok 1\n"))
		}))
		defer srv.Close()

		gw := NewPushGateway(srv.URL, "m", "h", "job")
		assert.NoError(t, gw.CheckPushGatewayStatus())
	})

	t.Run("unhealthy status", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()

		gw := NewPushGateway(srv.URL, "m", "h", "job")
		err := gw.CheckPushGatewayStatus()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unexpected status")
	})

	t.Run("unreachable", func(t *testing.T) {
		gw := NewPushGateway("http://127.0.0.1:1", "m", "h", "job")
		err := gw.CheckPushGatewayStatus()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to connect")
	})
}

func TestValidateLabels(t *testing.T) {
	gw := NewPushGateway("http://localhost:9091", "m", "h", "job")

	t.Run("valid labels", func(t *testing.T) {
		hasErrors, errs := gw.ValidateLabels(map[string]interface{}{
			"env":   "prod",
			"stack": "core",
		})
		assert.False(t, hasErrors)
		assert.Empty(t, errs)
	})

	t.Run("invalid label name", func(t *testing.T) {
		hasErrors, errs := gw.ValidateLabels(map[string]interface{}{
			"not-valid": "x",
		})
		assert.True(t, hasErrors)
		assert.NotEmpty(t, errs)
	})
}

func TestPushMetrics(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		var gotMethod string
		var gotPath string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotMethod = r.Method
			gotPath = r.URL.Path
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		gw := NewPushGateway(srv.URL, "spacelift_job", "Spacelift job metric", "spacelift")
		err := gw.PushMetrics(map[string]interface{}{
			"stack":   "demo",
			"count":   3,
			"enabled": true,
			"pi":      3.14,
		})
		require.NoError(t, err)
		// prometheus pushgateway client uses PUT to /metrics/job/<job>
		assert.Equal(t, http.MethodPut, gotMethod)
		assert.Contains(t, gotPath, "/metrics/")
		assert.Contains(t, gotPath, "job/spacelift")
	})

	t.Run("push failure", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("nope"))
		}))
		defer srv.Close()

		gw := NewPushGateway(srv.URL, "spacelift_job", "help", "spacelift")
		err := gw.PushMetrics(map[string]interface{}{"stack": "demo"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to push")
	})
}
