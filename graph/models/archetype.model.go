package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ShortArchetype struct {
	ID       primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name     ArchetypeName      `bson:"name" json:"name"`
	Mantra   string             `bson:"mantra" json:"mantra"`
	Signs    []string           `bson:"signs" json:"signs"`
	Planets  []string           `bson:"planets" json:"planets"`
	Houses   []uint8            `bson:"houses" json:"houses"`
	Glyph    File               `bson:"glyph" json:"glyph"`
	Language string             `bson:"language" json:"language"`
}

// Archetype represents the archetypal roles in the cycle
type Archetype struct {
	ShortArchetype     `bson:",inline" json:",inline"`
	Title              string    `bson:"title" json:"title"`
	Function           string    `bson:"function" json:"function"`
	CoreSymbol         string    `bson:"core_symbol" json:"coreSymbol"`
	PsychicGift        string    `bson:"psychic_gift" json:"psychicGift"`
	Shadow             []string  `bson:"shadow" json:"shadow"`
	Theme              string    `bson:"theme" json:"theme"`
	MainDescription    string    `bson:"main_description" json:"mainDescription"`
	InnerQuestions     string    `bson:"inner_questions" json:"innerQuestions"`
	SymbolicSuggestion string    `bson:"symbolic_suggestion" json:"symbolicSuggestion"`
	Position           uint8     `bson:"position" json:"position"` // 1-7 in the cycle
	CreatedAt          time.Time `bson:"created_at" json:"createdAt"`
	UpdatedAt          time.Time `bson:"updated_at" json:"updatedAt"`
}

type ArchetypeName string

const (
	// Mirror represents the Mirror archetype type.
	Mirror ArchetypeName = "The Mirror"
	// Map represents the Map archetype type.
	Map ArchetypeName = "The Map"
	// Collectivephile represents the Collectivephile archetype type.
	Collectivephile ArchetypeName = "The Collectivephile"
	// LimitialSwimmer represents the Limitial Swimmer archetype type.
	LimitialSwimmer ArchetypeName = "The Liminal Swimmer"
	// SymbolicArchitect represents the Symbolic Architect archetype type.
	SymbolicArchitect ArchetypeName = "The Symbolic Architect"
	// EchoWeaver represents the Echo Weaver archetype type.
	EchoWeaver ArchetypeName = "The Echo Weaver"
	// SignalSplitter represents the Signal Splitter archetype type.
	SignalSplitter ArchetypeName = "The Signal Splitter"
)
