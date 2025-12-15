package main

import (
	"context"
	"log"
	"time"
	pb "timespacecapsule/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// 连接到 gRPC 服务器
	conn, err := grpc.Dial("localhost:8080", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// 创建客户端
	userClient := pb.NewUserServiceClient(conn)
	locationClient := pb.NewLocationServiceClient(conn)
	memoryClient := pb.NewMemoryServiceClient(conn)
	commentClient := pb.NewCommentServiceClient(conn)
	geoClient := pb.NewGeoServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 示例：微信登录
	log.Println("=== 测试微信登录 ===")
	loginResp, err := userClient.Login(ctx, &pb.LoginRequest{
		Code: "test_wechat_code",
	})
	if err != nil {
		log.Printf("Login failed: %v", err)
	} else {
		log.Printf("Login response: %+v", loginResp)
	}

	// 示例：获取附近地点
	log.Println("\n=== 测试获取附近地点 ===")
	nearbyResp, err := locationClient.GetNearbyLocations(ctx, &pb.GetNearbyLocationsRequest{
		Latitude:  39.9042,
		Longitude: 116.4074,
		Radius:    5000,
	})
	if err != nil {
		log.Printf("GetNearbyLocations failed: %v", err)
	} else {
		log.Printf("Nearby locations: %+v", nearbyResp)
	}

	// 示例：逆地理编码
	log.Println("\n=== 测试逆地理编码 ===")
	geoResp, err := geoClient.ReverseGeocode(ctx, &pb.ReverseGeocodeRequest{
		Latitude:  39.9042,
		Longitude: 116.4074,
	})
	if err != nil {
		log.Printf("ReverseGeocode failed: %v", err)
	} else {
		log.Printf("Geocode result: %+v", geoResp)
	}

	// 示例：位置验证
	log.Println("\n=== 测试位置验证 ===")
	verifyResp, err := geoClient.VerifyLocation(ctx, &pb.VerifyLocationRequest{
		Latitude:  39.9042,
		Longitude: 116.4074,
		TargetLat: 39.9040,
		TargetLng: 116.4070,
	})
	if err != nil {
		log.Printf("VerifyLocation failed: %v", err)
	} else {
		log.Printf("Location verification: %+v", verifyResp)
	}

	// 如果有有效的 token，可以测试需要认证的接口
	if loginResp != nil && loginResp.Common.Code == 0 {
		token := loginResp.Token

		// 示例：获取用户信息
		log.Println("\n=== 测试获取用户信息 ===")
		userInfoResp, err := userClient.GetUserInfo(ctx, &pb.GetUserInfoRequest{
			Token: token,
		})
		if err != nil {
			log.Printf("GetUserInfo failed: %v", err)
		} else {
			log.Printf("User info: %+v", userInfoResp)
		}

		// 示例：获取用户统计
		log.Println("\n=== 测试获取用户统计 ===")
		statsResp, err := userClient.GetUserStats(ctx, &pb.GetUserStatsRequest{
			Token: token,
		})
		if err != nil {
			log.Printf("GetUserStats failed: %v", err)
		} else {
			log.Printf("User stats: %+v", statsResp)
		}

		// 示例：发布记忆
		log.Println("\n=== 测试发布记忆 ===")
		publishResp, err := memoryClient.PublishMemory(ctx, &pb.PublishMemoryRequest{
			Token:           token,
			ImageUrl:        "https://example.com/image.jpg",
			Thumbnail:       "https://example.com/thumb.jpg",
			Description:     "这是一个测试记忆",
			Latitude:        39.9042,
			Longitude:       116.4074,
			LocationName:    "天安门广场",
			LocationAddress: "北京市东城区天安门广场",
			PrivacyLevel:    "public",
		})
		if err != nil {
			log.Printf("PublishMemory failed: %v", err)
		} else {
			log.Printf("Publish memory: %+v", publishResp)
		}
	}

	log.Println("\n=== 测试完成 ===")
}