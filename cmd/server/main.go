package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"timespacecapsule/internal/config"
	"timespacecapsule/server"
)

func main() {
	// 加载配置
	cfg := config.LoadConfig()

	// 初始化数据库
	db, err := config.InitDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 创建服务器
	srv := server.NewServer(cfg, db)

	// 处理优雅关闭
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c
		log.Println("Shutting down server...")
		srv.Stop()
		os.Exit(0)
	}()

	// 启动服务器
	log.Println("Starting gRPC server...")
	if err := srv.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}