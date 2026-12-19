package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"cowscloud/backend/internal/api"
	"cowscloud/backend/internal/auth"
	"cowscloud/backend/internal/db"
)

type healthResponse struct {
	Status string `json:"status"`
	DB     string `json:"db"`
}

func newRouter(conn *sql.DB, tm *auth.TokenManager, staticDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler(conn))

	authH := &api.AuthHandler{DB: conn, Tokens: tm}
	usersH := &api.UsersHandler{DB: conn}
	cowsH := &api.CowsHandler{DB: conn}
	pedigreeH := &api.PedigreeHandler{DB: conn}
	notesH := &api.NotesHandler{DB: conn}
	calvingsH := &api.CalvingsHandler{DB: conn}
	inseminationsH := &api.InseminationsHandler{DB: conn}
	lactationsH := &api.LactationsHandler{DB: conn}
	alertsH := &api.AlertsHandler{DB: conn}
	analyticsH := &api.AnalyticsHandler{DB: conn}
	exportsH := &api.ExportsHandler{DB: conn}
	settingsH := &api.SettingsHandler{DB: conn}

	requireAuth := auth.RequireAuth(conn, tm)
	requireAdmin := auth.RequireRole("admin")
	requireFarmerOrAdmin := auth.RequireRole("admin", "farmer")
	requireStaff := auth.RequireRole("admin", "farmer", "worker")
	loginLimiter := auth.NewRateLimiter(10, time.Minute)

	mux.Handle("POST /api/v1/auth/login", loginLimiter.Middleware(http.HandlerFunc(authH.Login)))
	mux.HandleFunc("POST /api/v1/auth/logout", authH.Logout)
	mux.Handle("GET /api/v1/auth/me", requireAuth(http.HandlerFunc(authH.Me)))

	mux.Handle("GET /api/v1/users", requireAuth(requireAdmin(http.HandlerFunc(usersH.List))))
	mux.Handle("POST /api/v1/users", requireAuth(requireAdmin(http.HandlerFunc(usersH.Create))))
	mux.Handle("PUT /api/v1/users/{id}", requireAuth(requireAdmin(http.HandlerFunc(usersH.Update))))

	mux.Handle("GET /api/v1/cows", requireAuth(http.HandlerFunc(cowsH.List)))
	mux.Handle("POST /api/v1/cows", requireAuth(requireFarmerOrAdmin(http.HandlerFunc(cowsH.Create))))
	mux.Handle("GET /api/v1/cows/{id}", requireAuth(http.HandlerFunc(cowsH.Get)))
	mux.Handle("PUT /api/v1/cows/{id}", requireAuth(requireFarmerOrAdmin(http.HandlerFunc(cowsH.Update))))
	mux.Handle("POST /api/v1/cows/{id}/archive", requireAuth(requireFarmerOrAdmin(http.HandlerFunc(cowsH.Archive))))
	mux.Handle("PUT /api/v1/cows/{id}/pedigree", requireAuth(requireFarmerOrAdmin(http.HandlerFunc(pedigreeH.Upsert))))
	mux.Handle("POST /api/v1/cows/{id}/notes", requireAuth(http.HandlerFunc(notesH.Create)))
	mux.Handle("POST /api/v1/cows/{id}/calvings", requireAuth(requireStaff(http.HandlerFunc(calvingsH.Create))))
	mux.Handle("POST /api/v1/cows/{id}/inseminations", requireAuth(http.HandlerFunc(inseminationsH.Create)))
	mux.Handle("PUT /api/v1/inseminations/{id}", requireAuth(http.HandlerFunc(inseminationsH.Update)))
	mux.Handle("POST /api/v1/cows/{id}/lactations", requireAuth(requireStaff(http.HandlerFunc(lactationsH.Upsert))))
	mux.Handle("GET /api/v1/alerts", requireAuth(http.HandlerFunc(alertsH.List)))
	mux.Handle("GET /api/v1/analytics/historical", requireAuth(http.HandlerFunc(analyticsH.Historical)))
	mux.Handle("GET /api/v1/analytics/projected", requireAuth(http.HandlerFunc(analyticsH.Projected)))
	mux.Handle("GET /api/v1/exports/cows.csv", requireAuth(http.HandlerFunc(exportsH.CowsCSV)))
	mux.Handle("GET /api/v1/exports/alerts.csv", requireAuth(http.HandlerFunc(exportsH.AlertsCSV)))
	mux.Handle("GET /api/v1/settings", requireAuth(requireFarmerOrAdmin(http.HandlerFunc(settingsH.Get))))
	mux.Handle("PUT /api/v1/settings", requireAuth(requireAdmin(http.HandlerFunc(settingsH.Update))))

	if staticDir != "" {
		if info, err := os.Stat(staticDir); err == nil && info.IsDir() {
			mux.Handle("/", spaHandler(staticDir))
		}
	}

	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

func spaHandler(staticDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" || r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}

		clean := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		if clean != "." && clean != "" {
			candidate := filepath.Join(staticDir, clean)
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				http.ServeFile(w, r, candidate)
				return
			}
		}

		http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
	}
}

func healthHandler(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := conn.PingContext(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(healthResponse{
				Status: "error",
				DB:     "error",
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(healthResponse{
			Status: "ok",
			DB:     "ok",
		})
	}
}

func main() {
	conn, err := db.Open("")
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			log.Printf("error closing database: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := db.Migrate(ctx, conn); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	if err := db.Seed(ctx, conn); err != nil {
		log.Fatalf("failed to seed database: %v", err)
	}

	tm := auth.NewTokenManager("")

	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		staticDir = "./static"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           newRouter(conn, tm, staticDir),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("CowsCloud backend listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
