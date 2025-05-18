package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ModeType string

const (
	ModeTypePrimary    ModeType = "PRIMARY"
	ModeTypeSupporting ModeType = "SUPPORTING"
	ModeTypeShadow     ModeType = "SHADOW"
)

var AllModeType = []ModeType{
	ModeTypePrimary,
	ModeTypeSupporting,
	ModeTypeShadow,
}

// Mode represents a psychological and astrological mode of being
type Mode struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Archetype_ID primitive.ObjectID `bson:"archetype_id" json:"archetype_id"`
	Type         ModeType           `bson:"type" json:"type"`
	SymbolicTask string             `bson:"symbolic_task" json:"symbolic_task"`
	Astrology    string             `bson:"astrology,omitempty" json:"astrology,omitempty"`
	Description  string             `bson:"description" json:"description"`
	Archetype    *ShortArchetype    `bson:"archetype" json:"archetype"`
	CreatedAt    time.Time          `bson:"created_at" json:"createdAt"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updatedAt"`
}
