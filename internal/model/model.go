package model

import (
	"time"

	"github.com/google/uuid"
)

type ProjectStatus string

const (
	ProjectActive    ProjectStatus = "active"
	ProjectPaused    ProjectStatus = "paused"
	ProjectCompleted ProjectStatus = "completed"
	ProjectArchived  ProjectStatus = "archived"
)

type FeatureStatus string

const (
	FeaturePending    FeatureStatus = "pending"
	FeatureInProgress FeatureStatus = "in_progress"
	FeatureCompleted  FeatureStatus = "completed"
)

type StoryStatus string

const (
	StoryTodo       StoryStatus = "todo"
	StoryClaimed    StoryStatus = "claimed"
	StoryInProgress StoryStatus = "in_progress"
	StoryDone       StoryStatus = "done"
	StoryFailed     StoryStatus = "failed"
)

type TaskStatus string

const (
	TaskTodo       TaskStatus = "todo"
	TaskClaimed    TaskStatus = "claimed"
	TaskInProgress TaskStatus = "in_progress"
	TaskDone       TaskStatus = "done"
	TaskFailed     TaskStatus = "failed"
)

type Priority string

const (
	PriorityLow      Priority = "low"
	PriorityMedium   Priority = "medium"
	PriorityHigh     Priority = "high"
	PriorityCritical Priority = "critical"
)

var PriorityOrder = map[Priority]int{
	PriorityCritical: 4,
	PriorityHigh:     3,
	PriorityMedium:   2,
	PriorityLow:      1,
}

type Project struct {
	ID          uuid.UUID     `json:"id"`
	Key         *string       `json:"key,omitempty"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	RepoPath    string        `json:"repo_path"`
	Languages   []string      `json:"languages"`
	Status      ProjectStatus `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type Feature struct {
	ID          uuid.UUID       `json:"id"`
	ProjectID   uuid.UUID       `json:"project_id"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Position    int             `json:"position"`
	Status      FeatureStatus `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type Story struct {
	ID          uuid.UUID  `json:"id"`
	ProjectID   uuid.UUID  `json:"project_id"`
	FeatureID *uuid.UUID `json:"feature_id,omitempty"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Verify      string     `json:"verify"`
	Acceptance  string     `json:"acceptance"`
	Status      StoryStatus `json:"status"`
	Priority    Priority   `json:"priority"`
	ClaimedBy   *string    `json:"claimed_by,omitempty"`
	ClaimedAt   *time.Time `json:"claimed_at,omitempty"`
	Result      *string    `json:"result,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Task is the granular unit of work inside a Story; it is what agents claim
// and execute. ProjectID is denormalized from the parent story so claim
// queries stay single-collection.
type Task struct {
	ID          uuid.UUID  `json:"id"`
	ProjectID   uuid.UUID  `json:"project_id"`
	StoryID     uuid.UUID  `json:"story_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Verify      string     `json:"verify"`
	Acceptance  string     `json:"acceptance"`
	Status      TaskStatus `json:"status"`
	Priority    Priority   `json:"priority"`
	Position    int        `json:"position"`
	ClaimedBy   *string    `json:"claimed_by,omitempty"`
	ClaimedAt   *time.Time `json:"claimed_at,omitempty"`
	Result      *string    `json:"result,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ContextFile struct {
	ID        uuid.UUID  `json:"id"`
	ProjectID *uuid.UUID `json:"project_id,omitempty"`
	Name      string     `json:"name"`
	Body      string     `json:"body"`
	CreatedAt time.Time  `json:"created_at"`
}

type Skill struct {
	ID        uuid.UUID  `json:"id"`
	ProjectID *uuid.UUID `json:"project_id,omitempty"`
	Name      string     `json:"name"`
	Body      string     `json:"body"`
	CreatedAt time.Time  `json:"created_at"`
}

// ProjectWithCounts is used on the dashboard.
type ProjectWithCounts struct {
	Project
	TotalStories    int `json:"total_stories"`
	DoneStories     int `json:"done_stories"`
	FailedStories   int `json:"failed_stories"`
	PendingStories  int `json:"pending_stories"`
}
