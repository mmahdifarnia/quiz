package services

import (
	"context"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/config"
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/grpc/stub"
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/models"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/aaa_pb"
	"gitlab.testiny.ir/mirror-map/backend/minio"
	"gitlab.testiny.ir/mirror-map/backend/rabbitmq"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/exp/maps"
)

type TakeQuizService struct {
	TakeQuizColl      *mongo.Collection
	QuizParamsService *QuizParamsService
	ResultService     *ResultService
	PDFService        *PDFService
	Channel           *amqp.Channel
	EmailQueue        *amqp.Queue
	ArchetypeStubs    *stub.ArchetypeStubs
}

type GetTakeQuizOptions struct {
	WithResult bool
}

func NewTakeQuizService(db *mongo.Database, resultService *ResultService, minioService *minio.MinioService) *TakeQuizService {
	ch, err := rabbitmq.ConnectChannel(config.APP_CONFIG.RABBITMQ_URL)
	if err != nil {
		log.Fatalf("Failed to create channel: %v", err)
	}

	emailQueue, err := rabbitmq.NewQueueIfNotExists(ch, rabbitmq.QueueConfig{
		Name:       "quiz_result",
		Durable:    true,
		AutoDelete: false,
		Exclusive:  false,
		NoWait:     false,
		Args:       nil,
	})
	if err != nil {
		log.Fatalf("Failed to create queue: %v", err)
	}

	archetypeStubs := stub.NewArchetypeStubs()

	pdfService := NewPDFService(minioService)
	return &TakeQuizService{
		TakeQuizColl:   db.Collection(config.APP_CONFIG.MONGODB_TAKE_QUIZ_COLL),
		ResultService:  resultService,
		PDFService:     pdfService,
		Channel:        ch,
		EmailQueue:     emailQueue,
		ArchetypeStubs: archetypeStubs,
	}
}

func calculateIntensityMap(options models.Uint8Hash) (ArchetypeIntensityMap, error) {
	intensityMap := make(ArchetypeIntensityMap)
	for _, answers := range options {
		for positionNo, intensity := range answers {
			intensityMap[models.PositionToArchetype[positionNo]] = append(intensityMap[models.PositionToArchetype[positionNo]], intensity)
		}
	}

	return intensityMap, nil
}

func (s *TakeQuizService) GetTakeQuiz(ctx context.Context, takeQuizID primitive.ObjectID, options GetTakeQuizOptions) (*models.TakeQuizBS, error) {
	pipeline := func() mongo.Pipeline {
		if !options.WithResult {
			return mongo.Pipeline{
				bson.D{{Key: "$match", Value: bson.D{{Key: "_id", Value: takeQuizID}}}},
			}
		}
		return mongo.Pipeline{
			bson.D{{Key: "$match", Value: bson.D{{Key: "_id", Value: takeQuizID}}}},
			bson.D{
				{Key: "$lookup", Value: bson.D{
					{Key: "from", Value: config.APP_CONFIG.MONGODB_MODE_COLL},
					{Key: "localField", Value: "result.primary_mode_id"},
					{Key: "foreignField", Value: "_id"},
					{Key: "as", Value: "primary_mode"},
				},
				},
			},
			bson.D{
				{Key: "$lookup", Value: bson.D{
					{Key: "from", Value: config.APP_CONFIG.MONGODB_MODE_COLL},
					{Key: "localField", Value: "result.supporting_mode_id"},
					{Key: "foreignField", Value: "_id"},
					{Key: "as", Value: "supporting_mode"},
				},
				},
			},
			bson.D{
				{Key: "$lookup", Value: bson.D{
					{Key: "from", Value: config.APP_CONFIG.MONGODB_MODE_COLL},
					{Key: "localField", Value: "result.shadow_mode_id"},
					{Key: "foreignField", Value: "_id"},
					{Key: "as", Value: "shadow_mode"},
				},
				},
			},
			bson.D{{Key: "$unwind", Value: bson.D{{Key: "path", Value: "$primary_mode"}}}},
			bson.D{{Key: "$unwind", Value: bson.D{{Key: "path", Value: "$supporting_mode"}}}},
			bson.D{{Key: "$unwind", Value: bson.D{{Key: "path", Value: "$shadow_mode"}}}},
			bson.D{
				{Key: "$lookup", Value: bson.D{
					{Key: "from", Value: config.APP_CONFIG.MONGODB_ARCHETYPE_COLL},
					{Key: "localField", Value: "primary_mode.archetype_id"},
					{Key: "foreignField", Value: "_id"},
					{Key: "as", Value: "primary_archetype"},
				},
				},
			},
			bson.D{
				{Key: "$lookup", Value: bson.D{
					{Key: "from", Value: config.APP_CONFIG.MONGODB_ARCHETYPE_COLL},
					{Key: "localField", Value: "supporting_mode.archetype_id"},
					{Key: "foreignField", Value: "_id"},
					{Key: "as", Value: "supporting_archetype"},
				},
				},
			},
			bson.D{
				{Key: "$lookup", Value: bson.D{
					{Key: "from", Value: config.APP_CONFIG.MONGODB_ARCHETYPE_COLL},
					{Key: "localField", Value: "shadow_mode.archetype_id"},
					{Key: "foreignField", Value: "_id"},
					{Key: "as", Value: "shadow_archetype"},
				},
				},
			},
			bson.D{{Key: "$unwind", Value: bson.D{{Key: "path", Value: "$primary_archetype"}}}},
			bson.D{{Key: "$unwind", Value: bson.D{{Key: "path", Value: "$supporting_archetype"}}}},
			bson.D{{Key: "$unwind", Value: bson.D{{Key: "path", Value: "$shadow_archetype"}}}},
			bson.D{
				{Key: "$replaceRoot", Value: bson.D{
					{Key: "newRoot", Value: bson.D{
						{Key: "_id", Value: "$_id"},
						{Key: "quiz_id", Value: "$quiz_id"},
						{Key: "user_id", Value: "$user_id"},
						{Key: "options", Value: "$options"},
						{Key: "started_at", Value: "$started_at"},
						{Key: "completed_at", Value: "$completed_at"},
						{Key: "result", Value: bson.D{
							{Key: "primary_mode", Value: bson.D{
								{Key: "_id", Value: "$primary_mode._id"},
								{Key: "type", Value: "$primary_mode.type"},
								{Key: "archetype", Value: bson.D{
									{Key: "_id", Value: "$primary_archetype._id"},
									{Key: "name", Value: "$primary_archetype.name"},
									{Key: "mantra", Value: "$primary_archetype.mantra"},
								},
								},
							},
							},
							{Key: "supporting_mode", Value: bson.D{
								{Key: "_id", Value: "$supporting_mode._id"},
								{Key: "type", Value: "$supporting_mode.type"},
								{Key: "archetype", Value: bson.D{
									{Key: "_id", Value: "$supporting_archetype._id"},
									{Key: "name", Value: "$supporting_archetype.name"},
									{Key: "mantra", Value: "$supporting_archetype.mantra"},
								},
								},
							},
							},
							{Key: "shadow_mode", Value: bson.D{
								{Key: "_id", Value: "$shadow_mode._id"},
								{Key: "type", Value: "$shadow_mode.type"},
								{Key: "archetype", Value: bson.D{
									{Key: "_id", Value: "$shadow_archetype._id"},
									{Key: "name", Value: "$shadow_archetype.name"},
									{Key: "mantra", Value: "$shadow_archetype.mantra"},
								},
								},
							},
							},
							{Key: "pdf", Value: "$result.pdf"},
						},
						},
					},
					},
				},
				},
			},
		}
	}()

	cursor, err := s.TakeQuizColl.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var aggregationResult []models.TakeQuizBS

	if err := cursor.All(ctx, &aggregationResult); err != nil {
		return nil, err
	}

	return &aggregationResult[0], nil
}

func (s *TakeQuizService) CheckQuestion(ctx context.Context, input *models.AddOptionInput) (*models.TakeQuizBS, error) {

	// Find existing TakeQuiz or create a new one
	takeQuiz, err := s.GetTakeQuiz(ctx, input.TakeQuizID, GetTakeQuizOptions{
		WithResult: false,
	})
	if err != nil {
		return nil, err
	}

	answers := make(map[uint8]uint8)

	for _, answer := range input.Answers {
		answers[answer.AnswerNo] = answer.Intensity
	}

	// Add the new answer
	questionAnswer := models.Uint8Hash{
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
	takeQuiz.Options = questionAnswer
	// Check if we have 7 options to determine if the quiz should be finished
	if len(questionAnswer) >= 7 {
		// Auto-finish the quiz if all 7 questions have been answered
		finishedTakeQuiz, err := s.FinishQuiz(ctx, takeQuiz)
		if err != nil {
			return nil, err
		}

		return finishedTakeQuiz, nil
	}

	// Update the options field in the takeQuiz object to reflect the changes

	return takeQuiz, nil
}

func (s *TakeQuizService) StartQuiz(ctx context.Context, input *models.CreateTakeQuizInput) (*models.TakeQuizBS, error) {

	takeQuiz := &models.TakeQuizBS{
		UserID:    input.UserID,
		QuizID:    input.QuizID,
		StartedAt: time.Now(),
	}

	bson.Marshal(takeQuiz)

	d, err := s.TakeQuizColl.InsertOne(ctx, takeQuiz)
	if err != nil {
		return nil, err
	}

	takeQuiz.ID = d.InsertedID.(primitive.ObjectID)

	return takeQuiz, nil
}

func (s *TakeQuizService) FinishQuiz(ctx context.Context, takeQuiz *models.TakeQuizBS) (*models.TakeQuizBS, error) {

	intensityMap, err := calculateIntensityMap(takeQuiz.Options)
	if err != nil {
		return nil, err
	}

	errCh := make(chan error)

	completedAt := time.Now()
	// make results here
	//1.Go routine to make result
	modeChan, modeResultCh := s.ResultService.MakeResult(ctx, intensityMap, takeQuiz.ID, errCh)

	// 2.Go routine to make pdf
	fileCh := s.PDFService.MergePDF(ctx, takeQuiz.ID, completedAt.Unix(), modeChan, errCh)
	var result *models.ResultBS
	for {
		select {
		case err := <-errCh:
			return nil, err
		case modeResult := <-modeResultCh:
			result = modeResult
		case file := <-fileCh:
			result.PDF = file
		case <-time.After(10 * time.Second):
			return nil, fmt.Errorf("timeout")
		}
		if result.PDF != nil &&
			result.Scores != nil &&
			result.ParamsID != primitive.NilObjectID &&
			result.PrimaryMode != nil &&
			result.SupportingMode != nil &&
			result.ShadowMode != nil {
			s.updateResult(ctx, bson.M{
				"_id": takeQuiz.ID,
			}, result)
			break
		}
	}

	takeQuiz.Result = result
	takeQuiz.CompletedAt = completedAt

	return takeQuiz, nil

}

func (s *TakeQuizService) updateResult(ctx context.Context, filter bson.M, result *models.ResultBS) error {
	update := bson.M{
		"$set": bson.M{
			"result": result,
		},
	}
	_, err := s.TakeQuizColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	return nil
}

func (s *TakeQuizService) DownloadResult(ctx context.Context, takeQuizID primitive.ObjectID) (string, error) {
	takeQuiz, err := s.GetTakeQuiz(ctx, takeQuizID, GetTakeQuizOptions{
		WithResult: true,
	})
	if err != nil {
		return "", err
	}
	takeQuizURL, err := s.PDFService.minioService.GetFileURL(ctx, takeQuiz.Result.PDF.Filepath, config.APP_CONFIG.MINIO_QUIZ_RESULT_BUCKET)
	if err != nil {
		return "", err
	}
	return takeQuizURL, nil
}

func (s *TakeQuizService) EmailResult(ctx context.Context, takeQuizID primitive.ObjectID) (bool, error) {

	takeQuiz, err := s.GetTakeQuiz(ctx, takeQuizID, GetTakeQuizOptions{
		WithResult: true,
	})
	if err != nil {
		return false, err
	}

	user, err := s.ArchetypeStubs.AAAMicroStub.GetUser(ctx, &aaa_pb.GetUserInputPB{
		Id: takeQuiz.UserID.Hex(),
	})

	pdfURL := fmt.Sprintf("http://%s/%s/%s", config.APP_CONFIG.MINIO_PUBLIC_URL, config.APP_CONFIG.MINIO_QUIZ_RESULT_BUCKET, takeQuiz.Result.PDF.Filepath)
	message := fmt.Sprintf("{\"email\": \"%s\", \"pdf_url\": \"%s\"}", user.Email, pdfURL)

	err = s.Channel.PublishWithContext(ctx, "", s.EmailQueue.Name, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  "application/json",
		Body:         []byte(message),
	})

	if err != nil {
		return false, err
	}

	return true, nil
}
