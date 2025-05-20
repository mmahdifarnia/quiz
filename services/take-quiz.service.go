package services

import (
	"context"
	"time"

	"github.com/visakm/archetype/graph/models"
	"github.com/visakm/archetype/types"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/exp/maps"
)

type TakeQuizService struct {
	TakeQuizColl      *mongo.Collection
	QuizParamsService *QuizParamsService
	ResultService     *ResultService
}

func NewTakeQuizService(db *mongo.Database, resultService *ResultService) *TakeQuizService {
	return &TakeQuizService{
		TakeQuizColl:  db.Collection(types.TakeQuizColl),
		ResultService: resultService,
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

	answers := make(types.Uint8KeyValue)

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

	takeQuiz := &models.TakeQuiz{
		UserID:    input.UserID,
		QuizID:    input.QuizID,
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
	takeQuizID := input.TakeQuizID

	filter := bson.M{
		"_id": takeQuizID,
	}

	// Use FindOneAndUpdate instead of UpdateOne to get the updated document
	var TakeQuiz models.TakeQuiz
	err := s.TakeQuizColl.FindOne(ctx, filter).Decode(&TakeQuiz)
	if err != nil {
		return nil, err
	}

	intensityMap, err := calculateIntensityMap(TakeQuiz.Options)

	if err != nil {
		return nil, err
	}

	// make results here
	result, err := s.ResultService.MakeResult(ctx, intensityMap, takeQuizID)
	completedAt := time.Now()

	if err != nil {
		return nil, err
	}

	//make 2 concurrent jobs here
	errCh := make(chan error)
	successCh := make(chan bool)

	// 1.Go routine to make pdf

	go func() {
		pdfService := NewPDFService()
		err = pdfService.generatePDF(result)
		if err != nil {
			errCh <- err
		} else {
			successCh <- true
		}
	}()

	// 2.Go routine to update TakeQuiz with result and completedAt
	go func() {
		update := bson.M{
			"$set": bson.M{
				"completedAt": completedAt,
				"result":      result,
			},
		}
		_, err = s.TakeQuizColl.UpdateOne(ctx, filter, update)
		if err != nil {
			errCh <- err
		} else {
			successCh <- true
		}
	}()

	select {
	case err := <-errCh:
		return nil, err
	case <-successCh:
		TakeQuiz.Result = *result
		TakeQuiz.CompletedAt = completedAt
		return &TakeQuiz, nil
	}

}

func calculateIntensityMap(options types.Uint8Hash) (ArchetypeIntensityMap, error) {
	intensityMap := make(ArchetypeIntensityMap)
	for _, answers := range options {
		for positionNo, intensity := range answers {
			intensityMap[models.PositionToArchetype[positionNo]] = append(intensityMap[models.PositionToArchetype[positionNo]], intensity)
		}
	}

	return intensityMap, nil
}
