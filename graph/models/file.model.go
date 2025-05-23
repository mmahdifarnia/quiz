package models

import (
	"time"
)

// File represents a file document that can be embedded in other models
type File struct {
	Filepath  string                 `bson:"filepath" json:"filepath"`
	Metadata  map[string]interface{} `bson:"metadata,omitempty" json:"metadata,omitempty"`
	CreatedAt time.Time              `bson:"created_at" json:"createdAt"`
}
