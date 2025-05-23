package models

import (
	"time"
)

// File represents a file document that can be embedded in other models
type File struct {
	Filename  string                 `bson:"filename" json:"filename"`
	Bucket    string                 `bson:"bucket" json:"bucket"`
	Metadata  map[string]interface{} `bson:"metadata" json:"metadata"`
	MimeType  string                 `bson:"mime_type" json:"mimeType"`
	CreatedAt time.Time              `bson:"created_at" json:"createdAt"`
	UpdatedAt time.Time              `bson:"updated_at" json:"updatedAt"`
}
