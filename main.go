package main

import (
	"log"
	"net"
	"os"

	"github.com/joho/godotenv"
	"github.com/visakm/archetype/grpc/rpc"
	"github.com/visakm/grpc/protobuf/archetype_pb"
	grpcServer "github.com/visakm/grpc/server"
	mongoClient "github.com/visakm/mql"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func init() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading archetype .env file")
	}
}

func main() {

	client := mongoClient.Connect()

	lisCh := make(chan net.Listener)
	srvCh := make(chan *grpc.Server)

	serverAddr := os.Getenv("ARCHETYPE_GRPC_SERVER_ADDR")

	go grpcServer.Serve(serverAddr, lisCh, srvCh)

	lis := <-lisCh
	srv := <-srvCh

	archetype_pb.RegisterArchetypeMicroServer(srv, rpc.NewArchetypeMicroServer(client))

	reflection.Register(srv)

	// Start gRPC server with Fiber app listener
	srv.Serve(lis)
}
