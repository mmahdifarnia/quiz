package services

import (
	"context"
	"math"
	"math/rand"
	"sort"

	"github.com/visakm/archetype/graph/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const quizCollection = "quizzes"

type QuizService struct {
	Coll *mongo.Collection
}

func NewQuizService(db *mongo.Database) *QuizService {
	return &QuizService{
		Coll: db.Collection(quizCollection),
	}
}

func (s *QuizService) GetActiveQuiz(ctx context.Context) (*models.Quiz, error) {
	quiz := &models.Quiz{}
	err := s.Coll.FindOne(ctx, bson.M{"active": true}).Decode(quiz)

	if err != nil {
		return nil, err
	}
	return quiz, nil
}

// func (s *QuizService) getQuizParams(id primitive.ObjectID) (*models.QuizParams, error) {
// 	params := &models.QuizParams{}
// 	err := s.Coll.FindOne(s.Ctx, bson.M{"_id": id}).Decode(params)
// 	if err != nil {
// 		return nil, err
// 	}
// 	return params, nil
// }

// func (s *QuizService) TakeQuiz(quizId primitive.ObjectID, paramsId primitive.ObjectID) (*models.TakeQuiz, error) {

// 	quiz, err := s.GetQuiz(quizId)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// params, err := s.getQuizParams(paramsId)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return quiz , nil
// }

// NonlinearCompression applies non-linear compression to an intensity value
func NonlinearCompression(intensity float64, maxIntensity float64, exponent float64) float64 {
	i := math.Max(0, math.Min(intensity, maxIntensity))
	return 1 - math.Pow((maxIntensity-i)/maxIntensity, exponent)
}

// DefaultNonlinearCompression applies non-linear compression with default parameters
func DefaultNonlinearCompression(intensity float64) float64 {
	return NonlinearCompression(intensity, 10, 1.8)
}

// ScoreArchetypesResult represents the result of scoring archetypes
type ScoreArchetypesResult struct {
	ArchetypeName string
	Score         float64
}

// ScoreArchetypes calculates scores for each archetype based on intensity maps
func ScoreArchetypes(intensityMap map[string][]float64, countWeight, intensityWeight, exponent, jitter, noiseScale float64) []ScoreArchetypesResult {
	// Apply jitter to weights - using uniform distribution between (1-jitter) and (1+jitter)
	countWeight *= (1 - jitter) + rand.Float64()*(2*jitter)
	intensityWeight *= (1 - jitter) + rand.Float64()*(2*jitter)

	rawScores := make(map[string]float64)
	for archetype, intensities := range intensityMap {
		countBonus := countWeight * float64(len(intensities))

		intensityBonus := 0.0
		for _, intensity := range intensities {
			intensityBonus += intensityWeight * NonlinearCompression(intensity, 10, exponent)
		}

		rawScores[archetype] = countBonus + intensityBonus
	}

	// Inject small random noise to prevent ties
	noisedScores := make(map[string]float64)
	for k, v := range rawScores {
		noisedScores[k] = v + (-noiseScale + rand.Float64()*(2*noiseScale))
	}

	// Calculate total for normalization
	total := 0.0
	for _, score := range noisedScores {
		total += score
	}

	// Normalize scores
	normalizedScores := make(map[string]float64)
	if total > 0 {
		for k, v := range noisedScores {
			normalizedScores[k] = v / total
		}
	} else {
		for k := range noisedScores {
			normalizedScores[k] = 0.0
		}
	}

	// Convert to slice for sorting
	var results []ScoreArchetypesResult
	for archetype, score := range normalizedScores {
		results = append(results, ScoreArchetypesResult{
			ArchetypeName: archetype,
			Score:         score,
		})
	}

	// Sort by score in descending order
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results
}

// ScoreArchetypesWithDefaults calculates scores using default parameter values
func ScoreArchetypesWithDefaults(intensityMap map[string][]float64) []ScoreArchetypesResult {
	return ScoreArchetypes(intensityMap, 1.1, 1.2, 1.8, 0.02, 1e-3)
}

// ExampleUsage demonstrates how to use the scoring functions
func (s *QuizService) ExampleUsage() []ScoreArchetypesResult {
	// Example intensity map similar to the Python example
	intensityMap := map[string][]float64{
		"Mirror":     {7, 4},
		"Map":        {},
		"Collective": {2},
		"Liminal":    {9, 9, 9},
		"Architect":  {4, 2, 3, 3},
		"Echo":       {2, 1, 1, 1, 1},
		"Splitter":   {2, 1, 1, 1, 1},
	}

	// Use the function with default parameters
	return ScoreArchetypesWithDefaults(intensityMap)
}

// CalculateArchetypeScores calculates the archetype scores for a user based on their quiz responses
func (s *QuizService) CalculateArchetypeScores(userResponses map[string][]float64) ([]ScoreArchetypesResult, error) {
	// You could fetch any necessary parameters from the database here
	// For example, you might want to customize weights per user or quiz

	// For now, we'll use the default parameters
	results := ScoreArchetypesWithDefaults(userResponses)

	// You could store the results in the database
	// Or perform additional processing

	return results, nil
}
