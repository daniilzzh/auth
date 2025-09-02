package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	authpb "github.com/daniilzzh/auth"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Реализация сервиса AuthService
type authServer struct {
	authpb.UnimplementedAuthServiceServer
}

// Создание пользователя
func (s *authServer) Create(ctx context.Context, req *authpb.CreateRequest) (*authpb.CreateResponse, error) {
	fmt.Printf("Create request: %+v\n", req)
	// Возвращаем "временный" id
	return &authpb.CreateResponse{Id: time.Now().Unix()}, nil
}

// Получение пользователя
func (s *authServer) Get(ctx context.Context, req *authpb.GetRequest) (*authpb.GetResponse, error) {
	fmt.Printf("Get request: %+v\n", req)
	now := timestamppb.Now()
	user := &authpb.User{
		Id: req.Id,
		User: &authpb.UserInfo{
			Name:            "John Doe",
			Email:           "john@example.com",
			Password:        "secret",
			PasswordConfirm: "secret",
			Role:            authpb.Role_USER,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	return &authpb.GetResponse{User: user}, nil
}

// Обновление пользователя
func (s *authServer) Update(ctx context.Context, req *authpb.UpdateRequest) (*emptypb.Empty, error) {
	fmt.Printf("Update request: %+v\n", req)
	return &emptypb.Empty{}, nil
}

// Удаление пользователя
func (s *authServer) Delete(ctx context.Context, req *authpb.DeleteRequest) (*emptypb.Empty, error) {
	fmt.Printf("Delete request: %+v\n", req)
	return &emptypb.Empty{}, nil
}

func main() {
	// Создаём TCP-листенер на порту 50051
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// Создаём gRPC сервер
	s := grpc.NewServer()
	authpb.RegisterAuthServiceServer(s, &authServer{})

	fmt.Println("Auth gRPC server listening on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
