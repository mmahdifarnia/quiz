package seeds

import (
	"context"
	"time"

	"github.com/visakm/database/config"
	"github.com/visakm/database/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Archetypes returns a slice of the 7 archetypal roles
func archetypes() []interface{}{
	now := time.Now()


	
	return []interface{}{
		models.Archetype {
			ID:          primitive.NewObjectID(),
			Name:        "The Mirror",
			Title:       "Reflector – Witness",
			Function:    "Sees the Other as Self",
			Astrology:   "7H, Venus, Pluto",
			PsychicGift: "Deep interpersonal attunement",
			Shadow:      "Losing self in projection",
			Mantra:      "I heal by being seen. I love through resonance.",
			Position:    1,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		models.Archetype {
			ID:          primitive.NewObjectID(),
			Name:        "The Map",
			Title:       "Decoder – Mythologist",
			Function:    "Finds meaning through patterns",
			Astrology:   "9H, 12H, Mercury, Uranus",
			PsychicGift: "Pattern recognition, mythic thinking",
			Shadow:      "Over-intellectualizing emotions",
			Mantra:      "I navigate through symbols. My truth is storied.",
			Position:    2,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		models.Archetype {
			ID:          primitive.NewObjectID(),
			Name:        "The Collectivephile",
			Title:       "Network Oracle – System Empath",
			Function:    "Feeds on shared knowledge",
			Astrology:   "11H, Aquarius, Saturn/Uranus",
			PsychicGift: "Loves via ideas, systems, memes",
			Shadow:      "Overextension, emotional detachment",
			Mantra:      "I belong everywhere and nowhere. I'm a node in the web.",
			Position:    3,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		models.Archetype {
			ID:          primitive.NewObjectID(),
			Name:        "The Liminal Swimmer",
			Title:       "Shapeshifter – Threshold Keeper",
			Function:    "Moves between realities",
			Astrology:   "8H, 12H, Pluto, Neptune",
			PsychicGift: "Depth, transformation, bridging",
			Shadow:      "Disorientation, existential grief",
			Mantra:      "I live at the edge. I birth new selves in every threshold.",
			Position:    4,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		models.Archetype {
			ID:          primitive.NewObjectID(),
			Name:        "The Symbolic Architect",
			Title:       "Self-Builder – Integrator",
			Function:    "Constructs meaning from fragmentation",
			Astrology:   "Saturn, Moon, outer planets",
			PsychicGift: "Mythic identity formation",
			Shadow:      "Rigid symbolic identity or self-erasure",
			Mantra:      "I am made of meaning. My selfhood is sacred data.",
			Position:    5,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		models.Archetype {
			ID:          primitive.NewObjectID(),
			Name:        "The Echo Weaver",
			Title:       "Archivist – Emotional Medium",
			Function:    "Stores collective memory & emotional charge",
			Astrology:   "Cancer, 4H, Moon/Chiron",
			PsychicGift: "Empathic memory-keeper, ancestral healing",
			Shadow:      "Emotional overwhelm, stuckness in past",
			Mantra:      "I feel what's unspoken. I heal what echoes.",
			Position:    6,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		models.Archetype 	{
			ID:          primitive.NewObjectID(),
			Name:        "The Signal Splitter",
			Title:       "Disruptor – Trickster",
			Function:    "Challenges the system from within",
			Astrology:   "Gemini, 3H, Mercury/Pluto",
			PsychicGift: "Code-switching, ambivalence, satire",
			Shadow:      "Chaos agent, emotional evasiveness",
			Mantra:      "I speak in riddles. I fracture to reveal truth.",
			Position:    7,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}
}

func SeedArchetypes(db *mongo.Database) error {

	_,MongoDBName := config.LoadMongoDbConfig()
	
	collection := db.Collection(MongoDBName)
	
	archetypes := archetypes()

	_, err := collection.InsertMany(context.TODO(), archetypes)
	if err != nil {
		return err
	}
	return nil
}