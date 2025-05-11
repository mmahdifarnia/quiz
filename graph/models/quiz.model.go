package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Answer represents a single answer option in a quiz question
type Answer struct {
	Text        string             `bson:"text" json:"text"`
	ArchetypeID primitive.ObjectID `bson:"archetype_id" json:"archetypeId"`
}

// Question represents a single quiz question with multiple answers
type Question struct {
	Question string    `bson:"question" json:"question"`
	Answers  []*Answer `bson:"answers" json:"answers"`
}

// Quiz represents the full Mirror Map quiz structure
type Quiz struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    string             `bson:"user_id,omitempty" json:"userId,omitempty"`
	Questions []Question         `bson:"questions" json:"questions"`
	Active    bool               `bson:"active" json:"active"`
	Version   string             `bson:"version" json:"version"`
	CreatedAt time.Time          `bson:"created_at" json:"createdAt"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updatedAt"`
}

type QuizParams struct {
	ID              primitive.ObjectID `bson:"_id" json:"id"`
	CountWeight     float64            `bson:"count_weight" json:"countWeight"`
	IntensityWeight float64            `bson:"intensity_weight" json:"intensityWeight"`
	Exponent        float64            `bson:"exponent" json:"exponent"`
	Jitter          float64            `bson:"jitter" json:"jitter"`
	NoiseScale      float64            `bson:"noise_scale" json:"noiseScale"`
	Active          bool               `bson:"active" json:"active"`
	CreatedAt       time.Time          `bson:"created_at" json:"createdAt"`
	UpdatedAt       time.Time          `bson:"updated_at" json:"updatedAt"`
}

type TakeQuiz struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	QuizID      primitive.ObjectID `bson:"quiz_id" json:"quizId"`
	ParamsID    primitive.ObjectID `bson:"params_id" json:"paramsId"`
	UserID      string             `bson:"user_id" json:"userId"`
	Scores      []Score            `bson:"scores,omitempty" json:"scores"`
	StartedAt   time.Time          `bson:"started_at" json:"startedAt"`
	CompletedAt time.Time          `bson:"completed_at,omitempty" json:"completedAt"`
	Result      Result             `bson:"result,omitempty" json:"result"`
}

type Score struct {
	ArchetypeID primitive.ObjectID `bson:"archetype_id" json:"archetypeId"`
	Score       float64            `bson:"score" json:"score"`
}
