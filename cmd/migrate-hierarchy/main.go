// Command migrate-hierarchy applies the one-shot collection migrations for the
// Project → Feature → Story → Task hierarchy redesign (see tasks/plan.md).
// Each step is guarded by a marker in the schema_migrations collection and is
// safe to re-run; document copies upsert by _id so a crashed run can resume.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	step := flag.Int("step", 0, "migration step to apply: 1 (breakdowns→features), 2 (tasks→stories), 4 (mirror-task backfill)")
	flag.Parse()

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

	db := client.Database(mongoDB)

	var run func(context.Context, *mongo.Database) error
	switch *step {
	case 1:
		run = step1
	case 2:
		run = step2
	case 4:
		run = step4
	default:
		log.Fatalf("unknown or not-yet-implemented step %d", *step)
	}

	marker := fmt.Sprintf("hierarchy_step_%d", *step)
	applied, err := markerExists(ctx, db, marker)
	if err != nil {
		log.Fatalf("check marker %s: %v", marker, err)
	}
	if applied {
		log.Printf("step %d already applied (marker %s present), nothing to do", *step, marker)
		return
	}

	if err := run(ctx, db); err != nil {
		log.Fatalf("step %d failed (safe to re-run after fixing the cause): %v", *step, err)
	}
	if err := writeMarker(ctx, db, marker); err != nil {
		log.Fatalf("step %d succeeded but writing marker %s failed: %v", *step, marker, err)
	}
	log.Printf("step %d applied", *step)
}

func markerExists(ctx context.Context, db *mongo.Database, marker string) (bool, error) {
	err := db.Collection("schema_migrations").FindOne(ctx, bson.M{"_id": marker}).Err()
	if err == mongo.ErrNoDocuments {
		return false, nil
	}
	return err == nil, err
}

func writeMarker(ctx context.Context, db *mongo.Database, marker string) error {
	_, err := db.Collection("schema_migrations").InsertOne(ctx, bson.M{"_id": marker, "applied_at": time.Now().UTC()})
	return err
}

// copyCollection upserts every document of src into dst by _id and returns the
// number of documents copied. src is left untouched.
func copyCollection(ctx context.Context, db *mongo.Database, src, dst string) (int64, error) {
	cur, err := db.Collection(src).Find(ctx, bson.M{})
	if err != nil {
		return 0, fmt.Errorf("find %s: %w", src, err)
	}
	defer cur.Close(ctx)

	var copied int64
	for cur.Next(ctx) {
		var doc bson.M
		if err := cur.Decode(&doc); err != nil {
			return copied, fmt.Errorf("decode %s doc: %w", src, err)
		}
		_, err := db.Collection(dst).ReplaceOne(ctx, bson.M{"_id": doc["_id"]}, doc, options.Replace().SetUpsert(true))
		if err != nil {
			return copied, fmt.Errorf("upsert into %s: %w", dst, err)
		}
		copied++
	}
	if err := cur.Err(); err != nil {
		return copied, fmt.Errorf("cursor %s: %w", src, err)
	}
	return copied, nil
}

func mustMatchCounts(ctx context.Context, db *mongo.Database, src, dst string) error {
	srcN, err := db.Collection(src).CountDocuments(ctx, bson.M{})
	if err != nil {
		return err
	}
	dstN, err := db.Collection(dst).CountDocuments(ctx, bson.M{})
	if err != nil {
		return err
	}
	if srcN != dstN {
		return fmt.Errorf("count mismatch: %s has %d docs, %s has %d", src, srcN, dst, dstN)
	}
	return nil
}

// step2 copies tasks → stories (the doc shape is already final after step 1's
// feature_id rename), snapshots tasks → tasks_legacy as the recoverable
// archive, then drops tasks so the name is free for the new granular Task
// collection introduced in phase 3.
func step2(ctx context.Context, db *mongo.Database) error {
	copied, err := copyCollection(ctx, db, "tasks", "stories")
	if err != nil {
		return err
	}
	log.Printf("copied %d tasks into stories", copied)
	if err := mustMatchCounts(ctx, db, "tasks", "stories"); err != nil {
		return err
	}

	archived, err := copyCollection(ctx, db, "tasks", "tasks_legacy")
	if err != nil {
		return err
	}
	log.Printf("archived %d tasks into tasks_legacy", archived)
	if err := mustMatchCounts(ctx, db, "tasks", "tasks_legacy"); err != nil {
		return err
	}

	if err := db.Collection("tasks").Drop(ctx); err != nil {
		return fmt.Errorf("drop tasks: %w", err)
	}
	log.Print("dropped tasks collection (archive: tasks_legacy)")
	return nil
}

// step4 backfills one mirror task per non-terminal story that has no tasks,
// copying the story's fields and claim state verbatim, so every claimable
// unit is uniformly a task after the agent cutover. Terminal (done/failed)
// stories get nothing; their stored status stands. Task ids are derived
// deterministically from the story id, so a re-run upserts instead of
// duplicating.
func step4(ctx context.Context, db *mongo.Database) error {
	cur, err := db.Collection("stories").Find(ctx, bson.M{
		"status": bson.M{"$in": bson.A{"todo", "claimed", "in_progress"}},
	})
	if err != nil {
		return fmt.Errorf("find non-terminal stories: %w", err)
	}
	defer cur.Close(ctx)

	var backfilled int64
	for cur.Next(ctx) {
		var story bson.M
		if err := cur.Decode(&story); err != nil {
			return fmt.Errorf("decode story: %w", err)
		}
		storyID, _ := story["_id"].(string)

		n, err := db.Collection("tasks").CountDocuments(ctx, bson.M{"story_id": storyID})
		if err != nil {
			return fmt.Errorf("count tasks for story %s: %w", storyID, err)
		}
		if n > 0 {
			continue
		}

		taskID := uuid.NewSHA1(uuid.NameSpaceOID, []byte("starsbeyond/mirror-task/"+storyID)).String()
		now := time.Now().UTC()
		task := bson.M{
			"_id":         taskID,
			"project_id":  story["project_id"],
			"story_id":    storyID,
			"title":       story["title"],
			"description": story["description"],
			"verify":      story["verify"],
			"acceptance":  story["acceptance"],
			"status":      story["status"],
			"priority":    story["priority"],
			"position":    0,
			"created_at":  now,
			"updated_at":  now,
		}
		for _, k := range []string{"claimed_by", "claimed_at", "result"} {
			if v, ok := story[k]; ok {
				task[k] = v
			}
		}
		_, err = db.Collection("tasks").ReplaceOne(ctx, bson.M{"_id": taskID}, task, options.Replace().SetUpsert(true))
		if err != nil {
			return fmt.Errorf("upsert mirror task for story %s: %w", storyID, err)
		}
		backfilled++
	}
	if err := cur.Err(); err != nil {
		return fmt.Errorf("stories cursor: %w", err)
	}
	log.Printf("backfilled %d mirror tasks for zero-task stories", backfilled)
	return nil
}

// step1 copies breakdowns → features (breakdowns stays in place as its own
// archive) and renames breakdown_id → feature_id on the existing tasks docs so
// the task/story document shape is final before step 2 copies it.
func step1(ctx context.Context, db *mongo.Database) error {
	copied, err := copyCollection(ctx, db, "breakdowns", "features")
	if err != nil {
		return err
	}
	log.Printf("copied %d breakdowns into features", copied)

	if err := mustMatchCounts(ctx, db, "breakdowns", "features"); err != nil {
		return err
	}

	res, err := db.Collection("tasks").UpdateMany(ctx,
		bson.M{"breakdown_id": bson.M{"$exists": true}},
		bson.M{"$rename": bson.M{"breakdown_id": "feature_id"}},
	)
	if err != nil {
		return fmt.Errorf("rename breakdown_id on tasks: %w", err)
	}
	log.Printf("renamed breakdown_id → feature_id on %d tasks", res.ModifiedCount)
	return nil
}
