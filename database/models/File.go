package models

import (
	"time"
)

// File represents a file document that can be embedded in other models
type File struct {
	Filename  string    `bson:"filename" json:"filename"`
	Path      string    `bson:"path" json:"path"`
	MimeType  string    `bson:"mime_type" json:"mimeType"`
	Size      int64     `bson:"size" json:"size"`
	CreatedAt time.Time `bson:"created_at" json:"createdAt"`
	UpdatedAt time.Time `bson:"updated_at" json:"updatedAt"`
}
