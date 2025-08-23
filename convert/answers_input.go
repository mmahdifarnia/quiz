package convert

import (
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/models"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
)

func ConvertAnswersPBToBS(answers []*archetype_pb.AnswerInputPB) []*models.OptionInput {
	optionsBS := make([]*models.OptionInput, len(answers))
	for i, answer := range answers {
		optionsBS[i] = &models.OptionInput{
			AnswerNo:  uint8(answer.GetAnswerNo()),
			Intensity: uint8(answer.GetIntensity()),
		}
	}
	return optionsBS
}
