package seguridad

import "testing"

func TestPassword(t *testing.T) {
	h, e := Password("demo-test-only-123")
	if e != nil || !Verificar("demo-test-only-123", h) || Verificar("incorrecta", h) {
		t.Fatal(e, "verificación")
	}
	h2, _ := Password("demo-test-only-123")
	if h == h2 {
		t.Fatal("salt")
	}
}
