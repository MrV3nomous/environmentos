package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/MrV3nomous/environment-os/internal/app"
)

type Server struct{ Engine *app.Engine }

func (s Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /v1/projects", s.projects)
	mux.HandleFunc("GET /v1/dashboard", s.dashboard)
	mux.HandleFunc("GET /v1/search", s.search)
	mux.HandleFunc("GET /v1/memories", s.memories)
	mux.HandleFunc("GET /v1/timeline", s.timeline)
	return s.localOnly(cors(mux))
}
func (s Server) Listen(ctx context.Context, port int) error {
	if port < 1024 || port > 65535 {
		port = 47832
	}
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	srv := &http.Server{Addr: addr, Handler: s.Handler(), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second}
	fmt.Printf("Environment OS local API: http://%s\n", addr)
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()
	select {
	case err := <-serveErr:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			_ = srv.Close()
			return err
		}
		err := <-serveErr
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}
func (s Server) localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			http.Error(w, "invalid host", http.StatusBadRequest)
			return
		}
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			http.Error(w, "loopback clients only", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			u, err := url.Parse(origin)
			if err == nil && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "[::1]") {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
			}
		}
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func write(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}
func (s Server) project(r *http.Request) (app.Project, error) {
	return s.Engine.ResolveProject(r.URL.Query().Get("project"))
}
func (s Server) health(w http.ResponseWriter, r *http.Request) { write(w, s.Engine.Health()) }
func (s Server) projects(w http.ResponseWriter, r *http.Request) {
	v, err := s.Engine.Projects()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	write(w, v)
}
func (s Server) dashboard(w http.ResponseWriter, r *http.Request) {
	p, err := s.project(r)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	v, err := s.Engine.Dashboard(p.ID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	write(w, v)
}
func (s Server) search(w http.ResponseWriter, r *http.Request) {
	p, err := s.project(r)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		http.Error(w, "q is required", 400)
		return
	}
	v, err := s.Engine.Search(p.ID, q, 15)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	write(w, v)
}
func (s Server) memories(w http.ResponseWriter, r *http.Request) {
	p, err := s.project(r)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	v, err := s.Engine.Memories(p.ID, 30)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	write(w, v)
}
func (s Server) timeline(w http.ResponseWriter, r *http.Request) {
	p, err := s.project(r)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	v, err := s.Engine.Timeline(p.ID, 50)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	write(w, v)
}
