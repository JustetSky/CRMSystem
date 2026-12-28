package middleware

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRecovery_NormalRequest(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("success"))
	})

	handler := Recovery(next)

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	if response.Body.String() != "success" {
		t.Errorf("expected body %q, got %q", "success", response.Body.String())
	}
}

func TestRecovery_Panic(t *testing.T) {
	originalOutput := log.Writer()
	log.SetOutput(io.Discard)
	defer log.SetOutput(originalOutput)

	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		panic("test panic")
	})

	handler := Recovery(next)

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Errorf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			response.Code,
		)
	}

	if !strings.Contains(response.Body.String(), "internal server error") {
		t.Errorf("expected internal server error response, got %q", response.Body.String())
	}
}

func TestCORS_Headers(t *testing.T) {
	called := false

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	handler := CORS(next)

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	expectedHeaders := map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type, Authorization",
	}

	for name, expected := range expectedHeaders {
		if got := response.Header().Get(name); got != expected {
			t.Errorf("expected %s = %q, got %q", name, expected, got)
		}
	}

	if !called {
		t.Error("expected next handler to be called")
	}

	if response.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, response.Code)
	}
}

func TestCORS_OptionsRequest(t *testing.T) {
	called := false

	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		called = true
	})

	handler := CORS(next)

	request := httptest.NewRequest(http.MethodOptions, "/", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Errorf("expected status %d, got %d", http.StatusNoContent, response.Code)
	}

	if called {
		t.Error("expected next handler not to be called for OPTIONS request")
	}

	if response.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("expected Access-Control-Allow-Origin header")
	}
}

func TestLogging_Request(t *testing.T) {
	var logOutput strings.Builder

	originalOutput := log.Writer()
	log.SetOutput(&logOutput)
	defer log.SetOutput(originalOutput)

	called := false

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	handler := Logging(next)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/sellers", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if !called {
		t.Error("expected next handler to be called")
	}

	if response.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	output := logOutput.String()

	if !strings.Contains(output, http.MethodGet) {
		t.Errorf("expected log to contain HTTP method %q, got %q", http.MethodGet, output)
	}

	if !strings.Contains(output, "/api/v1/sellers") {
		t.Errorf("expected log to contain request path, got %q", output)
	}
}

func TestLogging_DifferentMethods(t *testing.T) {
	methods := []string{
		http.MethodGet,
		http.MethodPost,
		http.MethodPut,
		http.MethodDelete,
	}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			var logOutput strings.Builder

			originalOutput := log.Writer()
			log.SetOutput(&logOutput)
			defer log.SetOutput(originalOutput)

			handler := Logging(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))

			request := httptest.NewRequest(method, "/test", nil)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if !strings.Contains(logOutput.String(), method) {
				t.Errorf("expected log to contain method %q, got %q", method, logOutput.String())
			}
		})
	}
}

func TestLogging_DoesNotChangeResponse(t *testing.T) {
	handler := Logging(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("created"))
	}))

	request := httptest.NewRequest(http.MethodPost, "/test", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, response.Code)
	}

	if response.Body.String() != "created" {
		t.Errorf("expected body %q, got %q", "created", response.Body.String())
	}
}

func TestRecovery_DoesNotRecoverWithoutPanic(t *testing.T) {
	called := false

	handler := Recovery(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusAccepted)
	}))

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if !called {
		t.Error("expected next handler to be called")
	}

	if response.Code != http.StatusAccepted {
		t.Errorf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
}

func TestLogging_ExecutionTime(t *testing.T) {
	var logOutput strings.Builder

	originalOutput := log.Writer()
	log.SetOutput(&logOutput)
	defer log.SetOutput(originalOutput)

	handler := Logging(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(10 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodGet, "/test", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if logOutput.Len() == 0 {
		t.Error("expected logging middleware to write a log entry")
	}
}
