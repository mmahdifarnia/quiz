package seeds

import (
	"context"
	"time"

	"github.com/visakm/archetype/graph/models"
	"github.com/visakm/archetype/types"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// GetQuizData returns the quiz structure with questions and archetypes
func getQuizData() models.Quiz {
	now := time.Now()

	// Define all questions with their answers
	questions := []models.Question{
		{
			Number: 1,
			Title:  "Relational Invisibility",
			Text:   "You're in a conversation with someone close to you, and suddenly, you feel emotionally invisible — like they can't fully see or feel you. What's your instinctive reaction (or wish)?",
			Answers: []*models.Answer{
				{Number: 1, Text: "I ask them to mirror what I said back so I can check if I even exist in their eyes.", ArchetypeName: models.Mirror},
				{Number: 2, Text: "I mentally step out and start scanning for patterns in how they treat me vs others.", ArchetypeName: models.Map},
				{Number: 3, Text: "I adapted to the group energy — syncing with others to survive the disconnect.", ArchetypeName: models.Collectivephile},
				{Number: 4, Text: "I freeze or dissociate — it feels like I'm not even in my body.", ArchetypeName: models.LimitialSwimmer},
				{Number: 5, Text: "I retreated inward to build a narrative that would help me recover later.", ArchetypeName: models.SymbolicArchitect},
				{Number: 6, Text: "I felt overwhelmed by echoes of past invisibility or rejection.", ArchetypeName: models.EchoWeaver},
				{Number: 7, Text: "I want to break the moment entirely — say something sharp, strange, or raw.", ArchetypeName: models.SignalSplitter},
			},
		},
		{
			Number: 2,
			Title:  "Post-Masking Burnout",
			Text:   "Think about the last time you came home from being social — masked, exhausted, unsure of who you were. What happened during your decompression?",
			Answers: []*models.Answer{
				{Number: 1, Text: "I replayed how others reacted to me — needing to see myself through their eyes.", ArchetypeName: models.Mirror},
				{Number: 2, Text: "I mapped out what felt authentic vs. what felt like performance.", ArchetypeName: models.Map},
				{Number: 3, Text: "I re-entered familiar online spaces to co-regulate and re-anchor.", ArchetypeName: models.Collectivephile},
				{Number: 4, Text: "I shut down or dissociate — the self fades into background noise.", ArchetypeName: models.LimitialSwimmer},
				{Number: 5, Text: "I rebuild: ritual, journaling, playlist, identity-mapping.", ArchetypeName: models.SymbolicArchitect},
				{Number: 6, Text: "I cry or emotionally spill — not always from today, but from everything, even if it didn't fully make sense.", ArchetypeName: models.EchoWeaver},
				{Number: 7, Text: "I mentally delete the whole interaction and want to start fresh.", ArchetypeName: models.SignalSplitter},
			},
		},
		{
			Number: 3,
			Title:  "Moments of Deep Connection",
			Text:   "Think of the last time you felt truly seen by someone — maybe they mirrored your inner world back to you, named something you couldn't, or just \"got\" you. What did you do next (or wish you could have done)?",
			Answers: []*models.Answer{
				{Number: 1, Text: "I reflect back intensely — I want to show them I see them too.", ArchetypeName: models.Mirror},
				{Number: 2, Text: "I store the moment, decoding how it happened and what it means for me.", ArchetypeName: models.Map},
				{Number: 3, Text: "I wanted to share the experience with others — turn that resonance into something communal.", ArchetypeName: models.Collectivephile},
				{Number: 4, Text: "It almost overwhelmed me — I floated in the intensity, unsure how to hold it.", ArchetypeName: models.LimitialSwimmer},
				{Number: 5, Text: "I capture it creatively — a symbol, a word, something lasting.", ArchetypeName: models.SymbolicArchitect},
				{Number: 6, Text: "I compare it with past moments, tracing what made this one healing.", ArchetypeName: models.EchoWeaver},
				{Number: 7, Text: "I got nervous and accidentally disrupted it — cracked a joke, looked away, shut down.", ArchetypeName: models.SignalSplitter},
			},
		},
		{
			Number: 4,
			Title:  "Self-Blur",
			Text:   "Think back to a recent moment where your sense of identity felt blurry — you didn't quite know who you were. How did you respond?",
			Answers: []*models.Answer{
				{Number: 1, Text: "I sought someone else's reflection — a person, a message, a conversation.", ArchetypeName: models.Mirror},
				{Number: 2, Text: "I started scanning for patterns — trying to make meaning.", ArchetypeName: models.Map},
				{Number: 3, Text: "I opened social feeds or forums — searching for shared language.", ArchetypeName: models.Collectivephile},
				{Number: 4, Text: "I sank into stillness or nothingness — I couldn't access myself.", ArchetypeName: models.LimitialSwimmer},
				{Number: 5, Text: "I created structure — a new ritual, identity tag, or creative expression.", ArchetypeName: models.SymbolicArchitect},
				{Number: 6, Text: "I spiraled into emotional echoes that didn't feel fully mine.", ArchetypeName: models.EchoWeaver},
				{Number: 7, Text: "I broke from routine — drastically shifting direction to shake myself awake.", ArchetypeName: models.SignalSplitter},
			},
		},
		{
			Number: 5,
			Title:  "Emotional Triggering",
			Text:   "The last time you were emotionally triggered — overwhelmed, reactive, flooded — how did you cope or express it?",
			Answers: []*models.Answer{
				{Number: 1, Text: "I over-explained or over-shared to get someone to mirror understanding.", ArchetypeName: models.Mirror},
				{Number: 2, Text: "I retreated to mentally analyze every micro-detail of what happened.", ArchetypeName: models.Map},
				{Number: 3, Text: "I reached out to the collective — posting, venting, reading similar experiences.", ArchetypeName: models.Collectivephile},
				{Number: 4, Text: "I lost sense of time or surroundings — spacing out or shutting down.", ArchetypeName: models.LimitialSwimmer},
				{Number: 5, Text: "I turned the experience into a message or myth — transforming it.", ArchetypeName: models.SymbolicArchitect},
				{Number: 6, Text: "I wept or shook — my body remembered more than my mind.", ArchetypeName: models.EchoWeaver},
				{Number: 7, Text: "I said something impulsive, sharp, or destructive.", ArchetypeName: models.SignalSplitter},
			},
		},
		{
			Number: 6,
			Title:  "Longing to Be Understood",
			Text:   "Think about the most recent time you deeply wished someone could just understand what you were feeling or going through. How did that show up?",
			Answers: []*models.Answer{
				{Number: 1, Text: "I tried to get them to reflect me accurately — with words or empathy.", ArchetypeName: models.Mirror},
				{Number: 2, Text: "I started constructing a narrative to explain it all — even to myself.", ArchetypeName: models.Map},
				{Number: 3, Text: "I searched for people or posts that already said what I couldn't.", ArchetypeName: models.Collectivephile},
				{Number: 4, Text: "I gave up and disappeared into internal fog.", ArchetypeName: models.LimitialSwimmer},
				{Number: 5, Text: "I visualized or designed my inner experience into something translatable.", ArchetypeName: models.SymbolicArchitect},
				{Number: 6, Text: "I felt like my need to be understood was connected to past wounds.", ArchetypeName: models.EchoWeaver},
				{Number: 7, Text: "I rejected the need — acting like I didn't care, even when I did.", ArchetypeName: models.SignalSplitter},
			},
		},
		{
			Number: 7,
			Title:  "Identity Shift",
			Text:   "When did you last consciously try to reclaim, shape, or break from an identity label or self-perception? What did that moment look like?",
			Answers: []*models.Answer{
				{Number: 1, Text: "I needed others to witness or affirm it — to feel like it was real.", ArchetypeName: models.Mirror},
				{Number: 2, Text: "I broke it down like a system — what's true? what's performative?", ArchetypeName: models.Map},
				{Number: 3, Text: "I tried to align it with something shared — something collective.", ArchetypeName: models.Collectivephile},
				{Number: 4, Text: "I felt unclear — it was more like becoming than deciding.", ArchetypeName: models.LimitialSwimmer},
				{Number: 5, Text: "I ritualized it — through art, words, expression.", ArchetypeName: models.SymbolicArchitect},
				{Number: 6, Text: "I traced the emotional memory of who I've been before.", ArchetypeName: models.EchoWeaver},
				{Number: 7, Text: "I discarded the whole structure — burned the box.", ArchetypeName: models.SignalSplitter},
			},
		},
	}

	return models.Quiz{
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
	collection := db.Collection(types.QuizColl)

	quiz := getQuizData()

	_, err := collection.InsertOne(context.TODO(), quiz)
	if err != nil {
		return err
	}

	return nil
}
