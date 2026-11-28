package main

import (
	"context"
	"log"
	"os"
	"silpancheria.local/backend/internal/postgres"
	"silpancheria.local/backend/migraciones"
	"sort"
)

func main() {
	if os.Getenv("PGCONNECT_TIMEOUT") == "" {
		_ = os.Setenv("PGCONNECT_TIMEOUT", "5")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL requerido (rol de migración)")
	}
	db := postgres.New(dsn)
	entries, e := migraciones.FS.ReadDir(".")
	if e != nil {
		log.Fatal(e)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	e = db.Tx(context.Background(), true, func(c *postgres.Conn) error {
		if _, e := c.Q("CREATE TABLE IF NOT EXISTS migraciones(version text PRIMARY KEY, aplicada timestamptz NOT NULL DEFAULT now())"); e != nil {
			return e
		}
		for _, f := range entries {
			r, e := c.Q("SELECT version FROM migraciones WHERE version=$1", f.Name())
			if e != nil {
				return e
			}
			if len(r) > 0 {
				continue
			}
			b, e := migraciones.FS.ReadFile(f.Name())
			if e != nil {
				return e
			}
			if e = c.Script(string(b)); e != nil {
				return e
			}
			if _, e = c.Q("INSERT INTO migraciones(version) VALUES($1)", f.Name()); e != nil {
				return e
			}
			log.Println("Aplicada", f.Name())
		}
		if os.Getenv("GRANT_APP_ROLE") == "silpan_app" {
			return c.Script(`GRANT USAGE ON SCHEMA public TO silpan_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO silpan_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO silpan_app;
REVOKE ALL ON migraciones FROM silpan_app;
REVOKE UPDATE, DELETE ON registros_auditoria, eventos, movimientos_inventario FROM silpan_app;`)
		}
		return nil
	})
	if e != nil {
		log.Fatal(e)
	}
}
