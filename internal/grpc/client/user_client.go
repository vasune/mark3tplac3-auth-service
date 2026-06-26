package grpcclient

import (
	"github.com/vasune/mark3tplac3-shared/pb/userpb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewGRPCUserClient(host, port string) (userpb.UserServiceClient, error) {
	conn, err := grpc.NewClient(host+":"+port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return userpb.NewUserServiceClient(conn), err
}
