package models

import (
	"gitlab.testiny.ir/mirror-map/backend/minio"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ScoreBS struct {
	ArchetypeName ArchetypeNameBS `bson:"archetype_name"`
	Score         float64         `bson:"score"`
}

type ResultBS struct {
	Scores           []*ScoreBS         `bson:"scores,omitempty"`
	ParamsID         primitive.ObjectID `bson:"params_id"`
	PrimaryModeID    primitive.ObjectID `bson:"primary_mode_id"`
	PrimaryMode      *ModeBS            `bson:"primary_mode,omitempty"`
	SupportingModeID primitive.ObjectID `bson:"supporting_mode_id"`
	SupportingMode   *ModeBS            `bson:"supporting_mode,omitempty"`
	ShadowModeID     primitive.ObjectID `bson:"shadow_mode_id"`
	ShadowMode       *ModeBS            `bson:"shadow_mode,omitempty"`
	PDF              *minio.FileBS      `bson:"pdf"`
}
