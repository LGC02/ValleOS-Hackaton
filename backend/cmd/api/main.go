package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"silpancheria.local/backend/internal/aplicacion"
	"silpancheria.local/backend/internal/postgres"
	"silpancheria.local/backend/internal/transporte"
	"strings"
	"syscall"
	"time"
)

func main() {
	if os.Getenv("PGCONNECT_TIMEOUT") == "" {
		_ = os.Setenv("PGCONNECT_TIMEOUT", "5")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL obligatorio")
	}
	addr := os.Getenv("HTTP_ADDRS")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	t := 30 * time.Second
	if v := os.Getenv("IA_TIMEOUT"); v != "" {
		d, e := time.ParseDuration(v)
		if e != nil || d < time.Second || d > 120*time.Second {
			log.Fatal("IA_TIMEOUT inválido")
		}
		t = d
	}
	s := &aplicacion.Servicio{DB: postgres.New(dsn), IA: aplicacion.IAConfig{Enabled: os.Getenv("IA_HABILITADA") == "true", Key: os.Getenv("IA_API_KEY"), BaseURL: os.Getenv("IA_BASE_URL"), Model: os.Getenv("IA_MODELO"), Timeout: t}}
	if e := s.Health(context.Background()); e != nil {
		log.Fatal("PostgreSQL no disponible; revise configuración y migraciones")
	}
	api := transporte.New(s, os.Getenv("CORS_ORIGINS"), os.Getenv("QR_SIMULADO") == "true")
	h := api.Handler()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var servidores []*http.Server
	for _, a := range strings.Split(addr, ",") {
		srv := &http.Server{Addr: strings.TrimSpace(a), Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 150 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
		servidores = append(servidores, srv)
		go func() {
			log.Printf("API en http://%s", srv.Addr)
			if e := srv.ListenAndServe(); e != nil && !errors.Is(e, http.ErrServerClosed) {
				log.Printf("Error al escuchar: %v", e)
				stop()
			}
		}()
	}
	<-ctx.Done()
	c, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	for _, srv := range servidores {
		if srv.Shutdown(c) != nil {
			_ = srv.Close()
		}
	}
}
