package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/angeleon/starsbeyond/internal/agentsmd"
	"github.com/angeleon/starsbeyond/internal/mcp"
	"github.com/angeleon/starsbeyond/internal/model"
	"github.com/angeleon/starsbeyond/internal/store"
)

func main() {
	log.SetOutput(os.Stderr)
	log.SetFlags(0)

	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		log.Fatal("MONGODB_URI is required")
	}
	mongoDB := os.Getenv("MONGODB_DATABASE")
	if mongoDB == "" {
		log.Fatal("MONGODB_DATABASE is required")
	}

	ctx := context.Background()
	client, err := mongo.Connect(options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer client.Disconnect(ctx)
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	st, err := store.NewMongo(client, mongoDB)
	if err != nil {
		log.Fatalf("init store: %v", err)
	}
	srv := mcp.New("starsbeyond-agent", "1.0.0")

	srv.Add(&mcp.Tool{
		Name:        "list_projects",
		Description: "List all projects with story counts (total, done, failed, pending).",
		InputSchema: obj(nil),
		Handler: func(ctx context.Context, _ map[string]any) (string, error) {
			projects, err := st.ListProjects(ctx)
			if err != nil {
				return "", err
			}
			return toJSON(projects), nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "get_project_context",
		Description: "Get the full context for a project as AGENTS.md: overview, context files, skills, and task workflow instructions. Pass your session id so later claim_task calls don't resend what you fetched here.",
		InputSchema: obj(map[string]any{
			"project": strProp("Project ID (UUID) or key, e.g. 'sb'"),
			"session": strProp("Session/conversation id for context dedup (optional but recommended)"),
			"agent":   strProp("Agent identifier (optional, recorded with the session)"),
		}, "project"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			proj, err := resolveProject(ctx, st, str(args, "project"))
			if err != nil {
				return "", err
			}
			if proj == nil {
				return "project not found", nil
			}
			globalCtx, _ := st.ListContextFiles(ctx, nil)
			projectCtx, _ := st.ListContextFiles(ctx, &proj.ID)
			globalSkills, _ := st.ListSkills(ctx, nil)
			projectSkills, _ := st.ListSkills(ctx, &proj.ID)
			if session := str(args, "session"); session != "" {
				if err := st.RecordProjectContextDelivery(ctx, session, str(args, "agent"), proj.ID); err != nil {
					log.Printf("record context delivery: %v", err)
				}
			}
			return agentsmd.BuildFull(proj, globalCtx, projectCtx, globalSkills, projectSkills, agentsmd.WorkflowMCP()), nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "list_stories",
		Description: "List stories for a project ordered by priority. Optionally filter to a specific feature.",
		InputSchema: obj(map[string]any{
			"project":    strProp("Project ID (UUID) or key"),
			"feature_id": strProp("Feature UUID to filter by (optional)"),
		}, "project"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			proj, err := resolveProject(ctx, st, str(args, "project"))
			if err != nil {
				return "", err
			}
			if proj == nil {
				return "project not found", nil
			}
			f := store.StoryFilter{ProjectID: &proj.ID}
			if s := str(args, "feature_id"); s != "" {
				if bid, err := uuid.Parse(s); err == nil {
					f.FeatureID = &bid
				}
			}
			stories, err := st.ListStories(ctx, f)
			if err != nil {
				return "", err
			}
			return toJSON(stories), nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "list_tasks",
		Description: "List the granular tasks inside a story (ordered by position), or all tasks in a project (ordered by priority).",
		InputSchema: obj(map[string]any{
			"project":  strProp("Project ID (UUID) or key (required unless story_id is given)"),
			"story_id": strProp("Story UUID to list tasks for (optional)"),
		}),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			var f store.TaskFilter
			if s := str(args, "story_id"); s != "" {
				sid, err := uuid.Parse(s)
				if err != nil {
					return "", fmt.Errorf("invalid story_id: %w", err)
				}
				f.StoryID = &sid
			}
			if p := str(args, "project"); p != "" {
				proj, err := resolveProject(ctx, st, p)
				if err != nil {
					return "", err
				}
				if proj == nil {
					return "project not found", nil
				}
				f.ProjectID = &proj.ID
			}
			if f.StoryID == nil && f.ProjectID == nil {
				return "", fmt.Errorf("either project or story_id is required")
			}
			tasks, err := st.ListTasks(ctx, f)
			if err != nil {
				return "", err
			}
			return toJSON(tasks), nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "next_task",
		Description: "Return the highest-priority unclaimed task (status=todo). Call this to find your next assignment. Optionally filter by project or language.",
		InputSchema: obj(map[string]any{
			"project":  strProp("Project ID (UUID) or key (optional)"),
			"language": strProp("Programming language filter, e.g. 'go' (optional)"),
		}),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			f := store.ClaimFilter{}
			if s := str(args, "project"); s != "" {
				proj, err := resolveProject(ctx, st, s)
				if err != nil {
					return "", err
				}
				if proj != nil {
					f.ProjectID = &proj.ID
				}
			}
			if lang := str(args, "language"); lang != "" {
				f.Language = &lang
			}
			task, err := st.NextClaimableTask(ctx, f)
			if err != nil {
				return "", err
			}
			if task == nil {
				return "no tasks available", nil
			}
			return toJSON(task), nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "claim_task",
		Description: "Atomically claim a task for this agent; the parent story moves to in_progress. Returns an error if another agent already claimed it. Always call this before starting work on a task. The response includes only the project context and skills your session has not seen yet — full on the first claim, deltas afterwards.",
		InputSchema: obj(map[string]any{
			"task_id": strProp("Task UUID to claim"),
			"agent":   strProp("Agent identifier, e.g. 'claude-sonnet-4-6' or a custom name"),
			"session": strProp("Session/conversation id — reuse the same value for every claim in one conversation, use a fresh value in a new conversation; pass your agent name if you have no session concept"),
		}, "task_id", "agent", "session"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			id, err := uuid.Parse(str(args, "task_id"))
			if err != nil {
				return "", fmt.Errorf("invalid task_id: %w", err)
			}
			task, err := st.ClaimTask(ctx, id, str(args, "agent"))
			if err != nil {
				return "", err
			}
			if task == nil {
				return "", fmt.Errorf("task already claimed or not found")
			}
			resp := map[string]any{"task": task}
			// The claim already happened — context delivery is best effort.
			delta, derr := st.DeliverTaskContext(ctx, str(args, "session"), str(args, "agent"), task)
			if derr != nil {
				resp["context_error"] = derr.Error()
			} else {
				resp["context"] = map[string]any{
					"full_project_context": delta.FullProject,
					"markdown":             agentsmd.BuildDelta(delta, agentsmd.WorkflowMCP()),
				}
			}
			return toJSON(resp), nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "progress_task",
		Description: "Append a progress note to the task's result log. Use this to record findings or intermediate steps while working.",
		InputSchema: obj(map[string]any{
			"task_id": strProp("Task UUID"),
			"note":    strProp("Progress note to append"),
		}, "task_id", "note"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			id, err := uuid.Parse(str(args, "task_id"))
			if err != nil {
				return "", fmt.Errorf("invalid task_id: %w", err)
			}
			task, err := st.ProgressTask(ctx, id, str(args, "note"))
			if err != nil {
				return "", err
			}
			if task == nil {
				return "task not found", nil
			}
			return toJSON(task), nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "complete_task",
		Description: "Mark a task as done. When the story's last open task completes, the story is marked done automatically. Provide a clear summary of what was accomplished and how acceptance criteria were met.",
		InputSchema: obj(map[string]any{
			"task_id": strProp("Task UUID"),
			"result":  strProp("Summary of what was accomplished"),
		}, "task_id", "result"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			id, err := uuid.Parse(str(args, "task_id"))
			if err != nil {
				return "", fmt.Errorf("invalid task_id: %w", err)
			}
			if _, err := st.CompleteTask(ctx, id, str(args, "result")); err != nil {
				return "", err
			}
			return "task marked as done", nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "fail_task",
		Description: "Mark a task as failed. The parent story is not auto-failed; explain what went wrong and what was tried so a planner can reassign or adjust.",
		InputSchema: obj(map[string]any{
			"task_id": strProp("Task UUID"),
			"error":   strProp("What went wrong and what was tried"),
		}, "task_id", "error"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			id, err := uuid.Parse(str(args, "task_id"))
			if err != nil {
				return "", fmt.Errorf("invalid task_id: %w", err)
			}
			if _, err := st.FailTask(ctx, id, str(args, "error")); err != nil {
				return "", err
			}
			return "task marked as failed", nil
		},
	})

	if err := srv.Run(ctx); err != nil {
		log.Fatalf("mcp server: %v", err)
	}
}

func resolveProject(ctx context.Context, st store.Store, param string) (*model.Project, error) {
	if id, err := uuid.Parse(param); err == nil {
		return st.GetProject(ctx, id)
	}
	return st.GetProjectByKey(ctx, param)
}

func str(args map[string]any, key string) string {
	if v, ok := args[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func toJSON(v any) string {
	data, _ := json.MarshalIndent(v, "", "  ")
	return string(data)
}

func obj(properties map[string]any, required ...string) map[string]any {
	if properties == nil {
		properties = map[string]any{}
	}
	schema := map[string]any{"type": "object", "properties": properties}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func strProp(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}
