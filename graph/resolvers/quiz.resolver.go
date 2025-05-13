package resolvers

import (
	"context"

	"github.com/visakm/archetype/graph/models"
)

// GetQuiz resolver
func (r *queryResolver) Quiz(ctx context.Context) (*models.Quiz, error) {
	// Implement this to return a default quiz or the latest one without requiring an ID parameter
	return r.QuizService.GetActiveQuiz(ctx)
}

// func (r *mutationResolver) TakeQuiz(ctx context.Context, quizId primitive.ObjectID, paramsId primitive.ObjectID) (*models.TakeQuiz, error) {
// 	return r.QuizService.TakeQuiz(quizId, paramsId)
// }
