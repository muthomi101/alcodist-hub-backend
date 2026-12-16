package repository

import (
	"testing"

	"go.mongodb.org/mongo-driver/bson"
)

func TestSanitize_Valid(t *testing.T) {
	input := bson.M{
		"name":  "John Doe",
		"email": "john@example.com",
		"nested": bson.M{
			"bio": "Developer",
		},
	}

	sanitized, err := Sanitize(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if sanitized["name"] != "John Doe" {
		t.Errorf("expected 'John Doe', got %v", sanitized["name"])
	}
}

func TestSanitize_MaliciousKeyDollar(t *testing.T) {
	input := bson.M{
		"$where": "this.password == 'secret'",
	}

	_, err := Sanitize(input)
	if err == nil {
		t.Fatal("expected error for key starting with '$', got nil")
	}
}

func TestSanitize_MaliciousKeyDot(t *testing.T) {
	input := bson.M{
		"field.name": "value",
	}

	_, err := Sanitize(input)
	if err == nil {
		t.Fatal("expected error for key starting with '.', got nil")
	}
}
