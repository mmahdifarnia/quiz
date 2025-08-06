package stub

import (
	"github.com/visakm/archetype/config"
	grpcClient "github.com/visakm/grpc/client"
	"github.com/visakm/grpc/protobuf/aaa_pb"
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
