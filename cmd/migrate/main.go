package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system env")
	}

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		log.Fatal("MONGO_URI not set in .env")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := client.Disconnect(ctx); err != nil {
			log.Printf("Failed to disconnect mongodb client: %v", err)
		}
	}()

	db := client.Database("razorblog")

	migrateRoles(ctx, db)
	migrateBlogTypes(ctx, db)
	migrateAuthorBios(ctx, db)

	fmt.Println("All migrations completed successfully")
}

func migrateRoles(ctx context.Context, db *mongo.Database) {
	authors := db.Collection("authors")

	filter := bson.M{"role": bson.M{"$exists": false}}
	update := bson.M{"$set": bson.M{"role": "guest"}}
	result, err := authors.UpdateMany(ctx, filter, update)
	if err != nil {
		log.Fatalf("author role migration failed: %v", err)
	}
	fmt.Printf("Authors: Matched %d, Modified %d (role backfilled to 'guest')\n", result.MatchedCount, result.ModifiedCount)

	founderEmail := os.Getenv("FOUNDER_EMAIL")
	if founderEmail == "" {
		log.Println("SKIP: FOUNDER_EMAIL not set; no founder role assigned")
		return
	}
	fResult, err := authors.UpdateOne(ctx, bson.M{"email": founderEmail}, bson.M{"$set": bson.M{"role": "founder"}})
	if err != nil {
		log.Printf("Founder update failed: %v", err)
		return
	}
	if fResult.MatchedCount > 0 {
		fmt.Println("Successfully assigned 'founder' role to:", founderEmail)
	} else {
		log.Printf("WARNING: no author found with email %s; founder role not assigned", founderEmail)
	}
}

func migrateBlogTypes(ctx context.Context, db *mongo.Database) {
	blogs := db.Collection("blogs")

	filter := bson.M{"type": bson.M{"$exists": false}}
	update := bson.M{"$set": bson.M{"type": "blog"}}
	result, err := blogs.UpdateMany(ctx, filter, update)
	if err != nil {
		log.Fatalf("blog type migration failed: %v", err)
	}
	fmt.Printf("Blogs: Matched %d, Modified %d (type backfilled to 'blog')\n", result.MatchedCount, result.ModifiedCount)
}

func migrateAuthorBios(ctx context.Context, db *mongo.Database) {
	authors := db.Collection("authors")

	filter := bson.M{"bio": bson.M{"$exists": false}}
	update := bson.M{"$set": bson.M{"bio": ""}}
	result, err := authors.UpdateMany(ctx, filter, update)
	if err != nil {
		log.Fatalf("author bio migration failed: %v", err)
	}
	fmt.Printf("Authors: Matched %d, Modified %d (bio backfilled)\n", result.MatchedCount, result.ModifiedCount)
}
