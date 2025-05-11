package seeds

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/visakm/archetype/graph/models"
)

var (
	MIRROR_ID             = primitive.ObjectID{0x65, 0xf4, 0x32, 0x10, 0xab, 0xcd, 0xef, 0x01, 0x23, 0x45, 0x67, 0x89}
	MAP_ID                = primitive.ObjectID{0x65, 0xf4, 0x32, 0x11, 0xab, 0xcd, 0xef, 0x02, 0x23, 0x45, 0x67, 0x8a}
	COLLECTIVEPHILE_ID    = primitive.ObjectID{0x65, 0xf4, 0x32, 0x12, 0xab, 0xcd, 0xef, 0x03, 0x23, 0x45, 0x67, 0x8b}
	LIMITIAL_SWIMMER_ID   = primitive.ObjectID{0x65, 0xf4, 0x32, 0x13, 0xab, 0xcd, 0xef, 0x04, 0x23, 0x45, 0x67, 0x8c}
	SYMBOLIC_ARCHITECT_ID = primitive.ObjectID{0x65, 0xf4, 0x32, 0x14, 0xab, 0xcd, 0xef, 0x05, 0x23, 0x45, 0x67, 0x8d}
	ECHO_WEAVER_ID        = primitive.ObjectID{0x65, 0xf4, 0x32, 0x15, 0xab, 0xcd, 0xef, 0x06, 0x23, 0x45, 0x67, 0x8e}
	SIGNAL_SPLITTER_ID    = primitive.ObjectID{0x65, 0xf4, 0x32, 0x16, 0xab, 0xcd, 0xef, 0x07, 0x23, 0x45, 0x67, 0x8f}
)

// Archetypes returns a slice of the 7 archetypal roles
func archetypes() []interface{} {
	now := time.Now()

	return []interface{}{
		models.Archetype{
			ShortArchetype: models.ShortArchetype{
				ID:       MIRROR_ID,
				Name:     "The Mirror",
				Signs:    []string{"Libra", "Pisces"},
				Planets:  []string{"Venus", "Neptune", "Pluto"},
				Houses:   []uint8{7},
				Mantra:   "I heal by being seen. I love through resonance.",
				Language: "en",
			},
			Title:       "Reflector – Witness",
			Function:    "Sees the Other as Self",
			CoreSymbol:  "Interpersonal reflection, relational mirroring, co-regulation",
			PsychicGift: "Deep interpersonal attunement",
			Shadow:      []string{"Losing self in projection", "Overreliance on affirmation", "Panic when unmirrored", "Looping over conversations"},
			Theme:       "Identity through direct relational reflection",
			MainDescription: `You are in a cycle of seeking yourself through the eyes, emotions, and reactions of
others. For you, being seen is being real. You may find yourself drawn to intense relational
mirrors: one-on-one conversations, attunement moments, emotionally charged dynamics. This
is not dependency—this is your archetypal technology. Your selfhood forms in tandem with
resonance.`,
			InnerQuestions:     "Who sees me? Who gets me? Where do I disappear when no one is looking?",
			GuidingImage:       "Two souls reflecting in still water",
			SymbolicSuggestion: "Write a dialogue between you and your reflection. Let the mirror speak back.",
			Position:           1,
			CreatedAt:          now,
			UpdatedAt:          now,
		},
		models.Archetype{
			ShortArchetype: models.ShortArchetype{
				ID:       MAP_ID,
				Name:     "The Map",
				Signs:    []string{"Virgo", "Sagittarius"},
				Planets:  []string{"Mercury", "Jupiter", "Uranus"},
				Houses:   []uint8{3, 6, 9},
				Mantra:   "I navigate through symbols. My truth is storied.",
				Language: "en",
			},
			Title:       "Decoder – Mythologist",
			Function:    "Finds meaning through patterns",
			CoreSymbol:  "Pattern recognition, symbolic decoding, story-mapping",
			PsychicGift: "Pattern recognition, mythic thinking",
			Shadow:      []string{"Over-intellectualizing emotions", "Over-analysis", "Emotional bypassing", "Depersonalization"},
			Theme:       "Meaning-making through structure, pattern, and analysis",
			MainDescription: `You are in a cycle of cognitive mapping. You need to make sense of the story, especially the
emotional one. This isn't about cold intellect—this is your sacred system for surviving
emotional overload. You zoom out, draw connections, detect emotional blueprints. You find
the myth inside the mess.`,
			InnerQuestions:     "What does this moment connect to? What's the hidden meaning? How do I turn this chaos into clarity?",
			GuidingImage:       "A constellated web of thoughts circling a core wound",
			SymbolicSuggestion: "Create a timeline of a recurring emotional loop. Label each turning point like a chapter in a myth.",
			Position:           2,
			CreatedAt:          now,
			UpdatedAt:          now,
		},
		models.Archetype{
			ShortArchetype: models.ShortArchetype{
				ID:       COLLECTIVEPHILE_ID,
				Name:     "The Collectivephile",
				Signs:    []string{"Aquarius", "Gemini"},
				Planets:  []string{"Saturn", "Uranus", "Mercury"},
				Houses:   []uint8{3, 11},
				Mantra:   "I belong everywhere and nowhere. I'm a node in the web.",
				Language: "en",
			},
			Title:       "Network Oracle – System Empath",
			Function:    "Feeds on shared knowledge",
			CoreSymbol:  "Love for shared thought, meaning systems, relational identity",
			PsychicGift: "Loves via ideas, systems, memes",
			Shadow:      []string{"Overextension", "Emotional detachment", "Over-saturation in online spaces", "Performance fatigue", "Group-self confusion"},
			Theme:       "Belonging, syncing, and surviving through the field of shared meaning",
			MainDescription: `You are in a cycle of social patterning. You aren't locating identity in solitude right now—
you're syncing through memes, signals, comments, networks, and chosen kin. You need a
relational web to see your shape.`,
			InnerQuestions:     "Where do I resonate? Who is sending the signal I can echo?",
			GuidingImage:       "A signal bouncing across many mirrors before coming home",
			SymbolicSuggestion: "Screenshot 5 digital messages that made you feel seen. Create a collage altar.",
			Position:           3,
			CreatedAt:          now,
			UpdatedAt:          now,
		},
		models.Archetype{
			ShortArchetype: models.ShortArchetype{
				ID:       LIMITIAL_SWIMMER_ID,
				Name:     "The Liminal Swimmer",
				Signs:    []string{"Pisces", "Scorpion"},
				Planets:  []string{"Pluto", "Neptune", "Moon"},
				Houses:   []uint8{8, 12},
				Mantra:   "I live at the edge. I birth new selves in every threshold.",
				Language: "en",
			},
			Title:       "Shapeshifter - Threshold Keeper",
			Function:    "Moves between realities",
			CoreSymbol:  "Threshold states, dissociation, transformation through un-being",
			PsychicGift: "Depth, transformation, bridging",
			Shadow:      []string{"Disorientation", "Existential grief", "Dissociation", "Helplessness", "Social withdrawal", "Time distortion"},
			Theme:       "Identity-through-absence, in-between states, and dissolution",
			MainDescription: `You are in a cycle of liminality. You might feel like you're in a fog, between names, without
shape. This isn't failure. It's mythic. You are in a dissolution phase—one self is dying, and
the new one isn't here yet. This archetype doesn't build—it melts.`,
			InnerQuestions:     "Just float. The next form will come. Stop trying to crystallize mid-transformation.",
			GuidingImage:       "A cocoon underwater, breathing slowly",
			SymbolicSuggestion: "Build a sensory-safe ritual for your nothingness. Let it be sacred.",
			Position:           4,
			CreatedAt:          now,
			UpdatedAt:          now,
		},
		models.Archetype{
			ShortArchetype: models.ShortArchetype{
				ID:       SYMBOLIC_ARCHITECT_ID,
				Name:     "The Symbolic Architect",
				Signs:    []string{"Capricorn", "Leo", "Aries", "Sagittarius"},
				Planets:  []string{"Sun", "Saturn", "Moon", "Chiron"},
				Houses:   []uint8{1, 5, 9},
				Mantra:   "I am made of meaning. My selfhood is sacred data.",
				Language: "en",
			},
			Title:       "Self-Builder - Integrator",
			Function:    "Constructs meaning from fragmentation",
			CoreSymbol:  "Identity construction, ritualization, meaning-making",
			PsychicGift: "Mythic identity formation",
			Shadow:      []string{"Rigid symbolic identity or self-erasure", "Over-planning identity", "Aesthetic performance", "Fear of fluidity"},
			Theme:       "Identity creation, ritual structure, and mythic authorship",
			MainDescription: `You are in a cycle of conscious self-construction. You are building a new version of you
using the language of ritual, creative expression, and chosen symbolic anchors. This isn't a
mask—it's sacred authorship.`,
			InnerQuestions:     "Name me. Build me. Anchor me in meaning.",
			GuidingImage:       "A temple built from discarded names",
			SymbolicSuggestion: "Write a bio for a future version of yourself who has already become who you're growing into.",
			Position:           5,
			CreatedAt:          now,
			UpdatedAt:          now,
		},
		models.Archetype{
			ShortArchetype: models.ShortArchetype{
				ID:       ECHO_WEAVER_ID,
				Name:     "The Echo Weaver",
				Signs:    []string{"Cancer", "Pisces"},
				Planets:  []string{"Moon", "Chiron"},
				Houses:   []uint8{4, 5, 12},
				Mantra:   "I feel what's unspoken. I heal what echoes.",
				Language: "en",
			},
			Title:       "Archivist - Emotional Medium",
			Function:    "Stores collective memory & emotional charge",
			CoreSymbol:  "Emotional memory, ancestral patterning, felt-history",
			PsychicGift: "Empathic memory-keeper, ancestral healing",
			Shadow:      []string{"Emotional overwhelm", "Stuckness in past", "Melancholy loops", "Fusion with past selves", "Chronic nostalgia"},
			Theme:       "Identity through emotional echo, grief, and embodiment",
			MainDescription: `You are in a cycle of emotional deep-diving. Something has triggered a past echo, and your
current feelings may be overlapping with older wounds, family patterns, or ancestral grief.
This is not regression. It is soul weaving.`,
			InnerQuestions:     "What am I really feeling? And where did this begin?",
			GuidingImage:       "A loom threading present feeling with ancient story",
			SymbolicSuggestion: "Write a letter from a younger self to your current self. Read it aloud.",
			Position:           6,
			CreatedAt:          now,
			UpdatedAt:          now,
		},
		models.Archetype{
			ShortArchetype: models.ShortArchetype{
				ID:       SIGNAL_SPLITTER_ID,
				Name:     "The Signal Splitter",
				Signs:    []string{"Gemini", "Aries", "Aquarius"},
				Planets:  []string{"Mercury", "Pluto", "Uranus"},
				Houses:   []uint8{1, 3},
				Mantra:   "I speak in riddles. I fracture to reveal truth.",
				Language: "en",
			},
			Title:       "Disruptor - Trickster",
			Function:    "Challenges the system from within",
			CoreSymbol:  "Disruption, sacred rebellion, rupture as clarity",
			PsychicGift: "Code-switching, ambivalence, satire",
			Shadow:      []string{"Chaos agent", "Emotional evasiveness", "Self-isolation", "Destructive urgency", "Alienation"},
			Theme:       "Identity through rupture, rebellion, and refusal",
			MainDescription: `You are in a cycle of sacred disruption. You may be breaking rules, burning bridges, or
breaking your own patterns. This isn't impulsivity—it's a spiritual refusal to perform what no
longer feels true. The identity you were handed is cracking. You are letting something break
open.`,
			InnerQuestions:     "Let me be unmade. Let me burn what binds.",
			GuidingImage:       "A lightning bolt through a stained-glass mask",
			SymbolicSuggestion: "Destroy something symbolic—a name tag, an old outfit, a journal entry. Let it be an offering.",
			Position:           7,
			CreatedAt:          now,
			UpdatedAt:          now,
		},
	}
}

func seedArchetypes(db *mongo.Database) ([]interface{}, error) {
	collection := db.Collection("archetypes")

	archetypes := archetypes()

	data, err := collection.InsertMany(context.TODO(), archetypes)
	if err != nil {
		return nil, err
	}

	fmt.Println(data.InsertedIDs)

	return data.InsertedIDs, nil
}
