package seeds

import (
	"context"
	"time"

	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/config"
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// GetQuizData returns the quiz structure with questions and archetypes
func getQuizData() models.QuizBS {
	now := time.Now()

	// Define all questions with their answers
	questions := []*models.QuestionBS{
		{
			Number: 1,
			Title:  "Relational Invisibility",
			Text:   "You're in a conversation with someone close to you, and suddenly, you feel emotionally invisible — like they can't fully see or feel you. What's your instinctive reaction (or wish)?",
			Answers: []*models.AnswerBS{
				{Number: 1, Text: "I ask them to mirror what I said back so I can check if I even exist in their eyes."},
				{Number: 2, Text: "I mentally step out and start scanning for patterns in how they treat me vs others."},
				{Number: 3, Text: "I adapted to the group energy — syncing with others to survive the disconnect."},
				{Number: 4, Text: "I freeze or dissociate — it feels like I'm not even in my body."},
				{Number: 5, Text: "I retreated inward to build a narrative that would help me recover later."},
				{Number: 6, Text: "I felt overwhelmed by echoes of past invisibility or rejection."},
				{Number: 7, Text: "I want to break the moment entirely — say something sharp, strange, or raw."},
			},
		},
		{
			Number: 2,
			Title:  "Post-Masking Burnout",
			Text:   "Think about the last time you came home from being social — masked, exhausted, unsure of who you were. What happened during your decompression?",
			Answers: []*models.AnswerBS{
				{Number: 1, Text: "I replayed how others reacted to me — needing to see myself through their eyes."},
				{Number: 2, Text: "I mapped out what felt authentic vs. what felt like performance."},
				{Number: 3, Text: "I re-entered familiar online spaces to co-regulate and re-anchor."},
				{Number: 4, Text: "I shut down or dissociate — the self fades into background noise."},
				{Number: 5, Text: "I rebuild: ritual, journaling, playlist, identity-mapping."},
				{Number: 6, Text: "I cry or emotionally spill — not always from today, but from everything, even if it didn't fully make sense."},
				{Number: 7, Text: "I mentally delete the whole interaction and want to start fresh."},
			},
		},
		{
			Number: 3,
			Title:  "Moments of Deep Connection",
			Text:   "Think of the last time you felt truly seen by someone — maybe they mirrored your inner world back to you, named something you couldn't, or just \"got\" you. What did you do next (or wish you could have done)?",
			Answers: []*models.AnswerBS{
				{Number: 1, Text: "I reflect back intensely — I want to show them I see them too."},
				{Number: 2, Text: "I store the moment, decoding how it happened and what it means for me."},
				{Number: 3, Text: "I wanted to share the experience with others — turn that resonance into something communal."},
				{Number: 4, Text: "It almost overwhelmed me — I floated in the intensity, unsure how to hold it."},
				{Number: 5, Text: "I capture it creatively — a symbol, a word, something lasting."},
				{Number: 6, Text: "I compare it with past moments, tracing what made this one healing."},
				{Number: 7, Text: "I got nervous and accidentally disrupted it — cracked a joke, looked away, shut down."},
			},
		},
		{
			Number: 4,
			Title:  "Self-Blur",
			Text:   "Think back to a recent moment where your sense of identity felt blurry — you didn't quite know who you were. How did you respond?",
			Answers: []*models.AnswerBS{
				{Number: 1, Text: "I sought someone else's reflection — a person, a message, a conversation."},
				{Number: 2, Text: "I started scanning for patterns — trying to make meaning."},
				{Number: 3, Text: "I opened social feeds or forums — searching for shared language."},
				{Number: 4, Text: "I sank into stillness or nothingness — I couldn't access myself."},
				{Number: 5, Text: "I created structure — a new ritual, identity tag, or creative expression."},
				{Number: 6, Text: "I spiraled into emotional echoes that didn't feel fully mine."},
				{Number: 7, Text: "I broke from routine — drastically shifting direction to shake myself awake."},
			},
		},
		{
			Number: 5,
			Title:  "Emotional Triggering",
			Text:   "The last time you were emotionally triggered — overwhelmed, reactive, flooded — how did you cope or express it?",
			Answers: []*models.AnswerBS{
				{Number: 1, Text: "I over-explained or over-shared to get someone to mirror understanding."},
				{Number: 2, Text: "I retreated to mentally analyze every micro-detail of what happened."},
				{Number: 3, Text: "I reached out to the collective — posting, venting, reading similar experiences."},
				{Number: 4, Text: "I lost sense of time or surroundings — spacing out or shutting down."},
				{Number: 5, Text: "I turned the experience into a message or myth — transforming it."},
				{Number: 6, Text: "I wept or shook — my body remembered more than my mind."},
				{Number: 7, Text: "I said something impulsive, sharp, or destructive."},
			},
		},
		{
			Number: 6,
			Title:  "Longing to Be Understood",
			Text:   "Think about the most recent time you deeply wished someone could just understand what you were feeling or going through. How did that show up?",
			Answers: []*models.AnswerBS{
				{Number: 1, Text: "I tried to get them to reflect me accurately — with words or empathy."},
				{Number: 2, Text: "I started constructing a narrative to explain it all — even to myself."},
				{Number: 3, Text: "I searched for people or posts that already said what I couldn't."},
				{Number: 4, Text: "I gave up and disappeared into internal fog."},
				{Number: 5, Text: "I visualized or designed my inner experience into something translatable."},
				{Number: 6, Text: "I felt like my need to be understood was connected to past wounds."},
				{Number: 7, Text: "I rejected the need — acting like I didn't care, even when I did."},
			},
		},
		{
			Number: 7,
			Title:  "Identity Shift",
			Text:   "When did you last consciously try to reclaim, shape, or break from an identity label or self-perception? What did that moment look like?",
			Answers: []*models.AnswerBS{
				{Number: 1, Text: "I needed others to witness or affirm it — to feel like it was real."},
				{Number: 2, Text: "I broke it down like a system — what's true? what's performative?"},
				{Number: 3, Text: "I tried to align it with something shared — something collective."},
				{Number: 4, Text: "I felt unclear — it was more like becoming than deciding."},
				{Number: 5, Text: "I ritualized it — through art, words, expression."},
				{Number: 6, Text: "I traced the emotional memory of who I've been before."},
				{Number: 7, Text: "I discarded the whole structure — burned the box."},
			},
		},
	}

	return models.QuizBS{
		ID:        primitive.NewObjectID(),
		Questions: questions,
		Version:   "1.0.0",
		Active:    true,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// SeedQuiz inserts the quiz data into MongoDB
func seedQuiz(db *mongo.Database) error {
	collection := db.Collection(config.APP_CONFIG.MONGODB_QUIZ_COLL)

	quiz := getQuizData()

	_, err := collection.InsertOne(context.TODO(), quiz)
	if err != nil {
		return err
	}

	return nil
}
