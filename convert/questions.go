package convert

import (
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/models"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
)

func ConvertQuestionsBSToPB(questions []*models.QuestionBS) []*archetype_pb.QuestionPB {
	questionsPB := make([]*archetype_pb.QuestionPB, len(questions))
	for i, question := range questions {
		answersPB := make([]*archetype_pb.AnswerPB, len(question.Answers))
		for j, answer := range question.Answers {
			answersPB[j] = &archetype_pb.AnswerPB{
				Number: uint32(answer.Number),
				Text:   answer.Text,
			}
		}
		questionsPB[i] = &archetype_pb.QuestionPB{
			Number:  uint32(question.Number),
			Title:   question.Title,
			Text:    question.Text,
			Answers: answersPB,
		}
	}
	return questionsPB
}
