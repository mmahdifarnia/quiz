package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ModeTypeBS string

const (
	ModeTypePrimary    ModeTypeBS = "PRIMARY"
	ModeTypeSupporting ModeTypeBS = "SUPPORTING"
	ModeTypeShadow     ModeTypeBS = "SHADOW"
)

var AllModeType = []ModeTypeBS{
	ModeTypePrimary,
	ModeTypeSupporting,
	ModeTypeShadow,
}

// Mode represents a psychological and astrological mode of being
type ModeBS struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	ArchetypeID  primitive.ObjectID `bson:"archetype_id"`
	Type         ModeTypeBS         `bson:"type"`
	SymbolicTask string             `bson:"symbolic_task"`
	Astrology    string             `bson:"astrology,omitempty"`
	Description  string             `bson:"description"`
	Archetype    *ShortArchetypeBS  `bson:"archetype,omitempty"`
	CreatedAt    time.Time          `bson:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at"`
}
