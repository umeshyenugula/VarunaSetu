package main

import (
	"database/sql"
	"embed"
	"flag"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"hydroledger-prototype/platform/api"
)

//go:embed web/index.html
var embeddedWeb embed.FS

func main() {
	addr := flag.String("addr", ":8091", "HTTP listen address")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	var db *sql.DB
	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		if conn, err := sql.Open("pgx", dbURL); err == nil {
			if err := conn.Ping(); err == nil {
				db = conn
				logger.Info("sim3d connected to PostgreSQL for durable simulation persistence")
			} else {
				logger.Warn("sim3d db ping failed, using in-memory store", "error", err)
			}
		}
	}
	store := api.NewStore(db)
	h := api.NewHandler(store, false, time.Now)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","service":"sim3d"}`))
	})
	webRoot, _ := fs.Sub(embeddedWeb, "web")
	mux.Handle("/", http.FileServer(http.FS(webRoot)))

	// Support both /api/v1/... and /api/api/v1/...
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/api/") {
			r2 := *r
			u := *r.URL
			u.Path = strings.TrimPrefix(r.URL.Path, "/api")
			r2.URL = &u
			mux.ServeHTTP(w, &r2)
			return
		}
		mux.ServeHTTP(w, r)
	})

	logger.Info("VarunaSetu 3D Platform Simulator listening", "addr", *addr)
	srv := &http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("sim3d server failed", "error", err)
		os.Exit(1)
	}
}
