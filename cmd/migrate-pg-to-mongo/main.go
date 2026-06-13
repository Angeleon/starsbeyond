// migrate-pg-to-mongo copies all data from a PostgreSQL starsbeyond database
// into a MongoDB database. Run it once during the cutover; it is idempotent
// (upserts by _id so running it twice is safe).
//
// Required env vars:
//
//	DATABASE_URL    source Postgres connection string
//	MONGODB_URI     target MongoDB connection string
//	MONGODB_DATABASE target database name
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	pgURL := os.Getenv("DATABASE_URL")
	if pgURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		log.Fatal("MONGODB_URI is required")
	}
	mongoDB := os.Getenv("MONGODB_DATABASE")
	if mongoDB == "" {
		log.Fatal("MONGODB_DATABASE is required")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, pgURL)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping postgres: %v", err)
	}
	fmt.Println("postgres: connected")

	client, err := mongo.Connect(options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatalf("connect mongo: %v", err)
	}
	defer client.Disconnect(ctx)
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("ping mongo: %v", err)
	}
	fmt.Println("mongodb: connected")

	db := client.Database(mongoDB)

	total := 0
	total += must(migrateProjects(ctx, pool, db))
	total += must(migrateBreakdowns(ctx, pool, db))
	total += must(migrateTasks(ctx, pool, db))
	total += must(migrateContextFiles(ctx, pool, db))
	total += must(migrateSkills(ctx, pool, db))

	fmt.Printf("\nmigration complete: %d documents upserted\n", total)
}

func must(n int, err error) int {
	if err != nil {
		log.Fatal(err)
	}
	return n
}

func upsert(ctx context.Context, col *mongo.Collection, id string, doc bson.M) error {
	_, err := col.UpdateOne(
		ctx,
		bson.D{{Key: "_id", Value: id}},
		bson.D{{Key: "$set", Value: doc}},
		options.UpdateOne().SetUpsert(true),
	)
	return err
}

func migrateProjects(ctx context.Context, pg *pgxpool.Pool, db *mongo.Database) (int, error) {
	rows, err := pg.Query(ctx,
		`SELECT id, key, name, description, repo_path, languages, status, created_at, updated_at FROM projects`)
	if err != nil {
		return 0, fmt.Errorf("projects query: %w", err)
	}
	defer rows.Close()

	col := db.Collection("projects")
	n := 0
	for rows.Next() {
		var (
			id          uuid.UUID
			key         *string
			name        string
			description string
			repoPath    string
			languages   []string
			status      string
			createdAt   time.Time
			updatedAt   time.Time
		)
		if err := rows.Scan(&id, &key, &name, &description, &repoPath, &languages, &status, &createdAt, &updatedAt); err != nil {
			return n, fmt.Errorf("projects scan: %w", err)
		}
		doc := bson.M{
			"name": name, "description": description, "repo_path": repoPath,
			"languages": languages, "status": status,
			"created_at": createdAt, "updated_at": updatedAt,
		}
		if key != nil {
			doc["key"] = *key
		}
		if err := upsert(ctx, col, id.String(), doc); err != nil {
			return n, fmt.Errorf("projects upsert %s: %w", id, err)
		}
		n++
	}
	fmt.Printf("projects:      %d\n", n)
	return n, rows.Err()
}

func migrateBreakdowns(ctx context.Context, pg *pgxpool.Pool, db *mongo.Database) (int, error) {
	rows, err := pg.Query(ctx,
		`SELECT id, project_id, title, description, position, status, created_at, updated_at FROM breakdowns`)
	if err != nil {
		return 0, fmt.Errorf("breakdowns query: %w", err)
	}
	defer rows.Close()

	col := db.Collection("breakdowns")
	n := 0
	for rows.Next() {
		var (
			id, projectID       uuid.UUID
			title, description  string
			position            int
			status              string
			createdAt, updatedAt time.Time
		)
		if err := rows.Scan(&id, &projectID, &title, &description, &position, &status, &createdAt, &updatedAt); err != nil {
			return n, fmt.Errorf("breakdowns scan: %w", err)
		}
		if err := upsert(ctx, col, id.String(), bson.M{
			"project_id": projectID.String(), "title": title, "description": description,
			"position": position, "status": status,
			"created_at": createdAt, "updated_at": updatedAt,
		}); err != nil {
			return n, fmt.Errorf("breakdowns upsert %s: %w", id, err)
		}
		n++
	}
	fmt.Printf("breakdowns:    %d\n", n)
	return n, rows.Err()
}

func migrateTasks(ctx context.Context, pg *pgxpool.Pool, db *mongo.Database) (int, error) {
	rows, err := pg.Query(ctx,
		`SELECT id, project_id, breakdown_id, title, description, verify, acceptance,
		        status, priority, claimed_by, claimed_at, result, created_at, updated_at
		 FROM tasks`)
	if err != nil {
		return 0, fmt.Errorf("tasks query: %w", err)
	}
	defer rows.Close()

	col := db.Collection("tasks")
	n := 0
	for rows.Next() {
		var (
			id, projectID                uuid.UUID
			breakdownID                  *uuid.UUID
			title, description           string
			verify, acceptance           string
			status, priority             string
			claimedBy                    *string
			claimedAt                    *time.Time
			result                       *string
			createdAt, updatedAt         time.Time
		)
		if err := rows.Scan(
			&id, &projectID, &breakdownID, &title, &description, &verify, &acceptance,
			&status, &priority, &claimedBy, &claimedAt, &result, &createdAt, &updatedAt,
		); err != nil {
			return n, fmt.Errorf("tasks scan: %w", err)
		}
		doc := bson.M{
			"project_id": projectID.String(), "title": title, "description": description,
			"verify": verify, "acceptance": acceptance, "status": status, "priority": priority,
			"created_at": createdAt, "updated_at": updatedAt,
		}
		if breakdownID != nil {
			doc["breakdown_id"] = breakdownID.String()
		}
		if claimedBy != nil {
			doc["claimed_by"] = *claimedBy
		}
		if claimedAt != nil {
			doc["claimed_at"] = *claimedAt
		}
		if result != nil {
			doc["result"] = *result
		}
		if err := upsert(ctx, col, id.String(), doc); err != nil {
			return n, fmt.Errorf("tasks upsert %s: %w", id, err)
		}
		n++
	}
	fmt.Printf("tasks:         %d\n", n)
	return n, rows.Err()
}

func migrateContextFiles(ctx context.Context, pg *pgxpool.Pool, db *mongo.Database) (int, error) {
	rows, err := pg.Query(ctx, `SELECT id, project_id, name, body, created_at FROM context_files`)
	if err != nil {
		return 0, fmt.Errorf("context_files query: %w", err)
	}
	defer rows.Close()

	col := db.Collection("context_files")
	n := 0
	for rows.Next() {
		var (
			id        uuid.UUID
			projectID *uuid.UUID
			name, body string
			createdAt time.Time
		)
		if err := rows.Scan(&id, &projectID, &name, &body, &createdAt); err != nil {
			return n, fmt.Errorf("context_files scan: %w", err)
		}
		doc := bson.M{"name": name, "body": body, "created_at": createdAt}
		if projectID != nil {
			doc["project_id"] = projectID.String()
		}
		if err := upsert(ctx, col, id.String(), doc); err != nil {
			return n, fmt.Errorf("context_files upsert %s: %w", id, err)
		}
		n++
	}
	fmt.Printf("context_files: %d\n", n)
	return n, rows.Err()
}

func migrateSkills(ctx context.Context, pg *pgxpool.Pool, db *mongo.Database) (int, error) {
	rows, err := pg.Query(ctx, `SELECT id, project_id, name, body, created_at FROM skills`)
	if err != nil {
		return 0, fmt.Errorf("skills query: %w", err)
	}
	defer rows.Close()

	col := db.Collection("skills")
	n := 0
	for rows.Next() {
		var (
			id        uuid.UUID
			projectID *uuid.UUID
			name, body string
			createdAt time.Time
		)
		if err := rows.Scan(&id, &projectID, &name, &body, &createdAt); err != nil {
			return n, fmt.Errorf("skills scan: %w", err)
		}
		doc := bson.M{"name": name, "body": body, "created_at": createdAt}
		if projectID != nil {
			doc["project_id"] = projectID.String()
		}
		if err := upsert(ctx, col, id.String(), doc); err != nil {
			return n, fmt.Errorf("skills upsert %s: %w", id, err)
		}
		n++
	}
	fmt.Printf("skills:        %d\n", n)
	return n, rows.Err()
}

