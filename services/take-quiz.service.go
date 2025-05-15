package services

import (
	"context"
	"time"

	"github.com/visakm/archetype/graph/models"
	"github.com/visakm/archetype/types"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/exp/maps"
)

type TakeQuizService struct {
	TakeQuizColl      *mongo.Collection
	QuizParamsService *QuizParamsService
}

func NewTakeQuizService(db *mongo.Database, paramsService *QuizParamsService) *TakeQuizService {
	return &TakeQuizService{
		TakeQuizColl:      db.Collection(types.TakeQuizColl),
		QuizParamsService: paramsService,
	}
}

func (s *TakeQuizService) GetTakeQuiz(ctx context.Context, takeQuizID primitive.ObjectID) (*models.TakeQuiz, error) {
	filter := bson.M{
		"_id": takeQuizID,
		"$or": []bson.M{
			{"completedAt": nil},
			{"completedAt": primitive.DateTime(0)},
		},
	}

	var takeQuiz models.TakeQuiz
	err := s.TakeQuizColl.FindOne(ctx, filter).Decode(&takeQuiz)
	if err != nil {
		return nil, err
	}

	return &takeQuiz, nil
}

func (s *TakeQuizService) CheckQuestion(ctx context.Context, input *models.CheckQuestionInput) (*models.TakeQuiz, error) {

	// Find existing TakeQuiz or create a new one
	takeQuiz, err := s.GetTakeQuiz(ctx, input.TakeQuizID)
	if err != nil {
		return nil, err
	}

	answers := make(map[uint8]uint8)

	for _, answer := range input.Answers {
		answers[answer.AnswerNo] = answer.Intensity
	}

	// Add the new answer
	questionAnswer := types.Uint8Hash{
		input.QuestionNo: answers,
	}

	filter := bson.M{
		"_id": takeQuiz.ID,
	}
	// Check if the question has already been answered
	existingOptions := takeQuiz.Options

	// If we already have answers for this question, we need to update them
	// instead of adding a new entry
	if _, exists := existingOptions[input.QuestionNo]; exists {
		// Remove the existing answers for this question
		delete(existingOptions, input.QuestionNo)

		// Add the new answers
		existingOptions[input.QuestionNo] = answers

		// Update the questionAnswer to use the modified existingOptions
		maps.Copy(questionAnswer, existingOptions)
	} else {
		// If this is a new question, merge with existing options
		maps.Copy(questionAnswer, existingOptions)
	}

	// Upsert the document
	update := bson.M{
		"$set": bson.M{
			"options": questionAnswer,
		},
	}

	_, err = s.TakeQuizColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, err
	}

	// Update the options field in the takeQuiz object to reflect the changes
	takeQuiz.Options = questionAnswer

	return takeQuiz, nil
}

func (s *TakeQuizService) StartQuiz(ctx context.Context, input *models.StartQuizInput) (*models.TakeQuiz, error) {

	params, err := s.QuizParamsService.GetActiveParams(ctx)

	if err != nil {
		return nil, err
	}

	takeQuiz := &models.TakeQuiz{
		UserID:    input.UserID,
		QuizID:    input.QuizID,
		ParamsID:  params.ID,
		StartedAt: time.Now(),
	}

	d, err := s.TakeQuizColl.InsertOne(ctx, takeQuiz)
	if err != nil {
		return nil, err
	}

	takeQuiz.ID = d.InsertedID.(primitive.ObjectID)

	return takeQuiz, nil
}

func (s *TakeQuizService) FinishQuiz(ctx context.Context, input *models.FinishQuizInput) (*models.TakeQuiz, error) {
	filter := bson.M{
		"_id": input.TakeQuizID,
	}

	completedAt := time.Now()

	update := bson.M{
		"$set": bson.M{
			"completedAt": completedAt,
		},
	}

	// Use FindOneAndUpdate instead of UpdateOne to get the updated document
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var updatedTakeQuiz models.TakeQuiz
	err := s.TakeQuizColl.FindOneAndUpdate(ctx, filter, update, opts).Decode(&updatedTakeQuiz)
	if err != nil {
		return nil, err
	}

	updatedTakeQuiz.CompletedAt = completedAt

	return &updatedTakeQuiz, nil
}
