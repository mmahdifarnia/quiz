package services

import (
	"context"
	"math"
	"math/rand"
	"sort"

	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ScoreService struct {
	ParamsService *QuizParamsService
}

type ArchetypeIntensityMap map[models.ArchetypeNameBS][]uint8
type ArchetypeFloatMap map[models.ArchetypeNameBS]float64

func NewScoreService(paramsService *QuizParamsService) *ScoreService {
	return &ScoreService{
		ParamsService: paramsService,
	}
}

// nonLinearCompression applies non-linear compression to an intensity value
func nonLinearCompression(intensity uint8, maxIntensity uint8, exponent float64) float64 {
	i := math.Max(0, math.Min(float64(intensity), float64(maxIntensity)))
	return 1 - math.Pow(float64(maxIntensity-uint8(i))/float64(maxIntensity), exponent)
}

// ScoreArchetypes calculates scores for each archetype based on intensity maps
func (s *ScoreService) ScoreArchetypes(ctx context.Context, intensityMap ArchetypeIntensityMap) ([]*models.ScoreBS, primitive.ObjectID, error) {
	// Apply jitter to weights - using uniform distribution between (1-jitter) and (1+jitter)
	params, err := s.ParamsService.GetActiveParams(ctx)

	if err != nil {
		return nil, primitive.NilObjectID, err
	}

	jitter := params.Jitter
	countWeight := params.CountWeight
	intensityWeight := params.IntensityWeight
	exponent := params.Exponent
	noiseScale := params.NoiseScale
	maxIntensity := params.IntensityMax

	countWeight *= (1 - jitter) + rand.Float64()*(2*jitter)
	intensityWeight *= (1 - jitter) + rand.Float64()*(2*jitter)

	rawScores := make(ArchetypeFloatMap)
	for archetype, intensities := range intensityMap {
		countBonus := countWeight * float64(len(intensities))

		intensityBonus := 0.0
		for _, intensity := range intensities {
			intensityBonus += intensityWeight * nonLinearCompression(intensity, maxIntensity, exponent)
		}

		rawScores[archetype] = countBonus + intensityBonus
	}

	// Inject small random noise to prevent ties
	noisedScores := make(ArchetypeFloatMap)
	for k, v := range rawScores {
		noisedScores[k] = v + (-noiseScale + rand.Float64()*(2*noiseScale))
	}

	// Calculate total for normalization
	total := 0.0
	for _, score := range noisedScores {
		total += score
	}

	// Normalize scores
	normalizedScores := make(ArchetypeFloatMap)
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
	var results []*models.ScoreBS
	for archetype, score := range normalizedScores {
		results = append(results, &models.ScoreBS{
			ArchetypeName: archetype,
			Score:         score,
		})
	}

	// Sort by score in descending order
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results, params.ID, nil
}
