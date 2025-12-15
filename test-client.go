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
		log.Fatalf("连接失败: %v", err)
	}
	defer conn.Close()

	// 创建客户端
	userClient := pb.NewUserServiceClient(conn)
	locationClient := pb.NewLocationServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	// 测试获取附近记忆点
	log.Println("测试获取附近记忆点...")
	nearbyResp, err := locationClient.GetNearbyMemoryPoints(ctx, &pb.GetNearbyMemoryPointsRequest{
		Latitude:  39.9042,
		Longitude: 116.4074,
		Radius:    1000,
		Page:      1,
		PageSize:  10,
	})
	if err != nil {
		log.Printf("获取附近记忆点失败: %v", err)
	} else {
		log.Printf("获取附近记忆点成功: %+v", nearbyResp.Common)
	}

	// 测试微信登录（需要有效的 code）
	log.Println("测试微信登录...")
	loginResp, err := userClient.WechatLogin(ctx, &pb.WechatLoginRequest{
		Code: "test_code", // 这里使用测试代码，实际使用时需要真实的微信授权码
	})
	if err != nil {
		log.Printf("微信登录失败: %v", err)
	} else {
		log.Printf("微信登录响应: %+v", loginResp.Common)
	}

	log.Println("客户端测试完成")
}