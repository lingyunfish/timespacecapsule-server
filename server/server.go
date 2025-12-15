package server

import (
	"fmt"
	"log"
	"net"
	"timespacecapsule/internal/config"
	"timespacecapsule/internal/handler"
	"timespacecapsule/internal/service"
	pb "timespacecapsule/proto"
	
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"gorm.io/gorm"
)

// Server gRPC服务器
type Server struct {
	config *config.Config
	db     *gorm.DB
	grpc   *grpc.Server
}

// NewServer 创建新的服务器
func NewServer(cfg *config.Config, db *gorm.DB) *Server {
	return &Server{
		config: cfg,
		db:     db,
	}
}

// Start 启动服务器
func (s *Server) Start() error {
	// 创建gRPC服务器
	s.grpc = grpc.NewServer()

	// 初始化服务
	authSvc := service.NewAuthService(s.config)
	userSvc := service.NewUserService(s.db, s.config, authSvc)
	locationSvc := service.NewLocationService(s.db)
	memorySvc := service.NewMemoryService(s.db, locationSvc)
	commentSvc := service.NewCommentService(s.db)
	uploadSvc := service.NewUploadService(s.config)
	geoSvc := service.NewGeoService("") // 这里需要配置地图API Key

	// 初始化处理器
	userHandler := handler.NewUserHandler(userSvc, authSvc)
	locationHandler := handler.NewLocationHandler(locationSvc, authSvc)
	memoryHandler := handler.NewMemoryHandler(memorySvc, authSvc)
	commentHandler := handler.NewCommentHandler(commentSvc, authSvc)
	uploadHandler := handler.NewUploadHandler(uploadSvc, authSvc)
	geoHandler := handler.NewGeoHandler(geoSvc)

	// 注册服务
	pb.RegisterUserServiceServer(s.grpc, userHandler)
	pb.RegisterLocationServiceServer(s.grpc, locationHandler)
	pb.RegisterMemoryServiceServer(s.grpc, memoryHandler)
	pb.RegisterCommentServiceServer(s.grpc, commentHandler)
	pb.RegisterUploadServiceServer(s.grpc, uploadHandler)
	pb.RegisterGeoServiceServer(s.grpc, geoHandler)

	// 启用反射（用于调试）
	reflection.Register(s.grpc)

	// 监听端口
	addr := fmt.Sprintf("%s:%s", s.config.Server.Host, s.config.Server.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}

	log.Printf("gRPC server listening on %s", addr)
	
	// 启动服务器
	if err := s.grpc.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve: %v", err)
	}

	return nil
}

// Stop 停止服务器
func (s *Server) Stop() {
	if s.grpc != nil {
		s.grpc.GracefulStop()
	}
}