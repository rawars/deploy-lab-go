package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler(t *testing.T) {
	for _, tc := range []struct {
		method string
		status int
	}{{"GET", 200}, {"POST", 405}} {
		t.Run(tc.method, func(t *testing.T) {
			w := httptest.NewRecorder()
			Handler(w, httptest.NewRequest(tc.method, "/api", nil))
			if w.Code != tc.status {
				t.Fatalf("status = %d, want %d", w.Code, tc.status)
			}
			var body map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if tc.method == http.MethodGet && body["status"] != "ok" {
				t.Fatalf("unexpected body: %v", body)
			}
			if tc.method == "POST" && w.Header().Get("Allow") != "GET" {
				t.Fatal("missing Allow header")
			}
		})
	}
}

// TestPipelineFailureDemo intentionally fails to verify deployment gating.
func TestPipelineFailureDemo(t *testing.T) {
	t.Log("DEMO: verificando que un test fallido detiene la publicación")
	t.Fatal("FALLO INTENCIONAL: el pipeline debe omitir construcción y despliegue")
}
