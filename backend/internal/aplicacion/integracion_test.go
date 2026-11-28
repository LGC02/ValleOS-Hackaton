package aplicacion

import (
	"context"
	"encoding/json"
	"os"
	"silpancheria.local/backend/internal/dominio"
	"silpancheria.local/backend/internal/postgres"
	"silpancheria.local/backend/migraciones"
	"strings"
	"sync"
	"testing"
)

func TestPostgresEscenario(t *testing.T) {
	dsn := os.Getenv("SILPAN_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("PostgreSQL real no configurado: SILPAN_TEST_DATABASE_URL")
	}
	ctx := context.Background()
	db := postgres.New(dsn)
	if e := db.With(ctx, func(c *postgres.Conn) error {
		r, e := c.Q("SELECT current_database(),to_regclass('public.usuarios') IS NULL")
		if e != nil {
			return e
		}
		if !strings.HasSuffix(r[0][0], "_test") || r[0][1] != "t" {
			t.Fatal("requiere base vacía con nombre terminado en _test; no se elimina nada")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if e := db.Tx(ctx, true, func(c *postgres.Conn) error {
		for _, n := range []string{"001_esquema.sql", "002_datos_oficiales.sql"} {
			b, e := migraciones.FS.ReadFile(n)
			if e != nil {
				return e
			}
			if e = c.Script(string(b)); e != nil {
				return e
			}
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	s := Servicio{DB: db}
	admin, e := s.CrearUsuario(ctx, "", "admin-test", "Admin Test", "administrador", "test-only-password-123")
	if e != nil {
		t.Fatal(e)
	}
	mesero, e := s.CrearUsuario(ctx, admin.ID, "mesero-test", "Mesero Test", "mesero", "test-only-password-123")
	if e != nil {
		t.Fatal(e)
	}
	cocina, e := s.CrearUsuario(ctx, admin.ID, "cocina-test", "Cocina Test", "cocina", "test-only-password-123")
	if e != nil {
		t.Fatal(e)
	}
	barra, e := s.CrearUsuario(ctx, admin.ID, "barra-test", "Barra Test", "barra", "test-only-password-123")
	if e != nil {
		t.Fatal(e)
	}
	login, e := s.Login(ctx, admin.Usuario, "test-only-password-123")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Usuario(ctx, login["token"].(string)); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Login(ctx, admin.Usuario, "mal"); e == nil {
		t.Fatal("credencial inválida")
	}
	if e = s.PrecioCompra(ctx, mesero, "INS-01", "0.0560", ""); e == nil {
		t.Fatal("permiso")
	}
	if e = s.PrecioCompra(ctx, admin, "INS-01", "0.0560", "Escenario oficial"); e != nil {
		t.Fatal(e)
	}
	var data struct {
		Pedidos []dominio.Pedido  `json:"pedidos"`
		Totales []string          `json:"totales"`
		Stock   map[string]int64  `json:"stock_final"`
		Costos  map[string]string `json:"costos_actualizados"`
	}
	b, e := os.ReadFile("../../../datos/evaluacion/escenario.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &data); e != nil {
		t.Fatal(e)
	}
	type result struct {
		Total    string                              `json:"total"`
		Comandas []struct{ ID, Area, Estado string } `json:"comandas"`
	}
	res := make([]result, len(data.Pedidos))
	errs := make([]error, len(res))
	var wg sync.WaitGroup
	for n, p := range data.Pedidos {
		wg.Add(1)
		go func(n int, p dominio.Pedido) {
			defer wg.Done()
			b, e := s.CrearPedido(ctx, mesero, p)
			if e == nil {
				e = json.Unmarshal(b, &res[n])
			}
			errs[n] = e
		}(n, p)
	}
	wg.Wait()
	for n, e := range errs {
		if e != nil || res[n].Total != data.Totales[n] || len(res[n].Comandas) != 2 {
			t.Fatal(n, e, res[n])
		}
	}
	if _, e = s.CrearPedido(ctx, mesero, data.Pedidos[0]); e != nil {
		t.Fatal("idempotencia", e)
	}
	p := data.Pedidos[0]
	p.Apellido = "Otro"
	if _, e = s.CrearPedido(ctx, mesero, p); e == nil {
		t.Fatal("conflicto UUID")
	}
	p = data.Pedidos[0]
	p.UUID = "22222222-0000-4000-8000-000000000001"
	if _, e = s.CrearPedido(ctx, mesero, p); e == nil {
		t.Fatal("stock insuficiente")
	}
	if e = db.With(ctx, func(c *postgres.Conn) error {
		r, e := c.Q("SELECT id,stock FROM insumos")
		if e != nil {
			return e
		}
		for _, v := range r {
			if parseInt(v[1]) != data.Stock[v[0]] {
				t.Fatal(v)
			}
		}
		r, e = c.Q("SELECT sum(total)::text FROM pedidos WHERE NOT historico")
		if e != nil {
			return e
		}
		if r[0][0] != "504.00" {
			t.Fatal(r)
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	cs, e := s.Costos(ctx)
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range cs {
		if c["costo"] != data.Costos[c["id"].(string)] {
			t.Fatal(c)
		}
	}
	for _, c := range res[0].Comandas {
		u := cocina
		otro := barra
		if c.Area == "barra" {
			u, otro = barra, cocina
		}
		if _, e = s.EstadoComanda(ctx, otro, c.ID, "en_preparacion"); e == nil {
			t.Fatal("permiso área")
		}
		if _, e = s.EstadoComanda(ctx, u, c.ID, "listo"); e == nil {
			t.Fatal("salto de estado")
		}
		if _, e = s.EstadoComanda(ctx, u, c.ID, "en_preparacion"); e != nil {
			t.Fatal(e)
		}
		if _, e = s.EstadoComanda(ctx, u, c.ID, "listo"); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = s.Entrega(ctx, mesero, data.Pedidos[0].UUID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Efectivo(ctx, admin, data.Pedidos[0].UUID, "33333333-0000-4000-8000-000000000001", "210.00"); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Efectivo(ctx, admin, data.Pedidos[0].UUID, "33333333-0000-4000-8000-000000000002", "210.00"); e == nil {
		t.Fatal("doble cobro")
	}
	r, e := s.Analizar(ctx, admin, "comparar")
	if e != nil || r["tradicional"] == nil || r["respaldo_tradicional"] == nil {
		t.Fatal(e, r)
	}
	t.Log("PostgreSQL: escenario oficial, concurrencia, idempotencia, permisos y cobro verificados")
}
