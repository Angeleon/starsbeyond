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

	// Breakdowns
	ListBreakdowns(ctx context.Context, projectID uuid.UUID) ([]model.Breakdown, error)
	GetBreakdown(ctx context.Context, id uuid.UUID) (*model.Breakdown, error)
	CreateBreakdown(ctx context.Context, p CreateBreakdownParams) (*model.Breakdown, error)
	UpdateBreakdown(ctx context.Context, p UpdateBreakdownParams) (*model.Breakdown, error)
	DeleteBreakdown(ctx context.Context, id uuid.UUID) error

	// Tasks
	ListTasks(ctx context.Context, f TaskFilter) ([]model.Task, error)
	GetTask(ctx context.Context, id uuid.UUID) (*model.Task, error)
	CreateTask(ctx context.Context, p CreateTaskParams) (*model.Task, error)
	UpdateTask(ctx context.Context, p UpdateTaskParams) (*model.Task, error)
	DeleteTask(ctx context.Context, id uuid.UUID) error

	// Agent operations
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

type CreateBreakdownParams struct {
	ProjectID   uuid.UUID
	Title       string
	Description string
}

type UpdateBreakdownParams struct {
	ID          uuid.UUID
	Title       string
	Description string
	Position    int
	Status      model.BreakdownStatus
}

type CreateTaskParams struct {
	ProjectID   uuid.UUID
	BreakdownID *uuid.UUID
	Title       string
	Description string
	Verify      string
	Acceptance  string
	Priority    model.Priority
}

type UpdateTaskParams struct {
	ID          uuid.UUID
	BreakdownID *uuid.UUID
	Title       string
	Description string
	Verify      string
	Acceptance  string
	Priority    model.Priority
	Status      model.TaskStatus
}

type TaskFilter struct {
	ProjectID   *uuid.UUID
	BreakdownID *uuid.UUID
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
