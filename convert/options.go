package convert

import (
	"github.com/visakm/archetype/models"
	"github.com/visakm/grpc/protobuf/archetype_pb"
)

func ConvertOptionsBSToPB(options models.Uint8Hash) map[uint32]*archetype_pb.OptionPB {
	optionsPB := make(map[uint32]*archetype_pb.OptionPB)
	for key, value := range options {
		optionMap := make(map[uint32]uint32)
		for answerNo, intensity := range value {
			optionMap[uint32(answerNo)] = uint32(intensity)
		}
		optionsPB[uint32(key)] = &archetype_pb.OptionPB{
			Option: optionMap,
		}
	}
	return optionsPB
}
