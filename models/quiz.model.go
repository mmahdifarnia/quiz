package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Answer represents a single answer option in a quiz question
type AnswerBS struct {
	Number uint8  `bson:"number"`
	Text   string `bson:"text"`
}

// Question represents a single quiz question with multiple answers
type QuestionBS struct {
	Number  uint8       `bson:"number"`
	Title   string      `bson:"title"`
	Text    string      `bson:"text"`
	Answers []*AnswerBS `bson:"answers"`
}

// Quiz represents the full Mirror Map quiz structure
type QuizBS struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"user_id,omitempty"`
	Questions []*QuestionBS      `bson:"questions"`
	Active    bool               `bson:"active"`
	Version   string             `bson:"version"`
	CreatedAt time.Time          `bson:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at"`
}

type QuizParamsBS struct {
	ID              primitive.ObjectID `bson:"_id,omitempty"`
	IntensityMax    uint8              `bson:"intensity_max"`
	CountWeight     float64            `bson:"count_weight"`
	IntensityWeight float64            `bson:"intensity_weight"`
	Exponent        float64            `bson:"exponent"`
	Jitter          float64            `bson:"jitter"`
	NoiseScale      float64            `bson:"noise_scale"`
	Active          bool               `bson:"active"`
	CreatedAt       time.Time          `bson:"created_at"`
	UpdatedAt       time.Time          `bson:"updated_at"`
}

type TakeQuizBS struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	QuizID      primitive.ObjectID `bson:"quiz_id"`
	UserID      primitive.ObjectID `bson:"user_id"`
	Options     Uint8Hash          `bson:"options"`
	StartedAt   time.Time          `bson:"started_at"`
	CompletedAt time.Time          `bson:"completed_at,omitempty"`
	Result      *ResultBS          `bson:"result,omitempty,omitzero"`
}
type AddOptionInput struct {
	QuestionNo uint8              `json:"question_no"`
	Answers    []*OptionInput     `json:"answers"`
	TakeQuizID primitive.ObjectID `json:"take_quiz_id"`
}

type OptionInput struct {
	AnswerNo  uint8 `json:"answer_no"`
	Intensity uint8 `json:"intensity"`
}

type UpdateCompletedAtInput struct {
	TakeQuizID primitive.ObjectID `json:"take_quiz_id"`
}

type CreateTakeQuizInput struct {
	QuizID primitive.ObjectID `json:"quiz_id" bson:"quiz_id"`
	UserID primitive.ObjectID `json:"user_id" bson:"user_id"`
}
