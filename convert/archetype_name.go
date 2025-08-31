package convert

import (
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/models"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
)

func ConvertArchetypeNameBSToPB(name models.ArchetypeNameBS) archetype_pb.ArchetypeNamePB {
	switch name {
	case models.Mirror:
		return archetype_pb.ArchetypeNamePB_MIRROR
	case models.Map:
		return archetype_pb.ArchetypeNamePB_MAP
	case models.Collectivephile:
		return archetype_pb.ArchetypeNamePB_COLLECTIVEPHILE
	case models.LimitialSwimmer:
		return archetype_pb.ArchetypeNamePB_LIMINAL_SWIMMER
	case models.SymbolicArchitect:
		return archetype_pb.ArchetypeNamePB_SYMBOLIC_ARCHITECT
	case models.EchoWeaver:
		return archetype_pb.ArchetypeNamePB_ECHO_WEAVER
	case models.SignalSplitter:
		return archetype_pb.ArchetypeNamePB_SIGNAL_SPLITTER
	}
	return archetype_pb.ArchetypeNamePB_UNDEFINED
}
