package models

import (
	"time"

	"github.com/visakm/archetype/types"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Answer represents a single answer option in a quiz question
type Answer struct {
	Number        uint8         `bson:"number" json:"number"`
	Text          string        `bson:"text" json:"text"`
	ArchetypeName ArchetypeName `bson:"archetype_name" json:"archetypeName"`
}

// Question represents a single quiz question with multiple answers
type Question struct {
	Number  uint8     `bson:"number" json:"number"`
	Title   string    `bson:"title" json:"title"`
	Text    string    `bson:"text" json:"text"`
	Answers []*Answer `bson:"answers" json:"answers"`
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
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	IntensityMax    uint8              `bson:"intensity_max" json:"intensityMax"`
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
	UserID      primitive.ObjectID `bson:"user_id" json:"userId"`
	Options     types.Uint8Hash    `bson:"options" json:"options"`
	StartedAt   time.Time          `bson:"started_at" json:"startedAt"`
	CompletedAt time.Time          `bson:"completed_at,omitempty" json:"completedAt"`
	Result      Result             `bson:"result,omitempty,omitzero" json:"result"`
}

type CheckQuestionInput struct {
	QuestionNo uint8              `json:"questionNo"`
	Answers    []AnswerInput      `json:"answers"`
	TakeQuizID primitive.ObjectID `json:"takeQuizId"`
}

type AnswerInput struct {
	AnswerNo  uint8 `json:"answerNo"`
	Intensity uint8 `json:"intensity"`
}

type StartQuizInput struct {
	QuizID primitive.ObjectID `json:"quizId"`
	UserID primitive.ObjectID `json:"userId"`
}

type FinishQuizInput struct {
	TakeQuizID primitive.ObjectID `json:"takeQuizId"`
}
