package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

//go:embed web/*
var files embed.FS

func handler(target *url.URL) http.Handler {
	proxy := httputil.NewSingleHostReverseProxy(target)
	base := proxy.Director
	proxy.Director = func(r *http.Request) { base(r); r.Header.Del("Origin"); r.Header.Del("X-Forwarded-For") }
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, e error) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(502)
		w.Write([]byte(`{"error":{"codigo":"sin_servidor","mensaje":"Backend no disponible"}}`))
	}
	web, _ := fs.Sub(files, "web")
	static := http.FileServer(http.FS(web))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if strings.HasPrefix(r.URL.Path, "/api/v1/") || r.URL.Path == "/health" || r.URL.Path == "/ready" {
			if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host && o != "https://"+r.Host {
				http.Error(w, "Origen no permitido", 403)
				return
			}
			if r.Method != "GET" && r.Method != "POST" && r.Method != "PATCH" {
				http.Error(w, "Método no permitido", 405)
				return
			}
			proxy.ServeHTTP(w, r)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			http.Error(w, "Método no permitido", 405)
			return
		}
		static.ServeHTTP(w, r)
	})
}
func main() {
	addr := flag.String("addr", "127.0.0.1:5173", "Dirección local de la interfaz")
	backend := flag.String("backend", "http://127.0.0.1:8080", "Backend local")
	flag.Parse()
	target, e := url.Parse(*backend)
	if e != nil || target.Scheme != "http" || target.Hostname() != "127.0.0.1" || target.Port() == "" || target.User != nil || target.RawQuery != "" || target.Fragment != "" || target.Path != "" {
		log.Fatal("Use backend local http://127.0.0.1:8080")
	}
	s := &http.Server{Addr: *addr, Handler: handler(target), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 90 * time.Second}
	log.Printf("ValleOS web: http://%s", *addr)
	log.Fatal(s.ListenAndServe())
}
