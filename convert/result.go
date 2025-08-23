package convert

import (
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/models"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func convertModeBSToPB(mode *models.ModeBS, modeType archetype_pb.ModeTypePB, modesChan chan<- *archetype_pb.ModePB) {
	if mode == nil {
		return
	}

	var modeTypePB archetype_pb.ModeTypePB

	switch mode.Type {
	case models.ModeTypePrimary:
		modeTypePB = archetype_pb.ModeTypePB_MODE_TYPE_PRIMARY
	case models.ModeTypeSupporting:
		modeTypePB = archetype_pb.ModeTypePB_MODE_TYPE_SUPPORTING
	case models.ModeTypeShadow:
		modeTypePB = archetype_pb.ModeTypePB_MODE_TYPE_SHADOW
	default:
		modeTypePB = modeType // Use the passed modeType as fallback
	}

	modePB := &archetype_pb.ModePB{
		Id: mode.ID.Hex(),
		Archetype: &archetype_pb.ShortArchetypePB{
			Id:       mode.Archetype.ID.Hex(),
			Name:     ConvertArchetypeNameBSToPB(mode.Archetype.Name),
			Mantra:   mode.Archetype.Mantra,
			Signs:    mode.Archetype.Signs,
			Planets:  mode.Archetype.Planets,
			Houses:   ConvertHousesBSToPB(mode.Archetype.Houses),
			Language: mode.Archetype.Language,
		},
		Type:         modeTypePB,
		Description:  mode.Description,
		SymbolicTask: mode.SymbolicTask,
		Astrology:    mode.Astrology,
		CreatedAt:    timestamppb.New(mode.CreatedAt),
		UpdatedAt:    timestamppb.New(mode.UpdatedAt),
	}

	modesChan <- modePB
}

func ConvertResultBSToPB(result *models.ResultBS) *archetype_pb.ResultPB {
	modesChan := make(chan *archetype_pb.ModePB, 3)

	modesBS := make(map[archetype_pb.ModeTypePB]*models.ModeBS)

	modesBS[archetype_pb.ModeTypePB_MODE_TYPE_PRIMARY] = result.PrimaryMode
	modesBS[archetype_pb.ModeTypePB_MODE_TYPE_SUPPORTING] = result.SupportingMode
	modesBS[archetype_pb.ModeTypePB_MODE_TYPE_SHADOW] = result.ShadowMode

	for modeType, modeBS := range modesBS {
		go convertModeBSToPB(modeBS, modeType, modesChan)
	}

	modesPB := make(map[archetype_pb.ModeTypePB]*archetype_pb.ModePB)

	// Count non-nil modes
	expectedModes := 0
	for _, modeBS := range modesBS {
		if modeBS != nil {
			expectedModes++
		}
	}

	for len(modesPB) < expectedModes {
		modePB := <-modesChan
		modesPB[modePB.Type] = modePB
	}

	return &archetype_pb.ResultPB{
		PrimaryMode:    modesPB[archetype_pb.ModeTypePB_MODE_TYPE_PRIMARY],
		SupportingMode: modesPB[archetype_pb.ModeTypePB_MODE_TYPE_SUPPORTING],
		ShadowMode:     modesPB[archetype_pb.ModeTypePB_MODE_TYPE_SHADOW],
		Pdf: &archetype_pb.FilePB{
			Filepath:  result.PDF.Filepath,
			CreatedAt: timestamppb.New(result.PDF.CreatedAt),
		},
	}
}
