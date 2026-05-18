package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"html/template"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/angeleon/starsbeyond/internal/handler"
	"github.com/angeleon/starsbeyond/internal/migrate"
	"github.com/angeleon/starsbeyond/internal/store"
)

func main() {
	migrateOnly := flag.Bool("migrate-only", false, "run migrations then exit")
	flag.Parse()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	migrationsDir := migrationsPath()
	if err := migrate.Run(ctx, pool, migrationsDir); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	if *migrateOnly {
		fmt.Println("migrations complete")
		return
	}

	s := store.NewPostgres(pool)
	tmpl := loadTemplates()
	h := handler.New(s, tmpl)
	r := buildRouter(h)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	log.Printf("starsbeyond listening on http://localhost:%s", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func buildRouter(h *handler.Handlers) chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Browser routes
	r.Get("/", h.ProjectList)
	r.Get("/projects/new", h.ProjectNewForm)
	r.Post("/projects", h.ProjectCreate)
	r.Get("/projects/{id}", h.ProjectDetail)
	r.Post("/projects/{id}/status", h.ProjectUpdateStatus)
	r.Post("/projects/{id}/breakdowns", h.BreakdownCreate)
	r.Post("/projects/{id}/tasks", h.TaskCreate)
	r.Delete("/breakdowns/{id}", h.BreakdownDelete)
	r.Post("/breakdowns/{id}/status", h.BreakdownUpdateStatus)
	r.Get("/tasks/{id}/edit", h.TaskEditForm)
	r.Post("/tasks/{id}/edit", h.TaskUpdate)
	r.Delete("/tasks/{id}", h.TaskDelete)

	// Agent API (JSON)
	r.Route("/api", func(r chi.Router) {
		r.Get("/tasks/next", h.AgentNextTask)
		r.Post("/tasks/{id}/claim", h.AgentClaimTask)
		r.Post("/tasks/{id}/progress", h.AgentProgressTask)
		r.Post("/tasks/{id}/done", h.AgentDoneTask)
		r.Post("/tasks/{id}/fail", h.AgentFailTask)
		r.Get("/projects/{id}", h.AgentGetProject)
		r.Post("/projects/{id}/tasks", h.AgentCreateTask)
	})

	return r
}

func loadTemplates() *template.Template {
	funcs := template.FuncMap{
		"percent": func(done, total int) int {
			if total == 0 {
				return 0
			}
			return done * 100 / total
		},
		"map": func(pairs ...any) map[string]any {
			m := make(map[string]any, len(pairs)/2)
			for i := 0; i+1 < len(pairs); i += 2 {
				if k, ok := pairs[i].(string); ok {
					m[k] = pairs[i+1]
				}
			}
			return m
		},
	}
	root := templatesPath()
	tmpl := template.New("").Funcs(funcs)

	// Parse top-level templates then partials explicitly — filepath.Glob does
	// not support **, so we handle each directory level ourselves.
	for _, pattern := range []string{
		filepath.Join(root, "*.html"),
		filepath.Join(root, "partials", "*.html"),
	} {
		if _, err := tmpl.ParseGlob(pattern); err != nil {
			// A missing directory is fine; any other error is fatal.
			if !os.IsNotExist(err) {
				log.Fatalf("load templates (%s): %v", pattern, err)
			}
		}
	}
	return tmpl
}

// migrationsPath returns an absolute path to the migrations directory,
// resolved relative to the source file location so it works from any cwd.
func migrationsPath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "..", "migrations")
}

func templatesPath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "..", "web", "templates")
}
