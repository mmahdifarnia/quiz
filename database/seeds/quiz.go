package seeds

import (
	"context"
	"time"

	"github.com/visakm/archetype_database/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// GetQuizData returns the quiz structure with questions and archetypes
func getQuizData() models.Quiz {
	now := time.Now()

	// Define all archetypes with descriptions
	archetypeResults := []models.ArchetypeResult{
		{
			Name:        "Mirror",
			Score:       0,
			Description: "You seek yourself through relational reflection.",
		},
		{
			Name:        "Map",
			Score:       0,
			Description: "You make meaning through patterns and mythic thinking.",
		},
		{
			Name:        "Collectivephile",
			Score:       0,
			Description: "You sync identity through collective resonance.",
		},
		{
			Name:        "Liminal Swimmer",
			Score:       0,
			Description: "You shapeshift and transform through liminal states.",
		},
		{
			Name:        "Symbolic Architect",
			Score:       0,
			Description: "You rebuild identity from symbolic fragments.",
		},
		{
			Name:        "Echo Weaver",
			Score:       0,
			Description: "You hold emotional memory and ancestral echoes.",
		},
		{
			Name:        "Signal Splitter",
			Score:       0,
			Description: "You disrupt and fracture false narratives.",
		},
	}

	// Define all questions with their answers
	questions := []models.Question{
		{
			Question: "Relational Invisibility: You feel unseen. What do you do?",
			Answers: []models.Answer{
				{Text: "Ask them to mirror what you said.", Archetype: "Mirror"},
				{Text: "Scan for relational patterns.", Archetype: "Map"},
				{Text: "Adapt to group energy.", Archetype: "Collectivephile"},
				{Text: "Freeze or dissociate.", Archetype: "Liminal Swimmer"},
				{Text: "Retreat inward to reconstruct a story.", Archetype: "Symbolic Architect"},
				{Text: "Feel flooded by echoes of past rejection.", Archetype: "Echo Weaver"},
				{Text: "Break the moment with something sharp.", Archetype: "Signal Splitter"},
			},
		},
		{
			Question: "Post-Masking Burnout: After being social, what happens?",
			Answers: []models.Answer{
				{Text: "Replay others' reactions.", Archetype: "Mirror"},
				{Text: "Map authenticity vs performance.", Archetype: "Map"},
				{Text: "Co-regulate through online spaces.", Archetype: "Collectivephile"},
				{Text: "Shut down or dissociate.", Archetype: "Liminal Swimmer"},
				{Text: "Rebuild identity through rituals.", Archetype: "Symbolic Architect"},
				{Text: "Cry from unprocessed emotions.", Archetype: "Echo Weaver"},
				{Text: "Mentally delete the interaction.", Archetype: "Signal Splitter"},
			},
		},
		{
			Question: "Deep Connection: You feel truly seen. What next?",
			Answers: []models.Answer{
				{Text: "Reflect them back intensely.", Archetype: "Mirror"},
				{Text: "Decode how it happened.", Archetype: "Map"},
				{Text: "Share it communally.", Archetype: "Collectivephile"},
				{Text: "Float in emotional overwhelm.", Archetype: "Liminal Swimmer"},
				{Text: "Capture it creatively.", Archetype: "Symbolic Architect"},
				{Text: "Trace it against past healing moments.", Archetype: "Echo Weaver"},
				{Text: "Accidentally disrupt it.", Archetype: "Signal Splitter"},
			},
		},
		{
			Question: "Self-Blur: Your sense of self feels blurry. What do you do?",
			Answers: []models.Answer{
				{Text: "Seek someone else's reflection.", Archetype: "Mirror"},
				{Text: "Scan for meaning patterns.", Archetype: "Map"},
				{Text: "Search online for shared language.", Archetype: "Collectivephile"},
				{Text: "Sink into stillness or fog.", Archetype: "Liminal Swimmer"},
				{Text: "Create a new ritual or identity symbol.", Archetype: "Symbolic Architect"},
				{Text: "Spiral into emotional echoes.", Archetype: "Echo Weaver"},
				{Text: "Break routine drastically.", Archetype: "Signal Splitter"},
			},
		},
		{
			Question: "Emotional Triggering: Flooded with emotion — how do you cope?",
			Answers: []models.Answer{
				{Text: "Overshare to seek understanding.", Archetype: "Mirror"},
				{Text: "Analyze micro-details.", Archetype: "Map"},
				{Text: "Reach out collectively.", Archetype: "Collectivephile"},
				{Text: "Dissociate from surroundings.", Archetype: "Liminal Swimmer"},
				{Text: "Transform experience into myth.", Archetype: "Symbolic Architect"},
				{Text: "Weep from deep body memory.", Archetype: "Echo Weaver"},
				{Text: "Say something impulsive.", Archetype: "Signal Splitter"},
			},
		},
		{
			Question: "Longing to Be Understood: How does it show up?",
			Answers: []models.Answer{
				{Text: "Try to get them to mirror you.", Archetype: "Mirror"},
				{Text: "Construct a narrative about it.", Archetype: "Map"},
				{Text: "Find similar experiences online.", Archetype: "Collectivephile"},
				{Text: "Disappear into internal fog.", Archetype: "Liminal Swimmer"},
				{Text: "Visualize inner experience symbolically.", Archetype: "Symbolic Architect"},
				{Text: "Feel connected to past wounds.", Archetype: "Echo Weaver"},
				{Text: "Act like you don't care.", Archetype: "Signal Splitter"},
			},
		},
		{
			Question: "Identity Shift: Reclaiming or breaking an old label — how did it look?",
			Answers: []models.Answer{
				{Text: "Needed others to witness it.", Archetype: "Mirror"},
				{Text: "Broke it down analytically.", Archetype: "Map"},
				{Text: "Aligned it with a collective identity.", Archetype: "Collectivephile"},
				{Text: "Felt like becoming, not deciding.", Archetype: "Liminal Swimmer"},
				{Text: "Ritualized the change.", Archetype: "Symbolic Architect"},
				{Text: "Traced emotional memory behind it.", Archetype: "Echo Weaver"},
				{Text: "Burned the whole structure.", Archetype: "Signal Splitter"},
			},
		},
	}

	return models.Quiz{
		ID:         primitive.NewObjectID(),
		Questions:  questions,
		Archetypes: archetypeResults,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

// SeedQuiz inserts the quiz data into MongoDB
func SeedQuiz(db *mongo.Database) error {

	collection := db.Collection("quizzes")
	
	quiz := getQuizData()

	_, err := collection.InsertOne(context.TODO(), quiz)
	if err != nil {
		return err
	}
	
	return nil
}