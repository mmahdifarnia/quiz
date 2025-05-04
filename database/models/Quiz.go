package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Answer represents a single answer option in a quiz question
type Answer struct {
	Text      string `bson:"text" json:"text"`
	Archetype string `bson:"archetype" json:"archetype"`
}

// Question represents a single quiz question with multiple answers
type Question struct {
	Question string   `bson:"question" json:"question"`
	Answers  []Answer `bson:"answers" json:"answers"`
}

// ArchetypeResult stores information about an archetype and its score
type ArchetypeResult struct {
	Name        string `bson:"name" json:"name"`
	Score       int    `bson:"score" json:"score"`
	Description string `bson:"description" json:"description"`
}

// Quiz represents the full Mirror Map quiz structure
type Quiz struct {
	ID         primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	UserID     string              `bson:"user_id,omitempty" json:"userId,omitempty"`
	Questions  []Question          `bson:"questions" json:"questions"`
	Archetypes []ArchetypeResult   `bson:"archetypes" json:"archetypes"`
	Results    map[string]string   `bson:"results,omitempty" json:"results,omitempty"` // Stores primary, supporting, shadow
	CreatedAt  time.Time           `bson:"created_at" json:"createdAt"`
	UpdatedAt  time.Time           `bson:"updated_at" json:"updatedAt"`
}