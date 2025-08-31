package rpc

import (
	"context"

	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/convert"
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/models"
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/services"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *archetypeMicroServer) GetActiveQuiz(ctx context.Context, in *archetype_pb.GetActiveQuizInputPB) (*archetype_pb.QuizPB, error) {
	quizBS, err := s.QuizService.GetActiveQuiz(ctx)
	if err != nil {
		return nil, err
	}

	quizPB := &archetype_pb.QuizPB{
		Id:        quizBS.ID.Hex(),
		UserId:    quizBS.UserID.Hex(),
		Questions: convert.ConvertQuestionsBSToPB(quizBS.Questions),
		Active:    quizBS.Active,
		Version:   quizBS.Version,
		CreatedAt: timestamppb.New(quizBS.CreatedAt),
		UpdatedAt: timestamppb.New(quizBS.UpdatedAt),
	}

	return quizPB, nil
}

func (s *archetypeMicroServer) GetTakeQuiz(ctx context.Context, in *archetype_pb.GetTakeQuizInputPB) (*archetype_pb.TakeQuizPB, error) {

	takeQuizID, err := primitive.ObjectIDFromHex(in.GetId())
	if err != nil {
		return nil, err
	}

	takeQuizBS, err := s.QuizService.TakeQuizService.GetTakeQuiz(ctx, takeQuizID, services.GetTakeQuizOptions{
		WithResult: in.GetWithResult(),
	})

	if err != nil {
		return nil, err
	}

	var resultPB *archetype_pb.ResultPB

	if takeQuizBS.Result == nil {
		resultPB = &archetype_pb.ResultPB{}
	} else {
		resultPB = convert.ConvertResultBSToPB(takeQuizBS.Result)
	}

	return &archetype_pb.TakeQuizPB{
		Id:          takeQuizBS.ID.Hex(),
		QuizId:      takeQuizBS.QuizID.Hex(),
		UserId:      takeQuizBS.UserID.Hex(),
		Options:     convert.ConvertOptionsBSToPB(takeQuizBS.Options),
		StartedAt:   timestamppb.New(takeQuizBS.StartedAt),
		CompletedAt: timestamppb.New(takeQuizBS.CompletedAt),
		Result:      resultPB,
	}, nil
}

func (s *archetypeMicroServer) CheckQuestion(ctx context.Context, in *archetype_pb.CheckQuestionInputPB) (*archetype_pb.TakeQuizPB, error) {

	takeQuizID, err := primitive.ObjectIDFromHex(in.GetTakeQuizId())
	if err != nil {
		return nil, err
	}

	TakeQuizBS, err := s.QuizService.TakeQuizService.CheckQuestion(ctx, &models.AddOptionInput{
		TakeQuizID: takeQuizID,
		QuestionNo: uint8(in.GetQuestionNo()),
		Answers:    convert.ConvertAnswersPBToBS(in.GetAnswers()),
	})

	if err != nil {
		return nil, err
	}

	var resultPB *archetype_pb.ResultPB

	if TakeQuizBS.Result == nil {
		resultPB = &archetype_pb.ResultPB{}
	} else {
		resultPB = convert.ConvertResultBSToPB(TakeQuizBS.Result)
	}

	return &archetype_pb.TakeQuizPB{
		Id:          TakeQuizBS.ID.Hex(),
		QuizId:      TakeQuizBS.QuizID.Hex(),
		UserId:      TakeQuizBS.UserID.Hex(),
		Options:     convert.ConvertOptionsBSToPB(TakeQuizBS.Options),
		StartedAt:   timestamppb.New(TakeQuizBS.StartedAt),
		CompletedAt: timestamppb.New(TakeQuizBS.CompletedAt),
		Result:      resultPB,
	}, nil
}

func (s *archetypeMicroServer) StartQuiz(ctx context.Context, in *archetype_pb.StartQuizInputPB) (*archetype_pb.TakeQuizPB, error) {

	quiz, err := s.QuizService.GetActiveQuiz(ctx)
	if err != nil {
		return nil, err
	}

	userID, err := primitive.ObjectIDFromHex(in.GetUserId())
	if err != nil {
		return nil, err
	}

	takeQuizBS, err := s.QuizService.TakeQuizService.StartQuiz(ctx, &models.CreateTakeQuizInput{
		QuizID: quiz.ID,
		UserID: userID,
	})

	if err != nil {
		return nil, err
	}

	return &archetype_pb.TakeQuizPB{
		Id:          takeQuizBS.ID.Hex(),
		QuizId:      takeQuizBS.QuizID.Hex(),
		UserId:      takeQuizBS.UserID.Hex(),
		Options:     convert.ConvertOptionsBSToPB(takeQuizBS.Options),
		StartedAt:   timestamppb.New(takeQuizBS.StartedAt),
		CompletedAt: timestamppb.New(takeQuizBS.CompletedAt),
		Result:      &archetype_pb.ResultPB{},
	}, nil
}

func (s *archetypeMicroServer) DownloadResult(ctx context.Context, in *archetype_pb.DownloadResultInputPB) (*archetype_pb.ResultURLPB, error) {
	takeQuizID, err := primitive.ObjectIDFromHex(in.GetTakeQuizId())
	if err != nil {
		return nil, err
	}
	takeQuizURL, err := s.QuizService.TakeQuizService.DownloadResult(ctx, takeQuizID)
	if err != nil {
		return nil, err
	}
	return &archetype_pb.ResultURLPB{Url: takeQuizURL}, nil
}

func (s *archetypeMicroServer) EmailResult(ctx context.Context, in *archetype_pb.EmailResultInputPB) (*archetype_pb.BooleanPB, error) {

	takeQuizID, err := primitive.ObjectIDFromHex(in.GetTakeQuizId())
	if err != nil {
		return nil, err
	}

	success, err := s.QuizService.TakeQuizService.EmailResult(ctx, takeQuizID)
	if err != nil {
		return nil, err
	}

	return &archetype_pb.BooleanPB{Success: success}, nil
}
