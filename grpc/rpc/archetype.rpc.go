package rpc

import (
	"context"

	"github.com/visakm/archetype/convert"
	"github.com/visakm/grpc/protobuf/archetype_pb"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *archetypeMicroServer) GetArchetypes(ctx context.Context, in *archetype_pb.GetArchetypesInputPB) (*archetype_pb.AllArchetypesPB, error) {
	archetypesBS, err := s.ArchetypeService.ListArchetypes(ctx)
	if err != nil {
		return nil, err
	}

	archetypesPB := make([]*archetype_pb.ShortArchetypePB, len(archetypesBS))
	for i, archetype := range archetypesBS {
		archetypesPB[i] = &archetype_pb.ShortArchetypePB{
			Id:       archetype.ID.Hex(),
			Name:     convert.ConvertArchetypeNameBSToPB(archetype.Name),
			Mantra:   archetype.Mantra,
			Signs:    archetype.Signs,
			Planets:  archetype.Planets,
			Houses:   convert.ConvertHousesBSToPB(archetype.Houses),
			Language: archetype.Language,
		}
	}

	return &archetype_pb.AllArchetypesPB{
		Archetypes: archetypesPB,
	}, nil
}

func (s *archetypeMicroServer) GetArchetype(ctx context.Context, in *archetype_pb.GetArchetypeInputPB) (*archetype_pb.ArchetypePB, error) {

	objectID, err := primitive.ObjectIDFromHex(in.GetId())
	if err != nil {
		return nil, err
	}
	archetypeBS, err := s.ArchetypeService.GetArchetypeByID(ctx, objectID)
	if err != nil {
		return nil, err
	}

	archetypePB := &archetype_pb.ArchetypePB{
		Id:                 archetypeBS.ID.Hex(),
		Name:               convert.ConvertArchetypeNameBSToPB(archetypeBS.Name),
		Mantra:             archetypeBS.Mantra,
		Signs:              archetypeBS.Signs,
		Planets:            archetypeBS.Planets,
		Houses:             convert.ConvertHousesBSToPB(archetypeBS.Houses),
		Language:           archetypeBS.Language,
		Title:              archetypeBS.Title,
		Function:           archetypeBS.Function,
		CoreSymbol:         archetypeBS.CoreSymbol,
		PsychicGift:        archetypeBS.PsychicGift,
		Shadow:             archetypeBS.Shadow,
		Theme:              archetypeBS.Theme,
		MainDescription:    archetypeBS.MainDescription,
		InnerQuestions:     archetypeBS.InnerQuestions,
		SymbolicSuggestion: archetypeBS.SymbolicSuggestion,
		Position:           uint32(archetypeBS.Position),
		CreatedAt:          timestamppb.New(archetypeBS.CreatedAt),
		UpdatedAt:          timestamppb.New(archetypeBS.UpdatedAt),
	}

	return archetypePB, nil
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
