package models

import (
	"github.com/visakm/minio"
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
	PrimaryMode      *ModeBS            `bson:"-"`
	SupportingModeID primitive.ObjectID `bson:"supporting_mode_id"`
	SupportingMode   *ModeBS            `bson:"-"`
	ShadowModeID     primitive.ObjectID `bson:"shadow_mode_id"`
	ShadowMode       *ModeBS            `bson:"-"`
	PDF              *minio.FileBS      `bson:"pdf"`
}
