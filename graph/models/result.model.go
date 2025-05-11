package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Result struct {
	ModeIDs        [3]primitive.ObjectID `bson:"mode_ids"`
	PrimaryMode    Mode                  `json:"primaryMode"`
	SupportingMode Mode                  `json:"supportingMode"`
	ShadowMode     Mode                  `json:"shadowMode"`
	PDF            File                  `json:"pdf" bson:"pdf"`
}
