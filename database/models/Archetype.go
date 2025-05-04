package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Archetype represents the archetypal roles in the cycle
type Archetype struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name          string             `bson:"name" json:"name"`
	Title         string             `bson:"title" json:"title"`
	Function      string             `bson:"function" json:"function"`
	Astrology     string             `bson:"astrology" json:"astrology"`
	PsychicGift   string             `bson:"psychic_gift" json:"psychicGift"`
	Shadow        string             `bson:"shadow" json:"shadow"`
	Mantra        string             `bson:"mantra" json:"mantra"`
	Description   string             `bson:"description" json:"description"`
	Position      int                `bson:"position" json:"position"` // 1-7 in the cycle
	CreatedAt     time.Time          `bson:"created_at" json:"createdAt"`
	UpdatedAt     time.Time          `bson:"updated_at" json:"updatedAt"`
	Files         []File             `bson:"files" json:"files"`
}
