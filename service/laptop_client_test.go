package service_test

import (
	"context"
	"net"
	"testing"

	"github.com/Mudassir-Munir/pcbook/pb"
	"github.com/Mudassir-Munir/pcbook/sample"
	"github.com/Mudassir-Munir/pcbook/serializer"
	"github.com/Mudassir-Munir/pcbook/service"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestClientCreateLaptop(t *testing.T) {
	t.Parallel()

	laptopServer, serverAddress := startTestLaptopServer(t)
	laptopClient := newTestLaptopClient(t, serverAddress)

	laptop := sample.NewLaptop()
	expectedId := laptop.Id
	req := &pb.CreateLaptopRequest{
		Laptop: laptop,
	}

	res, err := laptopClient.CreateLaptop(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, res)
	require.Equal(t, expectedId, res.Id)

	other, err := laptopServer.Store.Find(res.Id)
	require.NoError(t, err)
	require.NotNil(t, other)

	requireSameLaptop(t, laptop, other)

}

func startTestLaptopServer(t *testing.T) (*service.LaptopServer, string) {
	laptopServer := service.NewLaptopServer(service.NewInMemoryLaptopStore())

	grpcServer := grpc.NewServer()
	pb.RegisterLaptopServiceServer(grpcServer, laptopServer)

	listner, err := net.Listen("tcp", ":0")
	require.NoError(t, err)

	go grpcServer.Serve(listner)

	return laptopServer, listner.Addr().String()
}

func newTestLaptopClient(t *testing.T, serverAddress string) pb.LaptopServiceClient {
	// conn, err := grpc.Dial(serverAddress, grpc.WithInsecure())
	// require.NoError(t, err)

	// New way to create a gRPC client connection
	conn, err := grpc.NewClient(
		serverAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()), // no TLS (testing only)
	)
	require.NoError(t, err)

	return pb.NewLaptopServiceClient(conn)
}

func requireSameLaptop(t *testing.T, laptop1 *pb.Laptop, laptop2 *pb.Laptop) {
	json1, err := serializer.ProtoBufToJson(laptop1)
	require.NoError(t, err)

	json2, err := serializer.ProtoBufToJson(laptop2)
	require.NoError(t, err)

	require.Equal(t, json1, json2)
}
