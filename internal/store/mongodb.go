package store

import (
	"context"
	"errors"
	"fmt"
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
			col: "tasks",
			model: mongo.IndexModel{
				Keys: bson.D{{Key: "status", Value: 1}, {Key: "project_id", Value: 1}},
			},
		},
		{
			col: "breakdowns",
			model: mongo.IndexModel{
				Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "position", Value: 1}},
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

type breakdownDoc struct {
	ID          string    `bson:"_id"`
	ProjectID   string    `bson:"project_id"`
	Title       string    `bson:"title"`
	Description string    `bson:"description"`
	Position    int       `bson:"position"`
	Status      string    `bson:"status"`
	CreatedAt   time.Time `bson:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at"`
}

func (d *breakdownDoc) toModel() *model.Breakdown {
	id, _ := uuid.Parse(d.ID)
	pid, _ := uuid.Parse(d.ProjectID)
	return &model.Breakdown{
		ID:          id,
		ProjectID:   pid,
		Title:       d.Title,
		Description: d.Description,
		Position:    d.Position,
		Status:      model.BreakdownStatus(d.Status),
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

type taskDoc struct {
	ID          string     `bson:"_id"`
	ProjectID   string     `bson:"project_id"`
	BreakdownID *string    `bson:"breakdown_id,omitempty"`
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

func (d *taskDoc) toModel() *model.Task {
	id, _ := uuid.Parse(d.ID)
	pid, _ := uuid.Parse(d.ProjectID)
	t := &model.Task{
		ID:          id,
		ProjectID:   pid,
		Title:       d.Title,
		Description: d.Description,
		Verify:      d.Verify,
		Acceptance:  d.Acceptance,
		Status:      model.TaskStatus(d.Status),
		Priority:    model.Priority(d.Priority),
		ClaimedBy:   d.ClaimedBy,
		ClaimedAt:   d.ClaimedAt,
		Result:      d.Result,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
	if d.BreakdownID != nil {
		bid, _ := uuid.Parse(*d.BreakdownID)
		t.BreakdownID = &bid
	}
	return t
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
			{Key: "from", Value: "tasks"},
			{Key: "localField", Value: "_id"},
			{Key: "foreignField", Value: "project_id"},
			{Key: "as", Value: "_tasks"},
		}}},
		bson.D{{Key: "$addFields", Value: bson.D{
			{Key: "total_tasks", Value: bson.D{{Key: "$size", Value: "$_tasks"}}},
			{Key: "done_tasks", Value: bson.D{{Key: "$size", Value: bson.D{{Key: "$filter", Value: bson.D{
				{Key: "input", Value: "$_tasks"}, {Key: "as", Value: "t"},
				{Key: "cond", Value: bson.D{{Key: "$eq", Value: bson.A{"$$t.status", "done"}}}},
			}}}}}},
			{Key: "failed_tasks", Value: bson.D{{Key: "$size", Value: bson.D{{Key: "$filter", Value: bson.D{
				{Key: "input", Value: "$_tasks"}, {Key: "as", Value: "t"},
				{Key: "cond", Value: bson.D{{Key: "$eq", Value: bson.A{"$$t.status", "failed"}}}},
			}}}}}},
			{Key: "pending_tasks", Value: bson.D{{Key: "$size", Value: bson.D{{Key: "$filter", Value: bson.D{
				{Key: "input", Value: "$_tasks"}, {Key: "as", Value: "t"},
				{Key: "cond", Value: bson.D{{Key: "$in", Value: bson.A{"$$t.status", bson.A{"todo", "claimed", "in_progress"}}}}},
			}}}}}},
		}}},
		bson.D{{Key: "$project", Value: bson.D{{Key: "_tasks", Value: 0}}}},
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
		TotalTasks   int        `bson:"total_tasks"`
		DoneTasks    int        `bson:"done_tasks"`
		FailedTasks  int        `bson:"failed_tasks"`
		PendingTasks int        `bson:"pending_tasks"`
	}
	var docs []withCountsDoc
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("store.ListProjects decode: %w", err)
	}
	result := make([]model.ProjectWithCounts, len(docs))
	for i, d := range docs {
		result[i] = model.ProjectWithCounts{
			Project:      *d.Project.toModel(),
			TotalTasks:   d.TotalTasks,
			DoneTasks:    d.DoneTasks,
			FailedTasks:  d.FailedTasks,
			PendingTasks: d.PendingTasks,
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

// --- Breakdowns ----------------------------------------------------------------

func (m *Mongo) ListBreakdowns(ctx context.Context, projectID uuid.UUID) ([]model.Breakdown, error) {
	cursor, err := m.col("breakdowns").Find(ctx,
		bson.D{{Key: "project_id", Value: projectID.String()}},
		options.Find().SetSort(bson.D{{Key: "position", Value: 1}}),
	)
	if err != nil {
		return nil, fmt.Errorf("store.ListBreakdowns: %w", err)
	}
	defer cursor.Close(ctx)
	var docs []breakdownDoc
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("store.ListBreakdowns decode: %w", err)
	}
	result := make([]model.Breakdown, len(docs))
	for i, d := range docs {
		result[i] = *d.toModel()
	}
	return result, nil
}

func (m *Mongo) GetBreakdown(ctx context.Context, id uuid.UUID) (*model.Breakdown, error) {
	var doc breakdownDoc
	err := m.col("breakdowns").FindOne(ctx, bson.D{{Key: "_id", Value: id.String()}}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetBreakdown: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) CreateBreakdown(ctx context.Context, p CreateBreakdownParams) (*model.Breakdown, error) {
	n, err := m.col("breakdowns").CountDocuments(ctx,
		bson.D{{Key: "project_id", Value: p.ProjectID.String()}})
	if err != nil {
		return nil, fmt.Errorf("store.CreateBreakdown count: %w", err)
	}
	now := time.Now()
	doc := &breakdownDoc{
		ID:          uuid.New().String(),
		ProjectID:   p.ProjectID.String(),
		Title:       p.Title,
		Description: p.Description,
		Position:    int(n),
		Status:      string(model.BreakdownPending),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if _, err := m.col("breakdowns").InsertOne(ctx, doc); err != nil {
		return nil, fmt.Errorf("store.CreateBreakdown: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) UpdateBreakdown(ctx context.Context, p UpdateBreakdownParams) (*model.Breakdown, error) {
	var doc breakdownDoc
	err := m.col("breakdowns").FindOneAndUpdate(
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
		return nil, fmt.Errorf("store.UpdateBreakdown: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) DeleteBreakdown(ctx context.Context, id uuid.UUID) error {
	if _, err := m.col("breakdowns").DeleteOne(ctx, bson.D{{Key: "_id", Value: id.String()}}); err != nil {
		return fmt.Errorf("store.DeleteBreakdown: %w", err)
	}
	return nil
}

// --- Tasks ---------------------------------------------------------------------

func (m *Mongo) ListTasks(ctx context.Context, f TaskFilter) ([]model.Task, error) {
	filter := bson.D{}
	if f.ProjectID != nil {
		filter = append(filter, bson.E{Key: "project_id", Value: f.ProjectID.String()})
	}
	if f.BreakdownID != nil {
		filter = append(filter, bson.E{Key: "breakdown_id", Value: f.BreakdownID.String()})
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
	now := time.Now()
	doc := &taskDoc{
		ID:          uuid.New().String(),
		ProjectID:   p.ProjectID.String(),
		Title:       p.Title,
		Description: p.Description,
		Verify:      p.Verify,
		Acceptance:  p.Acceptance,
		Status:      string(model.TaskTodo),
		Priority:    string(p.Priority),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if p.BreakdownID != nil {
		s := p.BreakdownID.String()
		doc.BreakdownID = &s
	}
	if _, err := m.col("tasks").InsertOne(ctx, doc); err != nil {
		return nil, fmt.Errorf("store.CreateTask: %w", err)
	}
	return doc.toModel(), nil
}

func (m *Mongo) UpdateTask(ctx context.Context, p UpdateTaskParams) (*model.Task, error) {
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
	if p.BreakdownID != nil {
		setFields = append(setFields, bson.E{Key: "breakdown_id", Value: p.BreakdownID.String()})
		update = bson.D{{Key: "$set", Value: setFields}}
	} else {
		update = bson.D{
			{Key: "$set", Value: setFields},
			{Key: "$unset", Value: bson.D{{Key: "breakdown_id", Value: ""}}},
		}
	}

	var doc taskDoc
	err := m.col("tasks").FindOneAndUpdate(
		ctx,
		bson.D{{Key: "_id", Value: p.ID.String()}},
		update,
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
