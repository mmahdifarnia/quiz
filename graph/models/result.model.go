package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Score struct {
	ArchetypeName ArchetypeName `bson:"archetype_name" json:"archetypeName"`
	Score         float64       `bson:"score" json:"score"`
}

type Result struct {
	Scores         [7]Score              `bson:"scores,omitempty" json:"scores"`
	ModeIDs        [3]primitive.ObjectID `bson:"mode_ids"`
	PrimaryMode    Mode                  `json:"primaryMode"`
	SupportingMode Mode                  `json:"supportingMode"`
	ShadowMode     Mode                  `json:"shadowMode"`
	PDF            File                  `json:"pdf" bson:"pdf"`
}
