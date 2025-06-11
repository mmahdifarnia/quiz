package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ShortArchetypeBS struct {
	ID       primitive.ObjectID `bson:"_id,omitempty"`
	Name     ArchetypeNameBS    `bson:"name"`
	Mantra   string             `bson:"mantra"`
	Signs    []string           `bson:"signs"`
	Planets  []string           `bson:"planets"`
	Houses   []uint8            `bson:"houses"`
	Language string             `bson:"language"`
}

// Archetype represents the archetypal roles in the cycle
type ArchetypeBS struct {
	ShortArchetypeBS   `bson:",inline"`
	Title              string    `bson:"title"`
	Function           string    `bson:"function"`
	CoreSymbol         string    `bson:"core_symbol"`
	PsychicGift        string    `bson:"psychic_gift"`
	Shadow             []string  `bson:"shadow"`
	MainDescription    string    `bson:"main_description"`
	Theme              string    `bson:"theme"`
	InnerQuestions     string    `bson:"inner_questions"`
	SymbolicSuggestion string    `bson:"symbolic_suggestion"`
	Position           uint8     `bson:"position"` // 1-7 in the cycle
	CreatedAt          time.Time `bson:"created_at"`
	UpdatedAt          time.Time `bson:"updated_at"`
}

type ArchetypeNameBS string

type ArchetypePosition map[uint8]ArchetypeNameBS

const (
	Mirror            ArchetypeNameBS = "The Mirror"
	Map               ArchetypeNameBS = "The Map"
	Collectivephile   ArchetypeNameBS = "The Collectivephile"
	LimitialSwimmer   ArchetypeNameBS = "The Liminal Swimmer"
	SymbolicArchitect ArchetypeNameBS = "The Symbolic Architect"
	EchoWeaver        ArchetypeNameBS = "The Echo Weaver"
	SignalSplitter    ArchetypeNameBS = "The Signal Splitter"
)

var PositionToArchetype = ArchetypePosition{
	1: Mirror,
	2: Map,
	3: Collectivephile,
	4: LimitialSwimmer,
	5: SymbolicArchitect,
	6: EchoWeaver,
	7: SignalSplitter,
}
