package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Score struct {
	ArchetypeName ArchetypeName `bson:"archetype_name" json:"archetypeName"`
	Score         float64       `bson:"score" json:"score"`
}

type Result struct {
	Scores           []Score            `bson:"scores,omitempty" json:"scores"`
	ParamsID         primitive.ObjectID `bson:"params_id" json:"paramsId"`
	PrimaryModeID    primitive.ObjectID `bson:"primary_mode_id" json:"primaryModeId"`
	SupportingModeID primitive.ObjectID `bson:"supporting_mode_id" json:"supportingModeId"`
	ShadowModeID     primitive.ObjectID `bson:"shadow_mode_id" json:"shadowModeId"`
	PrimaryMode      *Mode              `bson:"-" json:"primaryMode"`
	SupportingMode   *Mode              `bson:"-" json:"supportingMode"`
	ShadowMode       *Mode              `bson:"-" json:"shadowMode"`
	PDF              *File              `bson:"pdf" json:"pdf"`
}
