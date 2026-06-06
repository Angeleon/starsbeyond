package main

import (
	"context"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/angeleon/starsbeyond/internal/handler"
	"github.com/angeleon/starsbeyond/internal/migrate"
	"github.com/angeleon/starsbeyond/internal/model"
	"github.com/angeleon/starsbeyond/internal/store"
)

func main() {
	migrateOnly := flag.Bool("migrate-only", false, "run migrations then exit")
	seedContext := flag.String("seed-context", "", "project key or ID to seed context/skills from project_context/ and skills/ dirs")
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

	if *seedContext != "" {
		if err := seedProjectContext(ctx, s, *seedContext); err != nil {
			log.Fatalf("seed-context: %v", err)
		}
		fmt.Println("seed complete")
		return
	}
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

	// Globals
	r.Get("/globals", h.GlobalsPage)
	r.Post("/globals/context", h.GlobalContextFileCreate)
	r.Get("/globals/context/{id}/edit", h.GlobalContextFileEditForm)
	r.Post("/globals/context/{id}/edit", h.GlobalContextFileUpdate)
	r.Delete("/globals/context/{id}", h.GlobalContextFileDelete)
	r.Post("/globals/skills", h.GlobalSkillCreate)
	r.Get("/globals/skills/{id}/edit", h.GlobalSkillEditForm)
	r.Post("/globals/skills/{id}/edit", h.GlobalSkillUpdate)
	r.Delete("/globals/skills/{id}", h.GlobalSkillDelete)

	// Project context files and skills
	r.Post("/projects/{id}/context", h.ProjectContextFileCreate)
	r.Get("/projects/{id}/context/{cfid}/edit", h.ProjectContextFileEditForm)
	r.Post("/projects/{id}/context/{cfid}/edit", h.ProjectContextFileUpdate)
	r.Delete("/projects/{id}/context/{cfid}", h.ProjectContextFileDelete)
	r.Post("/projects/{id}/skills", h.ProjectSkillCreate)
	r.Get("/projects/{id}/skills/{sid}/edit", h.ProjectSkillEditForm)
	r.Post("/projects/{id}/skills/{sid}/edit", h.ProjectSkillUpdate)
	r.Delete("/projects/{id}/skills/{sid}", h.ProjectSkillDelete)

	// Agent API (JSON)
	r.Route("/api", func(r chi.Router) {
		r.Get("/tasks/next", h.AgentNextTask)
		r.Post("/tasks/{id}/claim", h.AgentClaimTask)
		r.Post("/tasks/{id}/progress", h.AgentProgressTask)
		r.Post("/tasks/{id}/done", h.AgentDoneTask)
		r.Post("/tasks/{id}/fail", h.AgentFailTask)
		r.Get("/projects/{id}", h.AgentGetProject)
		r.Post("/projects/{id}/tasks", h.AgentCreateTask)
		r.Get("/projects/{id}/context", h.AgentGetContext)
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

// seedProjectContext reads project_context/*.md and skills/*.md from the repo
// root and inserts them as project-specific context files and skills for the
// given project key or ID.
func seedProjectContext(ctx context.Context, s store.Store, projectParam string) error {
	_, srcFile, _, _ := runtime.Caller(0)
	repoRoot := filepath.Join(filepath.Dir(srcFile), "..", "..")

	// Resolve project by UUID or key
	proj, err := func() (*model.Project, error) {
		if id, err := uuid.Parse(projectParam); err == nil {
			return s.GetProject(ctx, id)
		}
		return s.GetProjectByKey(ctx, projectParam)
	}()
	if err != nil {
		return err
	}
	if proj == nil {
		return fmt.Errorf("project %q not found", projectParam)
	}

	type entry struct {
		dir  string
		kind string
	}
	for _, e := range []entry{
		{filepath.Join(repoRoot, "project_context"), "context"},
		{filepath.Join(repoRoot, "skills"), "skill"},
	} {
		files, err := filepath.Glob(filepath.Join(e.dir, "*.md"))
		if err != nil {
			return err
		}
		for _, f := range files {
			body, err := os.ReadFile(f)
			if err != nil {
				return err
			}
			name := filepath.Base(f)
			if e.kind == "context" {
				_, err = s.CreateContextFile(ctx, store.CreateContextFileParams{
					ProjectID: &proj.ID,
					Name:      name,
					Body:      string(body),
				})
			} else {
				_, err = s.CreateSkill(ctx, store.CreateSkillParams{
					ProjectID: &proj.ID,
					Name:      name,
					Body:      string(body),
				})
			}
			if err != nil {
				return fmt.Errorf("insert %s %s: %w", e.kind, name, err)
			}
			fmt.Printf("seeded %s: %s\n", e.kind, name)
		}
	}
	return nil
}
