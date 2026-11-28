package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"silpancheria.local/backend/internal/aplicacion"
	"silpancheria.local/backend/internal/postgres"
)

func main() {
	if os.Getenv("PGCONNECT_TIMEOUT") == "" {
		_ = os.Setenv("PGCONNECT_TIMEOUT", "5")
	}
	u := flag.String("usuario", "", "usuario")
	n := flag.String("nombre", "", "nombre")
	r := flag.String("rol", "", "rol")
	flag.Parse()
	p := os.Getenv("NUEVA_PASSWORD")
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" || p == "" {
		log.Fatal("DATABASE_URL y NUEVA_PASSWORD requeridos")
	}
	s := aplicacion.Servicio{DB: postgres.New(dsn)}
	v, e := s.CrearUsuario(context.Background(), "", *u, *n, *r, p)
	if e != nil {
		log.Fatal("no se pudo crear usuario: ", e)
	}
	fmt.Println("Creado:", v.Usuario, v.Rol, v.ID)
}
