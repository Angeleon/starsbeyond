package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/angeleon/starsbeyond/internal/model"
)

// Store is the single dependency injected into all handlers.
type Store interface {
	// Projects
	ListProjects(ctx context.Context) ([]model.ProjectWithCounts, error)
	GetProject(ctx context.Context, id uuid.UUID) (*model.Project, error)
	GetProjectByKey(ctx context.Context, key string) (*model.Project, error)
	CreateProject(ctx context.Context, p CreateProjectParams) (*model.Project, error)
	UpdateProject(ctx context.Context, p UpdateProjectParams) (*model.Project, error)
	DeleteProject(ctx context.Context, id uuid.UUID) error

	// Features
	ListFeatures(ctx context.Context, projectID uuid.UUID) ([]model.Feature, error)
	GetFeature(ctx context.Context, id uuid.UUID) (*model.Feature, error)
	CreateFeature(ctx context.Context, p CreateFeatureParams) (*model.Feature, error)
	UpdateFeature(ctx context.Context, p UpdateFeatureParams) (*model.Feature, error)
	DeleteFeature(ctx context.Context, id uuid.UUID) error

	// Stories
	ListStories(ctx context.Context, f StoryFilter) ([]model.Story, error)
	GetStory(ctx context.Context, id uuid.UUID) (*model.Story, error)
	CreateStory(ctx context.Context, p CreateStoryParams) (*model.Story, error)
	UpdateStory(ctx context.Context, p UpdateStoryParams) (*model.Story, error)
	DeleteStory(ctx context.Context, id uuid.UUID) error

	// Tasks (granular units of work inside a story)
	ListTasks(ctx context.Context, f TaskFilter) ([]model.Task, error)
	GetTask(ctx context.Context, id uuid.UUID) (*model.Task, error)
	CreateTask(ctx context.Context, p CreateTaskParams) (*model.Task, error)
	UpdateTask(ctx context.Context, p UpdateTaskParams) (*model.Task, error)
	DeleteTask(ctx context.Context, id uuid.UUID) error

	// Agent operations. Agents claim and execute granular tasks; the parent
	// story's status rolls up automatically (claim → in_progress, last task
	// done → done). UpdateStory remains the manual override.
	NextClaimableTask(ctx context.Context, f ClaimFilter) (*model.Task, error)
	ClaimTask(ctx context.Context, id uuid.UUID, agentID string) (*model.Task, error)
	ProgressTask(ctx context.Context, id uuid.UUID, note string) (*model.Task, error)
	CompleteTask(ctx context.Context, id uuid.UUID, result string) (*model.Task, error)
	FailTask(ctx context.Context, id uuid.UUID, errMsg string) (*model.Task, error)

	// Context files
	ListContextFiles(ctx context.Context, projectID *uuid.UUID) ([]model.ContextFile, error)
	GetContextFile(ctx context.Context, id uuid.UUID) (*model.ContextFile, error)
	CreateContextFile(ctx context.Context, p CreateContextFileParams) (*model.ContextFile, error)
	UpdateContextFile(ctx context.Context, p UpdateContextFileParams) (*model.ContextFile, error)
	DeleteContextFile(ctx context.Context, id uuid.UUID) error

	// Skills
	ListSkills(ctx context.Context, projectID *uuid.UUID) ([]model.Skill, error)
	GetSkill(ctx context.Context, id uuid.UUID) (*model.Skill, error)
	CreateSkill(ctx context.Context, p CreateSkillParams) (*model.Skill, error)
	UpdateSkill(ctx context.Context, p UpdateSkillParams) (*model.Skill, error)
	DeleteSkill(ctx context.Context, id uuid.UUID) error
}

// --- Param types ---

type CreateProjectParams struct {
	Key         string
	Name        string
	Description string
	RepoPath    string
	Languages   []string
}

type UpdateProjectParams struct {
	ID          uuid.UUID
	Key         string
	Name        string
	Description string
	RepoPath    string
	Languages   []string
	Status      model.ProjectStatus
}

type CreateFeatureParams struct {
	ProjectID   uuid.UUID
	Title       string
	Description string
}

type UpdateFeatureParams struct {
	ID          uuid.UUID
	Title       string
	Description string
	Position    int
	Status      model.FeatureStatus
}

type CreateStoryParams struct {
	ProjectID   uuid.UUID
	FeatureID *uuid.UUID
	Title       string
	Description string
	Verify      string
	Acceptance  string
	Priority    model.Priority
}

type UpdateStoryParams struct {
	ID          uuid.UUID
	FeatureID *uuid.UUID
	Title       string
	Description string
	Verify      string
	Acceptance  string
	Priority    model.Priority
	Status      model.StoryStatus
}

type StoryFilter struct {
	ProjectID   *uuid.UUID
	FeatureID *uuid.UUID
}

type CreateTaskParams struct {
	StoryID     uuid.UUID
	Title       string
	Description string
	Verify      string
	Acceptance  string
	Priority    model.Priority
}

type UpdateTaskParams struct {
	ID          uuid.UUID
	Title       string
	Description string
	Verify      string
	Acceptance  string
	Priority    model.Priority
	Status      model.TaskStatus
	Position    int
}

type TaskFilter struct {
	ProjectID *uuid.UUID
	StoryID   *uuid.UUID
}

type ClaimFilter struct {
	ProjectID *uuid.UUID
	Language  *string
}

type CreateContextFileParams struct {
	ProjectID *uuid.UUID
	Name      string
	Body      string
}

type UpdateContextFileParams struct {
	ID   uuid.UUID
	Name string
	Body string
}

type CreateSkillParams struct {
	ProjectID *uuid.UUID
	Name      string
	Body      string
}

type UpdateSkillParams struct {
	ID   uuid.UUID
	Name string
	Body string
}
