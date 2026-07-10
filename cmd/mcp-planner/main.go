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
	srv := mcp.New("starsbeyond-planner", "1.0.0")

	// --- Projects ---

	srv.Add(&mcp.Tool{
		Name:        "list_projects",
		Description: "List all projects with story counts.",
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
		Name:        "create_project",
		Description: "Create a new project. The key is a short slug used in URLs and story queries.",
		InputSchema: obj(map[string]any{
			"key":         strProp("Short unique identifier, e.g. 'sb'"),
			"name":        strProp("Project name"),
			"description": strProp("What this project is about"),
			"repo_path":   strProp("Absolute path to the git repository"),
			"languages": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "string"},
				"description": "Programming languages used, e.g. [\"go\", \"typescript\"]",
			},
		}, "key", "name"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			proj, err := st.CreateProject(ctx, store.CreateProjectParams{
				Key:         str(args, "key"),
				Name:        str(args, "name"),
				Description: str(args, "description"),
				RepoPath:    str(args, "repo_path"),
				Languages:   strSlice(args, "languages"),
			})
			if err != nil {
				return "", err
			}
			return toJSON(proj), nil
		},
	})

	// --- Features ---

	srv.Add(&mcp.Tool{
		Name:        "list_features",
		Description: "List all features (phases/milestones) for a project, ordered by position.",
		InputSchema: obj(map[string]any{
			"project": strProp("Project ID (UUID) or key"),
		}, "project"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			proj, err := resolveProject(ctx, st, str(args, "project"))
			if err != nil {
				return "", err
			}
			if proj == nil {
				return "project not found", nil
			}
			features, err := st.ListFeatures(ctx, proj.ID)
			if err != nil {
				return "", err
			}
			return toJSON(features), nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "create_feature",
		Description: "Create a new feature (a cohesive piece of functionality) for a project. Features group related stories and are ordered by position.",
		InputSchema: obj(map[string]any{
			"project":     strProp("Project ID (UUID) or key"),
			"title":       strProp("Feature title"),
			"description": strProp("What this phase covers"),
		}, "project", "title"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			proj, err := resolveProject(ctx, st, str(args, "project"))
			if err != nil {
				return "", err
			}
			if proj == nil {
				return "project not found", nil
			}
			ft, err := st.CreateFeature(ctx, store.CreateFeatureParams{
				ProjectID:   proj.ID,
				Title:       str(args, "title"),
				Description: str(args, "description"),
			})
			if err != nil {
				return "", err
			}
			return toJSON(ft), nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "update_feature",
		Description: "Update a feature's title, description, position, or status. Omitted fields keep their current values.",
		InputSchema: obj(map[string]any{
			"feature_id": strProp("Feature UUID"),
			"title":        strProp("New title (optional)"),
			"description":  strProp("New description (optional)"),
			"position":     map[string]any{"type": "integer", "description": "Display order (optional)"},
			"status": map[string]any{
				"type":        "string",
				"enum":        []string{"pending", "in_progress", "completed"},
				"description": "New status (optional)",
			},
		}, "feature_id"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			id, err := uuid.Parse(str(args, "feature_id"))
			if err != nil {
				return "", fmt.Errorf("invalid feature_id: %w", err)
			}
			existing, err := st.GetFeature(ctx, id)
			if err != nil {
				return "", err
			}
			if existing == nil {
				return "feature not found", nil
			}

			title := str(args, "title")
			if title == "" {
				title = existing.Title
			}
			description := str(args, "description")
			if description == "" {
				description = existing.Description
			}
			position := existing.Position
			if v, ok := args["position"]; ok {
				if n, ok := v.(float64); ok {
					position = int(n)
				}
			}
			status := existing.Status
			if s := str(args, "status"); s != "" {
				status = model.FeatureStatus(s)
			}

			ft, err := st.UpdateFeature(ctx, store.UpdateFeatureParams{
				ID:          id,
				Title:       title,
				Description: description,
				Position:    position,
				Status:      status,
			})
			if err != nil {
				return "", err
			}
			return toJSON(ft), nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "delete_feature",
		Description: "Delete a feature. Stories assigned to it become unassigned (feature_id set to null).",
		InputSchema: obj(map[string]any{
			"feature_id": strProp("Feature UUID"),
		}, "feature_id"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			id, err := uuid.Parse(str(args, "feature_id"))
			if err != nil {
				return "", fmt.Errorf("invalid feature_id: %w", err)
			}
			if err := st.DeleteFeature(ctx, id); err != nil {
				return "", err
			}
			return "feature deleted", nil
		},
	})

	// --- Stories ---

	srv.Add(&mcp.Tool{
		Name:        "list_stories",
		Description: "List stories for a project ordered by priority. Optionally filter by feature.",
		InputSchema: obj(map[string]any{
			"project":      strProp("Project ID (UUID) or key"),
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
		Name:        "create_story",
		Description: "Create a new story. Include clear verify steps (how to confirm it's done) and acceptance criteria (what done looks like).",
		InputSchema: obj(map[string]any{
			"project":      strProp("Project ID (UUID) or key"),
			"feature_id": strProp("Feature UUID to assign to (optional)"),
			"title":        strProp("Short story title"),
			"description":  strProp("What needs to be done and why"),
			"verify":       strProp("Commands or checks to verify completion"),
			"acceptance":   strProp("Acceptance criteria — measurable definition of done"),
			"priority": map[string]any{
				"type":        "string",
				"enum":        []string{"low", "medium", "high", "critical"},
				"description": "Story priority (default: medium)",
			},
		}, "project", "title", "description"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			proj, err := resolveProject(ctx, st, str(args, "project"))
			if err != nil {
				return "", err
			}
			if proj == nil {
				return "project not found", nil
			}

			priority := model.Priority(str(args, "priority"))
			if priority == "" {
				priority = model.PriorityMedium
			}

			var featureID *uuid.UUID
			if s := str(args, "feature_id"); s != "" {
				if bid, err := uuid.Parse(s); err == nil {
					featureID = &bid
				}
			}

			story, err := st.CreateStory(ctx, store.CreateStoryParams{
				ProjectID:   proj.ID,
				FeatureID: featureID,
				Title:       str(args, "title"),
				Description: str(args, "description"),
				Verify:      str(args, "verify"),
				Acceptance:  str(args, "acceptance"),
				Priority:    priority,
			})
			if err != nil {
				return "", err
			}
			return toJSON(story), nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "update_story",
		Description: "Update a story's fields. Omitted fields keep their current values. To remove a feature assignment pass feature_id as empty string.",
		InputSchema: obj(map[string]any{
			"story_id":      strProp("Story UUID"),
			"feature_id": strProp("Feature UUID (empty string to remove assignment)"),
			"title":        strProp("New title"),
			"description":  strProp("New description"),
			"verify":       strProp("New verification steps"),
			"acceptance":   strProp("New acceptance criteria"),
			"priority": map[string]any{
				"type": "string",
				"enum": []string{"low", "medium", "high", "critical"},
			},
			"status": map[string]any{
				"type": "string",
				"enum": []string{"todo", "claimed", "in_progress", "done", "failed"},
			},
		}, "story_id"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			id, err := uuid.Parse(str(args, "story_id"))
			if err != nil {
				return "", fmt.Errorf("invalid story_id: %w", err)
			}
			existing, err := st.GetStory(ctx, id)
			if err != nil {
				return "", err
			}
			if existing == nil {
				return "story not found", nil
			}

			title := str(args, "title")
			if title == "" {
				title = existing.Title
			}
			description := str(args, "description")
			if description == "" {
				description = existing.Description
			}
			verify := str(args, "verify")
			if verify == "" {
				verify = existing.Verify
			}
			acceptance := str(args, "acceptance")
			if acceptance == "" {
				acceptance = existing.Acceptance
			}
			priority := model.Priority(str(args, "priority"))
			if priority == "" {
				priority = existing.Priority
			}
			status := model.StoryStatus(str(args, "status"))
			if status == "" {
				status = existing.Status
			}

			var featureID *uuid.UUID
			if raw, present := args["feature_id"]; present {
				if s, ok := raw.(string); ok && s != "" {
					if bid, err := uuid.Parse(s); err == nil {
						featureID = &bid
					}
				}
				// empty string → featureID stays nil (removes assignment)
			} else {
				featureID = existing.FeatureID
			}

			story, err := st.UpdateStory(ctx, store.UpdateStoryParams{
				ID:          id,
				FeatureID: featureID,
				Title:       title,
				Description: description,
				Verify:      verify,
				Acceptance:  acceptance,
				Priority:    priority,
				Status:      status,
			})
			if err != nil {
				return "", err
			}
			return toJSON(story), nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "delete_story",
		Description: "Permanently delete a story and all of its tasks.",
		InputSchema: obj(map[string]any{
			"story_id": strProp("Story UUID"),
		}, "story_id"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			id, err := uuid.Parse(str(args, "story_id"))
			if err != nil {
				return "", fmt.Errorf("invalid story_id: %w", err)
			}
			if err := st.DeleteStory(ctx, id); err != nil {
				return "", err
			}
			return "story deleted", nil
		},
	})

	// --- Tasks (granular units of work inside a story) ---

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
		Name:        "create_task",
		Description: "Create a granular task inside a story. Tasks are what agents claim and execute; keep them small and independently verifiable.",
		InputSchema: obj(map[string]any{
			"story_id":    strProp("Story UUID the task belongs to"),
			"title":       strProp("Short task title"),
			"description": strProp("What needs to be done and why"),
			"verify":      strProp("Commands or checks to verify completion"),
			"acceptance":  strProp("Acceptance criteria — measurable definition of done"),
			"priority": map[string]any{
				"type":        "string",
				"enum":        []string{"low", "medium", "high", "critical"},
				"description": "Task priority (default: medium)",
			},
		}, "story_id", "title", "description"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			sid, err := uuid.Parse(str(args, "story_id"))
			if err != nil {
				return "", fmt.Errorf("invalid story_id: %w", err)
			}
			priority := model.Priority(str(args, "priority"))
			if priority == "" {
				priority = model.PriorityMedium
			}
			task, err := st.CreateTask(ctx, store.CreateTaskParams{
				StoryID:     sid,
				Title:       str(args, "title"),
				Description: str(args, "description"),
				Verify:      str(args, "verify"),
				Acceptance:  str(args, "acceptance"),
				Priority:    priority,
			})
			if err != nil {
				return "", err
			}
			return toJSON(task), nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "update_task",
		Description: "Update a task's fields. Omitted fields keep their current values.",
		InputSchema: obj(map[string]any{
			"task_id":     strProp("Task UUID"),
			"title":       strProp("New title"),
			"description": strProp("New description"),
			"verify":      strProp("New verification steps"),
			"acceptance":  strProp("New acceptance criteria"),
			"position":    map[string]any{"type": "integer", "description": "New position within the story"},
			"priority": map[string]any{
				"type": "string",
				"enum": []string{"low", "medium", "high", "critical"},
			},
			"status": map[string]any{
				"type": "string",
				"enum": []string{"todo", "claimed", "in_progress", "done", "failed"},
			},
		}, "task_id"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			id, err := uuid.Parse(str(args, "task_id"))
			if err != nil {
				return "", fmt.Errorf("invalid task_id: %w", err)
			}
			existing, err := st.GetTask(ctx, id)
			if err != nil {
				return "", err
			}
			if existing == nil {
				return "task not found", nil
			}

			title := str(args, "title")
			if title == "" {
				title = existing.Title
			}
			description := str(args, "description")
			if description == "" {
				description = existing.Description
			}
			verify := str(args, "verify")
			if verify == "" {
				verify = existing.Verify
			}
			acceptance := str(args, "acceptance")
			if acceptance == "" {
				acceptance = existing.Acceptance
			}
			priority := model.Priority(str(args, "priority"))
			if priority == "" {
				priority = existing.Priority
			}
			status := model.TaskStatus(str(args, "status"))
			if status == "" {
				status = existing.Status
			}
			position := existing.Position
			if raw, ok := args["position"].(float64); ok {
				position = int(raw)
			}

			task, err := st.UpdateTask(ctx, store.UpdateTaskParams{
				ID:          id,
				Title:       title,
				Description: description,
				Verify:      verify,
				Acceptance:  acceptance,
				Priority:    priority,
				Status:      status,
				Position:    position,
			})
			if err != nil {
				return "", err
			}
			return toJSON(task), nil
		},
	})

	srv.Add(&mcp.Tool{
		Name:        "delete_task",
		Description: "Permanently delete a task.",
		InputSchema: obj(map[string]any{
			"task_id": strProp("Task UUID"),
		}, "task_id"),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			id, err := uuid.Parse(str(args, "task_id"))
			if err != nil {
				return "", fmt.Errorf("invalid task_id: %w", err)
			}
			if err := st.DeleteTask(ctx, id); err != nil {
				return "", err
			}
			return "task deleted", nil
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

func strSlice(args map[string]any, key string) []string {
	v, ok := args[key]
	if !ok {
		return nil
	}
	if items, ok := v.([]any); ok {
		out := make([]string, 0, len(items))
		for _, item := range items {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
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
