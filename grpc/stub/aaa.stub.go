package stub

import (
	"gitlab.testiny.ir/mirror-map/backend/archetype_ms/config"
	grpcClient "gitlab.testiny.ir/mirror-map/backend/grpc/client"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/aaa_pb"
)

type ArchetypeStubs struct {
	AAAMicroStub aaa_pb.AAAMicroClient
}

func NewArchetypeStubs() *ArchetypeStubs {
	AAAMicroStub := aaa_pb.NewAAAMicroClient(grpcClient.Connect(config.APP_CONFIG.GRPC_AAA_SERVER_ADDR))
	return &ArchetypeStubs{
		AAAMicroStub: AAAMicroStub,
	}
}
