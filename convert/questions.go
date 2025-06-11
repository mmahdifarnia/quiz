package convert

import (
	"github.com/visakm/archetype/models"
	"github.com/visakm/grpc/protobuf/archetype_pb"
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
