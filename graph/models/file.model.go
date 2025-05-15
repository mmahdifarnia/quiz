package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// File represents a file document that can be embedded in other models
type File struct {
	ID        primitive.ObjectID     `bson:"_id,omitempty" json:"id"`
	Filename  string                 `bson:"filename" json:"filename"`
	Bucket    string                 `bson:"bucket" json:"bucket"`
	Metadata  map[string]interface{} `bson:"metadata" json:"metadata"`
	MimeType  string                 `bson:"mime_type" json:"mimeType"`
	CreatedAt time.Time              `bson:"created_at" json:"createdAt"`
	UpdatedAt time.Time              `bson:"updated_at" json:"updatedAt"`
}
