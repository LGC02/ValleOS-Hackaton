package transporte

import (
	"net/http"
	"net/http/httptest"
	"silpancheria.local/backend/internal/aplicacion"
	"strings"
	"testing"
)

func TestHTTPBasico(t *testing.T) {
	a := New(&aplicacion.Servicio{}, "http://localhost:5173", false).Handler()
	for _, v := range []struct {
		method, path, origin, body string
		want                       int
	}{{"GET", "/health", "", "", 200}, {"GET", "/health", "http://malicious.invalid", "", 403}, {"GET", "/api/v1/pedidos", "", "", 401}, {"POST", "/api/v1/auth/login", "", "{", 400}, {"POST", "/api/v1/auth/login", "", `{"usuario":"x","password":"x","unexpected":true}`, 400}, {"OPTIONS", "/api/v1/pedidos", "http://localhost:5173", "", 204}} {
		r := httptest.NewRequest(v.method, v.path, strings.NewReader(v.body))
		if v.origin != "" {
			r.Header.Set("Origin", v.origin)
		}
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != v.want {
			t.Fatalf("%s %s: got %d want %d: %s", v.method, v.path, w.Code, v.want, w.Body.String())
		}
		if v.method == http.MethodOptions && w.Header().Get("Access-Control-Allow-Origin") != v.origin {
			t.Fatal("cors")
		}
	}
}
