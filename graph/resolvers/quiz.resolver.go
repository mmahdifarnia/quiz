package resolvers

import (
	"context"

	"github.com/visakm/archetype/graph/models"
)

// Quiz resolver
func (r *queryResolver) Quiz(ctx context.Context) (*models.Quiz, error) {
	// Implement this to return a default quiz or the latest one without requiring an ID parameter
	return r.QuizService.GetActiveQuiz(ctx)
}

// CheckQuestion resolver
func (r *mutationResolver) CheckQuestion(ctx context.Context, input models.CheckQuestionInput) (*models.TakeQuiz, error) {
	// Convert each item in the input slice to a pointer
	return r.QuizService.TakeQuizService.CheckQuestion(ctx, &input)
}

// StartQuiz resolver
func (r *mutationResolver) StartQuiz(ctx context.Context, input models.StartQuizInput) (*models.TakeQuiz, error) {
	return r.QuizService.TakeQuizService.StartQuiz(ctx, &input)
}

// FinishQuiz resolver
func (r *mutationResolver) FinishQuiz(ctx context.Context, input models.FinishQuizInput) (*models.TakeQuiz, error) {
	return r.QuizService.TakeQuizService.FinishQuiz(ctx, &input)
}
