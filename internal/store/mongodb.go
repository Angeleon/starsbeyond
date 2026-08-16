package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/angeleon/starsbeyond/internal/model"
	"github.com/google/uuid"
)

// Mongo implements Store backed by MongoDB.
type Mongo struct {
	db *mongo.Database
}

// NewMongo creates a Mongo store and ensures required indexes exist.
func NewMongo(client *mongo.Client, dbName string) (*Mongo, error) {
	m := &Mongo{db: client.Database(dbName)}
	if err := m.ensureIndexes(context.Background()); err != nil {
		return nil, fmt.Errorf("store.NewMongo indexes: %w", err)
	}
	return m, nil
}

var _ Store = (*Mongo)(nil)

func (m *Mongo) ensureIndexes(ctx context.Context) error {
	type idxSpec struct {
		col  string
		model mongo.IndexModel
	}
	specs := []idxSpec{
		{
			col: "projects",
			model: mongo.IndexModel{
				Keys:    bson.D{{Key: "key", Value: 1}},
				Options: options.Index().SetUnique(true).SetSparse(true),
			},
		},
		{
			col: "stories",
			model: mongo.IndexModel{
				Keys: bson.D{{Key: "status", Value: 1}, {Key: "project_id", Value: 1}},
			},
		},
		{
			col: "stories",
			model: mongo.IndexModel{
				Keys: bson.D{{Key: "feature_id", Value: 1}},
			},
		},
		{
			col: "features",
			model: mongo.IndexModel{
				Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "position", Value: 1}},
			},
		},
		{
			col: "tasks",
			model: mongo.IndexModel{
				Keys: bson.D{{Key: "status", Value: 1}, {Key: "project_id", Value: 1}},
			},
		},
		{
			col: "tasks",
			model: mongo.IndexModel{
				Keys: bson.D{{Key: "story_id", Value: 1}, {Key: "position", Value: 1}},
			},
		},
		{
			col: "context_deliveries",
			model: mongo.IndexModel{
				Keys: bson.D{{Key: "session", Value: 1}},
			},
		},
		{
			// GC of dead sessions only — freshness is per-session, not time-based.
			col: "context_deliveries",
			model: mongo.IndexModel{
				Keys:    bson.D{{Key: "delivered_at", Value: 1}},
				Options: options.Index().SetExpireAfterSeconds(30 * 24 * 3600),
			},
		},
	}
	for _, s := range specs {
		if _, err := m.db.Collection(s.col).Indexes().CreateOne(ctx, s.model); err != nil {
			return fmt.Errorf("index %s: %w", s.col, err)
		}
	}
	return nil
}

// col returns the named collection.
func (m *Mongo) col(name string) *mongo.Collection {
	return m.db.Collection(name)
}

// --- BSON document types -------------------------------------------------------

type projectDoc struct {
	ID          string    `bson:"_id"`
	Key         *string   `bson:"key,omitempty"`
	Name        string    `bson:"name"`
	Description string    `bson:"description"`
	RepoPath    string    `bson:"repo_path"`
	Languages   []string  `bson:"languages"`
	Status      string    `bson:"status"`
	CreatedAt   time.Time `bson:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at"`
}

func (d *projectDoc) toModel() *model.Project {
	id, _ := uuid.Parse(d.ID)
	langs := d.Languages
	if langs == nil {
		langs = []string{}
	}
	return &model.Project{
		ID:          id,
		Key:         d.Key,
		Name:        d.Name,
		Description: d.Description,
		RepoPath:    d.RepoPath,
		Languages:   langs,
		Status:      model.ProjectStatus(d.Status),
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

type featureDoc struct {
	ID          string    `bson:"_id"`
	ProjectID   string    `bson:"project_id"`
	Title       string    `bson:"title"`
	Description string    `bson:"description"`
	Position    int       `bson:"position"`
	Status      string    `bson:"status"`
	CreatedAt   time.Time `bson:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at"`
}

func (d *featureDoc) toModel() *model.Feature {
	id, _ := uuid.Parse(d.ID)
	pid, _ := uuid.Parse(d.ProjectID)
	return &model.Feature{
		ID:          id,
		ProjectID:   pid,
		Title:       d.Title,
		Description: d.Description,
		Position:    d.Position,
		Status:      model.FeatureStatus(d.Status),
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

type storyDoc struct {
	ID          string     `bson:"_id"`
	ProjectID   string     `bson:"project_id"`
	FeatureID *string    `bson:"feature_id,omitempty"`
	Title       string     `bson:"title"`
	Description string     `bson:"description"`
	Verify      string     `bson:"verify"`
	Acceptance  string     `bson:"acceptance"`
	Status      string     `bson:"status"`
	Priority    string     `bson:"priority"`
	ClaimedBy   *string    `bson:"claimed_by,omitempty"`
	ClaimedAt   *time.Time `bson:"claimed_at,omitempty"`
	Result      *string    `bson:"result,omitempty"`
	CreatedAt   time.Time  `bson:"created_at"`
	UpdatedAt   time.Time  `bson:"updated_at"`
}

func (d *storyDoc) toModel() *model.Story {
	id, _ := uuid.Parse(d.ID)
	pid, _ := uuid.Parse(d.ProjectID)
	t := &model.Story{
		ID:          id,
		ProjectID:   pid,
		Title:       d.Title,
		Description: d.Description,
		Verify:      d.Verify,
		Acceptance:  d.Acceptance,
		Status:      model.StoryStatus(d.Status),
		Priority:    model.Priority(d.Priority),
		ClaimedBy:   d.ClaimedBy,
		ClaimedAt:   d.ClaimedAt,
		Result:      d.Result,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
	if d.FeatureID != nil {
		bid, _ := uuid.Parse(*d.FeatureID)
		t.FeatureID = &bid
	}
	return t
}

type taskDoc struct {
	ID          string     `bson:"_id"`
	ProjectID   string     `bson:"project_id"`
	StoryID     string     `bson:"story_id"`
	Title       string     `bson:"title"`
	Description string     `bson:"description"`
	Verify      string     `bson:"verify"`
	Acceptance  string     `bson:"acceptance"`
	Status      string     `bson:"status"`
	Priority    string     `bson:"priority"`
	Position    int        `bson:"position"`
	ClaimedBy   *string    `bson:"claimed_by,omitempty"`
	ClaimedAt   *time.Time `bson:"claimed_at,omitempty"`
	Result      *string    `bson:"result,omitempty"`
	CreatedAt   time.Time  `bson:"created_at"`
	UpdatedAt   time.Time  `bson:"updated_at"`
}

func (d *taskDoc) toModel() *model.Task {
	id, _ := uuid.Parse(d.ID)
	pid, _ := uuid.Parse(d.ProjectID)
	sid, _ := uuid.Parse(d.StoryID)
	return &model.Task{
		ID:          id,
		ProjectID:   pid,
		StoryID:     sid,
		Title:       d.Title,
		Description: d.Description,
		Verify:      d.Verify,
		Acceptance:  d.Acceptance,
		Status:      model.TaskStatus(d.Status),
		Priority:    model.Priority(d.Priority),
		Position:    d.Position,
		ClaimedBy:   d.ClaimedBy,
		ClaimedAt:   d.ClaimedAt,
		Result:      d.Result,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

type contextFileDoc struct {
	ID        string    `bson:"_id"`
	ProjectID *string   `bson:"project_id,omitempty"`
	Name      string    `bson:"name"`
	Body      string    `bson:"body"`
	CreatedAt time.Time `bson:"created_at"`
}

func (d *contextFileDoc) toModel() *model.ContextFile {
	id, _ := uuid.Parse(d.ID)
	cf := &model.ContextFile{ID: id, Name: d.Name, Body: d.Body, CreatedAt: d.CreatedAt}
	if d.ProjectID != nil {
		pid, _ := uuid.Parse(*d.ProjectID)
		cf.ProjectID = &pid
	}
	return cf
}

type skillDoc struct {
	ID        string    `bson:"_id"`
	ProjectID *string   `bson:"project_id,omitempty"`
	Name      string    `bson:"name"`
	Body      string    `bson:"body"`
	CreatedAt time.Time `bson:"created_at"`
}

func (d *skillDoc) toModel() *model.Skill {
	id, _ := uuid.Parse(d.ID)
	sk := &model.Skill{ID: id, Name: d.Name, Body: d.Body, CreatedAt: d.CreatedAt}
	if d.ProjectID != nil {
		pid, _ := uuid.Parse(*d.ProjectID)
		sk.ProjectID = &pid
	}
	return sk
}

// --- Priority pipeline stages --------------------------------------------------
// Adds _pri (4=critical .. 1=low) so aggregations can sort by priority DESC.
var addPriField = bson.D{{Key: "$addFields", Value: bson.D{
	{Key: "_pri", Value: bson.D{{Key: "$switch", Value: bson.D{
		{Key: "branches", Value: bson.A{
			bson.D{{Key: "case", Value: bson.D{{Key: "$eq", Value: bson.A{"$priority", "critical"}}}}, {Key: "then", Value: 4}},
			bson.D{{Key: "case", Value: bson.D{{Key: "$eq", Value: bson.A{"$priority", "high"}}}}, {Key: "then", Value: 3}},
			bson.D{{Key: "case", Value: bson.D{{Key: "$eq", Value: bson.A{"$priority", "medium"}}}}, {Key: "then", Value: 2}},
			bson.D{{Key: "case", Value: bson.D{{Key: "$eq", Value: bson.A{"$priority", "low"}}}}, {Key: "then", Value: 1}},
		}},
		{Key: "default", Value: 0},
	}}}},
}}}

var sortByPriority = bson.D{{Key: "$sort", Value: bson.D{
	{Key: "_pri", Value: -1},
	{Key: "created_at", Value: 1},
}}}

// --- Projects ------------------------------------------------------------------

func (m *Mongo) ListProjects(ctx context.Context) ([]model.ProjectWithCounts, error) {
	pipeline := bson.A{
		bson.D{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "stories"},
			{Key: "localField", Value: "_id"},
			{Key: "foreignField", Value: "project_id"},
			{Key: "as", Value: "_stories"},
		}}},
		bson.D{{Key: "$addFields", Value: bson.D{
			{Key: "total_stories", Value: bson.D{{Key: "$size", Value: "$_stories"}}},
			{Key: "done_stories", Value: bson.D{{Key: "$size", Value: bson.D{{Key: "$filter", Value: bson.D{
				{Key: "input", Value: "$_stories"}, {Key: "as", Value: "t"},
				{Key: "cond", Value: bson.D{{Key: "$eq", Value: bson.A{"$$t.status", "done"}}}},
			}}}}}},
			{Key: "failed_stories", Value: bson.D{{Key: "$size", Value: bson.D{{Key: "$filter", Value: bson.D{
				{Key: "input", Value: "$_stories"}, {Key: "as", Value: "t"},
				{Key: "cond", Value: bson.D{{Key: "$eq", Value: bson.A{"$$t.status", "failed"}}}},
			}}}}}},
			{Key: "pending_stories", Value: bson.D{{Key: "$size", Value: bson.D{{Key: "$filter", Value: bson.D{
				{Key: "input", Value: "$_stories"}, {Key: "as", Value: "t"},
				{Key: "cond", Value: bson.D{{Key: "$in", Value: bson.A{"$$t.status", bson.A{"todo", "claimed", "in_progress"}}}}},
			}}}}}},
		}}},
		bson.D{{Key: "$project", Value: bson.D{{Key: "_stories", Value: 0}}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "created_at", Value: -1}}}},
	}

	cursor, err := m.col("projects").Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("store.ListProjects: %w", err)
	}
	defer cursor.Close(ctx)

	// Project must be a named, exported field: the bson decoder skips the
	// promoted fields of an unexported embedded struct type, which would leave
	// every project field zero-valued. Using ",inline" on a named field still
	// flattens it into the parent document.
	type withCountsDoc struct {
		Project      projectDoc `bson:",inline"`
		TotalStories   int        `bson:"total_stories"`
		DoneStories    int        `bson:"done_stories"`
		FailedStories  int        `bson:"failed_stories"`
		PendingStories int        `bson:"pending_stories"`
	}
	var docs []withCountsDoc
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("store.ListProjects decode: %w", err)
	}
	result := make([]model.ProjectWithCounts, len(docs))
	for i, d := range docs {
		result[i] = model.ProjectWithCounts{
			Project:      *d.Project.toModel(),
			TotalStories:   d.TotalStories,
			DoneStories:    d.DoneStories,
			FailedStories:  d.FailedStories,
			PendingStories: d.PendingStories,
		}
	}
	return result, nil
}

func (m *Mongo) GetProject(ctx context.Context, id uuid.UUID) (*model.Project, error) {
	var doc projectDoc
	err := m.col("projects").FindOne(ctx, bson.D{{Key: "_id", Value: id.String()}}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetProject: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) GetProjectByKey(ctx context.Context, key string) (*model.Project, error) {
	var doc projectDoc
	err := m.col("projects").FindOne(ctx, bson.D{{Key: "key", Value: key}}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetProjectByKey: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) CreateProject(ctx context.Context, p CreateProjectParams) (*model.Project, error) {
	now := time.Now()
	doc := &projectDoc{
		ID:          uuid.New().String(),
		Name:        p.Name,
		Description: p.Description,
		RepoPath:    p.RepoPath,
		Languages:   p.Languages,
		Status:      string(model.ProjectActive),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if p.Key != "" {
		doc.Key = &p.Key
	}
	if _, err := m.col("projects").InsertOne(ctx, doc); err != nil {
		return nil, fmt.Errorf("store.CreateProject: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) UpdateProject(ctx context.Context, p UpdateProjectParams) (*model.Project, error) {
	setFields := bson.D{
		{Key: "name", Value: p.Name},
		{Key: "description", Value: p.Description},
		{Key: "repo_path", Value: p.RepoPath},
		{Key: "languages", Value: p.Languages},
		{Key: "status", Value: string(p.Status)},
		{Key: "updated_at", Value: time.Now()},
	}
	var update bson.D
	if p.Key != "" {
		setFields = append(setFields, bson.E{Key: "key", Value: p.Key})
		update = bson.D{{Key: "$set", Value: setFields}}
	} else {
		update = bson.D{
			{Key: "$set", Value: setFields},
			{Key: "$unset", Value: bson.D{{Key: "key", Value: ""}}},
		}
	}

	var doc projectDoc
	err := m.col("projects").FindOneAndUpdate(
		ctx,
		bson.D{{Key: "_id", Value: p.ID.String()}},
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.UpdateProject: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) DeleteProject(ctx context.Context, id uuid.UUID) error {
	if _, err := m.col("projects").DeleteOne(ctx, bson.D{{Key: "_id", Value: id.String()}}); err != nil {
		return fmt.Errorf("store.DeleteProject: %w", err)
	}
	return nil
}

// --- Features ----------------------------------------------------------------

func (m *Mongo) ListFeatures(ctx context.Context, projectID uuid.UUID) ([]model.Feature, error) {
	cursor, err := m.col("features").Find(ctx,
		bson.D{{Key: "project_id", Value: projectID.String()}},
		options.Find().SetSort(bson.D{{Key: "position", Value: 1}}),
	)
	if err != nil {
		return nil, fmt.Errorf("store.ListFeatures: %w", err)
	}
	defer cursor.Close(ctx)
	var docs []featureDoc
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("store.ListFeatures decode: %w", err)
	}
	result := make([]model.Feature, len(docs))
	for i, d := range docs {
		result[i] = *d.toModel()
	}
	return result, nil
}

func (m *Mongo) GetFeature(ctx context.Context, id uuid.UUID) (*model.Feature, error) {
	var doc featureDoc
	err := m.col("features").FindOne(ctx, bson.D{{Key: "_id", Value: id.String()}}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetFeature: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) CreateFeature(ctx context.Context, p CreateFeatureParams) (*model.Feature, error) {
	n, err := m.col("features").CountDocuments(ctx,
		bson.D{{Key: "project_id", Value: p.ProjectID.String()}})
	if err != nil {
		return nil, fmt.Errorf("store.CreateFeature count: %w", err)
	}
	now := time.Now()
	doc := &featureDoc{
		ID:          uuid.New().String(),
		ProjectID:   p.ProjectID.String(),
		Title:       p.Title,
		Description: p.Description,
		Position:    int(n),
		Status:      string(model.FeaturePending),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if _, err := m.col("features").InsertOne(ctx, doc); err != nil {
		return nil, fmt.Errorf("store.CreateFeature: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) UpdateFeature(ctx context.Context, p UpdateFeatureParams) (*model.Feature, error) {
	var doc featureDoc
	err := m.col("features").FindOneAndUpdate(
		ctx,
		bson.D{{Key: "_id", Value: p.ID.String()}},
		bson.D{{Key: "$set", Value: bson.D{
			{Key: "title", Value: p.Title},
			{Key: "description", Value: p.Description},
			{Key: "position", Value: p.Position},
			{Key: "status", Value: string(p.Status)},
			{Key: "updated_at", Value: time.Now()},
		}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.UpdateFeature: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) DeleteFeature(ctx context.Context, id uuid.UUID) error {
	if _, err := m.col("features").DeleteOne(ctx, bson.D{{Key: "_id", Value: id.String()}}); err != nil {
		return fmt.Errorf("store.DeleteFeature: %w", err)
	}
	return nil
}

// --- Stories ---------------------------------------------------------------------

func (m *Mongo) ListStories(ctx context.Context, f StoryFilter) ([]model.Story, error) {
	filter := bson.D{}
	if f.ProjectID != nil {
		filter = append(filter, bson.E{Key: "project_id", Value: f.ProjectID.String()})
	}
	if f.FeatureID != nil {
		filter = append(filter, bson.E{Key: "feature_id", Value: f.FeatureID.String()})
	}

	pipeline := bson.A{
		bson.D{{Key: "$match", Value: filter}},
		addPriField,
		sortByPriority,
		bson.D{{Key: "$project", Value: bson.D{{Key: "_pri", Value: 0}}}},
	}
	cursor, err := m.col("stories").Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("store.ListStories: %w", err)
	}
	defer cursor.Close(ctx)
	var docs []storyDoc
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("store.ListStories decode: %w", err)
	}
	result := make([]model.Story, len(docs))
	for i, d := range docs {
		result[i] = *d.toModel()
	}
	return result, nil
}

func (m *Mongo) GetStory(ctx context.Context, id uuid.UUID) (*model.Story, error) {
	var doc storyDoc
	err := m.col("stories").FindOne(ctx, bson.D{{Key: "_id", Value: id.String()}}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetStory: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) CreateStory(ctx context.Context, p CreateStoryParams) (*model.Story, error) {
	now := time.Now()
	doc := &storyDoc{
		ID:          uuid.New().String(),
		ProjectID:   p.ProjectID.String(),
		Title:       p.Title,
		Description: p.Description,
		Verify:      p.Verify,
		Acceptance:  p.Acceptance,
		Status:      string(model.StoryTodo),
		Priority:    string(p.Priority),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if p.FeatureID != nil {
		s := p.FeatureID.String()
		doc.FeatureID = &s
	}
	if _, err := m.col("stories").InsertOne(ctx, doc); err != nil {
		return nil, fmt.Errorf("store.CreateStory: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) UpdateStory(ctx context.Context, p UpdateStoryParams) (*model.Story, error) {
	setFields := bson.D{
		{Key: "title", Value: p.Title},
		{Key: "description", Value: p.Description},
		{Key: "verify", Value: p.Verify},
		{Key: "acceptance", Value: p.Acceptance},
		{Key: "priority", Value: string(p.Priority)},
		{Key: "status", Value: string(p.Status)},
		{Key: "updated_at", Value: time.Now()},
	}
	var update bson.D
	if p.FeatureID != nil {
		setFields = append(setFields, bson.E{Key: "feature_id", Value: p.FeatureID.String()})
		update = bson.D{{Key: "$set", Value: setFields}}
	} else {
		update = bson.D{
			{Key: "$set", Value: setFields},
			{Key: "$unset", Value: bson.D{{Key: "feature_id", Value: ""}}},
		}
	}

	var doc storyDoc
	err := m.col("stories").FindOneAndUpdate(
		ctx,
		bson.D{{Key: "_id", Value: p.ID.String()}},
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.UpdateStory: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) DeleteStory(ctx context.Context, id uuid.UUID) error {
	// Cascade: a task cannot exist without its story.
	if _, err := m.col("tasks").DeleteMany(ctx, bson.D{{Key: "story_id", Value: id.String()}}); err != nil {
		return fmt.Errorf("store.DeleteStory tasks: %w", err)
	}
	if _, err := m.col("stories").DeleteOne(ctx, bson.D{{Key: "_id", Value: id.String()}}); err != nil {
		return fmt.Errorf("store.DeleteStory: %w", err)
	}
	return nil
}

// --- Tasks ---------------------------------------------------------------------

func (m *Mongo) ListTasks(ctx context.Context, f TaskFilter) ([]model.Task, error) {
	// Within a story, position order is the natural reading order; across a
	// project, priority order matches how agents pick work.
	if f.StoryID != nil {
		filter := bson.D{{Key: "story_id", Value: f.StoryID.String()}}
		if f.ProjectID != nil {
			filter = append(filter, bson.E{Key: "project_id", Value: f.ProjectID.String()})
		}
		cursor, err := m.col("tasks").Find(ctx, filter,
			options.Find().SetSort(bson.D{{Key: "position", Value: 1}}))
		if err != nil {
			return nil, fmt.Errorf("store.ListTasks: %w", err)
		}
		defer cursor.Close(ctx)
		var docs []taskDoc
		if err := cursor.All(ctx, &docs); err != nil {
			return nil, fmt.Errorf("store.ListTasks decode: %w", err)
		}
		result := make([]model.Task, len(docs))
		for i, d := range docs {
			result[i] = *d.toModel()
		}
		return result, nil
	}

	filter := bson.D{}
	if f.ProjectID != nil {
		filter = append(filter, bson.E{Key: "project_id", Value: f.ProjectID.String()})
	}
	pipeline := bson.A{
		bson.D{{Key: "$match", Value: filter}},
		addPriField,
		sortByPriority,
		bson.D{{Key: "$project", Value: bson.D{{Key: "_pri", Value: 0}}}},
	}
	cursor, err := m.col("tasks").Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("store.ListTasks: %w", err)
	}
	defer cursor.Close(ctx)
	var docs []taskDoc
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("store.ListTasks decode: %w", err)
	}
	result := make([]model.Task, len(docs))
	for i, d := range docs {
		result[i] = *d.toModel()
	}
	return result, nil
}

func (m *Mongo) GetTask(ctx context.Context, id uuid.UUID) (*model.Task, error) {
	var doc taskDoc
	err := m.col("tasks").FindOne(ctx, bson.D{{Key: "_id", Value: id.String()}}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetTask: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) CreateTask(ctx context.Context, p CreateTaskParams) (*model.Task, error) {
	story, err := m.GetStory(ctx, p.StoryID)
	if err != nil {
		return nil, fmt.Errorf("store.CreateTask story lookup: %w", err)
	}
	if story == nil {
		return nil, fmt.Errorf("store.CreateTask: story %s not found", p.StoryID)
	}
	n, err := m.col("tasks").CountDocuments(ctx,
		bson.D{{Key: "story_id", Value: p.StoryID.String()}})
	if err != nil {
		return nil, fmt.Errorf("store.CreateTask count: %w", err)
	}
	now := time.Now()
	doc := &taskDoc{
		ID:          uuid.New().String(),
		ProjectID:   story.ProjectID.String(),
		StoryID:     p.StoryID.String(),
		Title:       p.Title,
		Description: p.Description,
		Verify:      p.Verify,
		Acceptance:  p.Acceptance,
		Status:      string(model.TaskTodo),
		Priority:    string(p.Priority),
		Position:    int(n),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if _, err := m.col("tasks").InsertOne(ctx, doc); err != nil {
		return nil, fmt.Errorf("store.CreateTask: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) UpdateTask(ctx context.Context, p UpdateTaskParams) (*model.Task, error) {
	var doc taskDoc
	err := m.col("tasks").FindOneAndUpdate(
		ctx,
		bson.D{{Key: "_id", Value: p.ID.String()}},
		bson.D{{Key: "$set", Value: bson.D{
			{Key: "title", Value: p.Title},
			{Key: "description", Value: p.Description},
			{Key: "verify", Value: p.Verify},
			{Key: "acceptance", Value: p.Acceptance},
			{Key: "priority", Value: string(p.Priority)},
			{Key: "status", Value: string(p.Status)},
			{Key: "position", Value: p.Position},
			{Key: "updated_at", Value: time.Now()},
		}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.UpdateTask: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) DeleteTask(ctx context.Context, id uuid.UUID) error {
	if _, err := m.col("tasks").DeleteOne(ctx, bson.D{{Key: "_id", Value: id.String()}}); err != nil {
		return fmt.Errorf("store.DeleteTask: %w", err)
	}
	return nil
}

// --- Context delivery ------------------------------------------------------------

type deliveryDoc struct {
	ID          string    `bson:"_id"` // <session>/<kind>/<item_id>
	Session     string    `bson:"session"`
	Agent       string    `bson:"agent"`
	Kind        string    `bson:"kind"`
	ItemID      string    `bson:"item_id"`
	Hash        string    `bson:"hash"`
	DeliveredAt time.Time `bson:"delivered_at"`
}

func contentHash(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func overviewHash(p *model.Project) string {
	key := ""
	if p.Key != nil {
		key = *p.Key
	}
	return contentHash(key, p.Name, p.Description, p.RepoPath, strings.Join(p.Languages, ","))
}

// deliveredHashes returns kind/item_id → hash for everything this session has
// already been sent.
func (m *Mongo) deliveredHashes(ctx context.Context, session string) (map[string]string, error) {
	cursor, err := m.col("context_deliveries").Find(ctx, bson.D{{Key: "session", Value: session}})
	if err != nil {
		return nil, fmt.Errorf("store.deliveredHashes: %w", err)
	}
	defer cursor.Close(ctx)
	var docs []deliveryDoc
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("store.deliveredHashes decode: %w", err)
	}
	seen := make(map[string]string, len(docs))
	for _, d := range docs {
		seen[d.Kind+"/"+d.ItemID] = d.Hash
	}
	return seen, nil
}

func (m *Mongo) recordDeliveries(ctx context.Context, session, agent string, docs []deliveryDoc) error {
	now := time.Now()
	for i := range docs {
		docs[i].ID = session + "/" + docs[i].Kind + "/" + docs[i].ItemID
		docs[i].Session = session
		docs[i].Agent = agent
		docs[i].DeliveredAt = now
		_, err := m.col("context_deliveries").ReplaceOne(ctx,
			bson.D{{Key: "_id", Value: docs[i].ID}}, docs[i],
			options.Replace().SetUpsert(true))
		if err != nil {
			return fmt.Errorf("store.recordDeliveries: %w", err)
		}
	}
	return nil
}

// projectContextItems loads the full relevant set for a project: overview,
// global + project context files, global + project skills.
func (m *Mongo) projectContextItems(ctx context.Context, projectID uuid.UUID) (*model.Project, []model.ContextFile, []model.Skill, error) {
	proj, err := m.GetProject(ctx, projectID)
	if err != nil {
		return nil, nil, nil, err
	}
	if proj == nil {
		return nil, nil, nil, fmt.Errorf("project %s not found", projectID)
	}
	globalCtx, err := m.ListContextFiles(ctx, nil)
	if err != nil {
		return nil, nil, nil, err
	}
	projectCtx, err := m.ListContextFiles(ctx, &projectID)
	if err != nil {
		return nil, nil, nil, err
	}
	globalSkills, err := m.ListSkills(ctx, nil)
	if err != nil {
		return nil, nil, nil, err
	}
	projectSkills, err := m.ListSkills(ctx, &projectID)
	if err != nil {
		return nil, nil, nil, err
	}
	return proj, append(globalCtx, projectCtx...), append(globalSkills, projectSkills...), nil
}

func (m *Mongo) DeliverTaskContext(ctx context.Context, session, agent string, task *model.Task) (*ContextDelta, error) {
	proj, files, skills, err := m.projectContextItems(ctx, task.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("store.DeliverTaskContext: %w", err)
	}
	seen, err := m.deliveredHashes(ctx, session)
	if err != nil {
		return nil, err
	}

	delta := &ContextDelta{}
	var pending []deliveryDoc

	if h := overviewHash(proj); seen["overview/"+proj.ID.String()] != h {
		delta.FullProject = true
		delta.Overview = proj
		pending = append(pending, deliveryDoc{Kind: "overview", ItemID: proj.ID.String(), Hash: h})
	}
	for _, cf := range files {
		if h := contentHash(cf.Name, cf.Body); seen["context_file/"+cf.ID.String()] != h {
			delta.ContextFiles = append(delta.ContextFiles, cf)
			pending = append(pending, deliveryDoc{Kind: "context_file", ItemID: cf.ID.String(), Hash: h})
		}
	}
	for _, sk := range skills {
		if h := contentHash(sk.Name, sk.Body); seen["skill/"+sk.ID.String()] != h {
			delta.Skills = append(delta.Skills, sk)
			pending = append(pending, deliveryDoc{Kind: "skill", ItemID: sk.ID.String(), Hash: h})
		}
	}

	story, err := m.GetStory(ctx, task.StoryID)
	if err != nil {
		return nil, fmt.Errorf("store.DeliverTaskContext story: %w", err)
	}
	if story != nil {
		featureTitle := ""
		if story.FeatureID != nil {
			if ft, err := m.GetFeature(ctx, *story.FeatureID); err == nil && ft != nil {
				featureTitle = ft.Title
			}
		}
		h := contentHash(story.Title, story.Description, story.Verify, story.Acceptance, featureTitle)
		if seen["story/"+story.ID.String()] != h {
			delta.Story = story
			delta.FeatureTitle = featureTitle
			pending = append(pending, deliveryDoc{Kind: "story", ItemID: story.ID.String(), Hash: h})
		}
	}

	if err := m.recordDeliveries(ctx, session, agent, pending); err != nil {
		return nil, err
	}
	return delta, nil
}

func (m *Mongo) RecordProjectContextDelivery(ctx context.Context, session, agent string, projectID uuid.UUID) error {
	proj, files, skills, err := m.projectContextItems(ctx, projectID)
	if err != nil {
		return fmt.Errorf("store.RecordProjectContextDelivery: %w", err)
	}
	pending := []deliveryDoc{{Kind: "overview", ItemID: proj.ID.String(), Hash: overviewHash(proj)}}
	for _, cf := range files {
		pending = append(pending, deliveryDoc{Kind: "context_file", ItemID: cf.ID.String(), Hash: contentHash(cf.Name, cf.Body)})
	}
	for _, sk := range skills {
		pending = append(pending, deliveryDoc{Kind: "skill", ItemID: sk.ID.String(), Hash: contentHash(sk.Name, sk.Body)})
	}
	return m.recordDeliveries(ctx, session, agent, pending)
}

func (m *Mongo) NextClaimableTask(ctx context.Context, f ClaimFilter) (*model.Task, error) {
	match := bson.D{{Key: "status", Value: "todo"}}
	if f.ProjectID != nil {
		match = append(match, bson.E{Key: "project_id", Value: f.ProjectID.String()})
	}

	pipeline := bson.A{
		bson.D{{Key: "$match", Value: match}},
	}

	if f.Language != nil {
		// Join with projects to filter by language.
		pipeline = append(pipeline,
			bson.D{{Key: "$lookup", Value: bson.D{
				{Key: "from", Value: "projects"},
				{Key: "localField", Value: "project_id"},
				{Key: "foreignField", Value: "_id"},
				{Key: "as", Value: "_project"},
			}}},
			bson.D{{Key: "$match", Value: bson.D{
				{Key: "_project.languages", Value: *f.Language},
			}}},
			bson.D{{Key: "$project", Value: bson.D{{Key: "_project", Value: 0}}}},
		)
	}

	pipeline = append(pipeline, addPriField, sortByPriority,
		bson.D{{Key: "$limit", Value: 1}},
		bson.D{{Key: "$project", Value: bson.D{{Key: "_pri", Value: 0}}}},
	)

	cursor, err := m.col("tasks").Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("store.NextClaimableTask: %w", err)
	}
	defer cursor.Close(ctx)
	var docs []taskDoc
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("store.NextClaimableTask decode: %w", err)
	}
	if len(docs) == 0 {
		return nil, nil
	}
	return docs[0].toModel(), nil
}

func (m *Mongo) ClaimTask(ctx context.Context, id uuid.UUID, agentID string) (*model.Task, error) {
	now := time.Now()
	var doc taskDoc
	err := m.col("tasks").FindOneAndUpdate(
		ctx,
		bson.D{
			{Key: "_id", Value: id.String()},
			{Key: "status", Value: "todo"},
		},
		bson.D{{Key: "$set", Value: bson.D{
			{Key: "status", Value: "claimed"},
			{Key: "claimed_by", Value: agentID},
			{Key: "claimed_at", Value: now},
			{Key: "updated_at", Value: now},
		}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil // already claimed or not found
	}
	if err != nil {
		return nil, fmt.Errorf("store.ClaimTask: %w", err)
	}

	// Rollup: work has started, so a not-yet-started story moves to in_progress.
	// Best effort — mongo standalone has no transactions; UpdateStory is the
	// manual override if this second write is ever lost.
	_, err = m.col("stories").UpdateOne(ctx,
		bson.D{
			{Key: "_id", Value: doc.StoryID},
			{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{"todo", "claimed"}}}},
		},
		bson.D{{Key: "$set", Value: bson.D{
			{Key: "status", Value: "in_progress"},
			{Key: "updated_at", Value: now},
		}}},
	)
	if err != nil {
		return nil, fmt.Errorf("store.ClaimTask story rollup: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) ProgressTask(ctx context.Context, id uuid.UUID, note string) (*model.Task, error) {
	now := time.Now()
	// Pipeline update: atomically concat the note onto result (handles null result).
	pipeline := bson.A{bson.D{{Key: "$set", Value: bson.D{
		{Key: "result", Value: bson.D{{Key: "$concat", Value: bson.A{
			bson.D{{Key: "$ifNull", Value: bson.A{"$result", ""}}},
			note, "\n",
		}}}},
		{Key: "updated_at", Value: now},
	}}}}
	var doc taskDoc
	err := m.col("tasks").FindOneAndUpdate(
		ctx,
		bson.D{{Key: "_id", Value: id.String()}},
		pipeline,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.ProgressTask: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) CompleteTask(ctx context.Context, id uuid.UUID, result string) (*model.Task, error) {
	var doc taskDoc
	err := m.col("tasks").FindOneAndUpdate(
		ctx,
		bson.D{{Key: "_id", Value: id.String()}},
		bson.D{{Key: "$set", Value: bson.D{
			{Key: "status", Value: "done"},
			{Key: "result", Value: result},
			{Key: "updated_at", Value: time.Now()},
		}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.CompleteTask: %w", err)
	}

	// Rollup: the story is done once no sibling task remains open. Failed
	// tasks intentionally block this — a planner resolves them via UpdateStory
	// or by re-opening/deleting the task.
	open, err := m.col("tasks").CountDocuments(ctx, bson.D{
		{Key: "story_id", Value: doc.StoryID},
		{Key: "status", Value: bson.D{{Key: "$ne", Value: "done"}}},
	})
	if err != nil {
		return nil, fmt.Errorf("store.CompleteTask story rollup count: %w", err)
	}
	if open == 0 {
		_, err = m.col("stories").UpdateOne(ctx,
			bson.D{{Key: "_id", Value: doc.StoryID}},
			bson.D{{Key: "$set", Value: bson.D{
				{Key: "status", Value: "done"},
				{Key: "updated_at", Value: time.Now()},
			}}},
		)
		if err != nil {
			return nil, fmt.Errorf("store.CompleteTask story rollup: %w", err)
		}
	}
	return doc.toModel(), nil
}

func (m *Mongo) FailTask(ctx context.Context, id uuid.UUID, errMsg string) (*model.Task, error) {
	var doc taskDoc
	err := m.col("tasks").FindOneAndUpdate(
		ctx,
		bson.D{{Key: "_id", Value: id.String()}},
		bson.D{{Key: "$set", Value: bson.D{
			{Key: "status", Value: "failed"},
			{Key: "result", Value: errMsg},
			{Key: "updated_at", Value: time.Now()},
		}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.FailTask: %w", err)
	}
	// The story is deliberately not auto-failed; failed task counts surface on
	// the dashboard and a planner decides via UpdateStory.
	return doc.toModel(), nil
}

// --- Context files -------------------------------------------------------------

func (m *Mongo) ListContextFiles(ctx context.Context, projectID *uuid.UUID) ([]model.ContextFile, error) {
	var filter bson.D
	if projectID == nil {
		filter = bson.D{{Key: "project_id", Value: bson.D{{Key: "$exists", Value: false}}}}
	} else {
		filter = bson.D{{Key: "project_id", Value: projectID.String()}}
	}
	cursor, err := m.col("context_files").Find(ctx, filter,
		options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("store.ListContextFiles: %w", err)
	}
	defer cursor.Close(ctx)
	var docs []contextFileDoc
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("store.ListContextFiles decode: %w", err)
	}
	result := make([]model.ContextFile, len(docs))
	for i, d := range docs {
		result[i] = *d.toModel()
	}
	return result, nil
}

func (m *Mongo) GetContextFile(ctx context.Context, id uuid.UUID) (*model.ContextFile, error) {
	var doc contextFileDoc
	err := m.col("context_files").FindOne(ctx, bson.D{{Key: "_id", Value: id.String()}}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetContextFile: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) CreateContextFile(ctx context.Context, p CreateContextFileParams) (*model.ContextFile, error) {
	doc := &contextFileDoc{
		ID:        uuid.New().String(),
		Name:      p.Name,
		Body:      p.Body,
		CreatedAt: time.Now(),
	}
	if p.ProjectID != nil {
		s := p.ProjectID.String()
		doc.ProjectID = &s
	}
	if _, err := m.col("context_files").InsertOne(ctx, doc); err != nil {
		return nil, fmt.Errorf("store.CreateContextFile: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) UpdateContextFile(ctx context.Context, p UpdateContextFileParams) (*model.ContextFile, error) {
	var doc contextFileDoc
	err := m.col("context_files").FindOneAndUpdate(
		ctx,
		bson.D{{Key: "_id", Value: p.ID.String()}},
		bson.D{{Key: "$set", Value: bson.D{
			{Key: "name", Value: p.Name},
			{Key: "body", Value: p.Body},
		}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.UpdateContextFile: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) DeleteContextFile(ctx context.Context, id uuid.UUID) error {
	if _, err := m.col("context_files").DeleteOne(ctx, bson.D{{Key: "_id", Value: id.String()}}); err != nil {
		return fmt.Errorf("store.DeleteContextFile: %w", err)
	}
	return nil
}

// --- Skills -------------------------------------------------------------------

func (m *Mongo) ListSkills(ctx context.Context, projectID *uuid.UUID) ([]model.Skill, error) {
	var filter bson.D
	if projectID == nil {
		filter = bson.D{{Key: "project_id", Value: bson.D{{Key: "$exists", Value: false}}}}
	} else {
		filter = bson.D{{Key: "project_id", Value: projectID.String()}}
	}
	cursor, err := m.col("skills").Find(ctx, filter,
		options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("store.ListSkills: %w", err)
	}
	defer cursor.Close(ctx)
	var docs []skillDoc
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("store.ListSkills decode: %w", err)
	}
	result := make([]model.Skill, len(docs))
	for i, d := range docs {
		result[i] = *d.toModel()
	}
	return result, nil
}

func (m *Mongo) GetSkill(ctx context.Context, id uuid.UUID) (*model.Skill, error) {
	var doc skillDoc
	err := m.col("skills").FindOne(ctx, bson.D{{Key: "_id", Value: id.String()}}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetSkill: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) CreateSkill(ctx context.Context, p CreateSkillParams) (*model.Skill, error) {
	doc := &skillDoc{
		ID:        uuid.New().String(),
		Name:      p.Name,
		Body:      p.Body,
		CreatedAt: time.Now(),
	}
	if p.ProjectID != nil {
		s := p.ProjectID.String()
		doc.ProjectID = &s
	}
	if _, err := m.col("skills").InsertOne(ctx, doc); err != nil {
		return nil, fmt.Errorf("store.CreateSkill: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) UpdateSkill(ctx context.Context, p UpdateSkillParams) (*model.Skill, error) {
	var doc skillDoc
	err := m.col("skills").FindOneAndUpdate(
		ctx,
		bson.D{{Key: "_id", Value: p.ID.String()}},
		bson.D{{Key: "$set", Value: bson.D{
			{Key: "name", Value: p.Name},
			{Key: "body", Value: p.Body},
		}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.UpdateSkill: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) DeleteSkill(ctx context.Context, id uuid.UUID) error {
	if _, err := m.col("skills").DeleteOne(ctx, bson.D{{Key: "_id", Value: id.String()}}); err != nil {
		return fmt.Errorf("store.DeleteSkill: %w", err)
	}
	return nil
}
