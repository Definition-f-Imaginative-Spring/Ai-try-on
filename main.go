package main

import (
	"log"
	"net/http"

	"BOXProject/config"
	"BOXProject/handlers"
	"BOXProject/services"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}

	aiClient, err := services.NewAIClient()
	if err != nil {
		log.Fatalf("初始化 AI 客户端失败: %v", err)
	}

	tosClient, err := services.NewTOSClient(
		cfg.TOS.Endpoint,
		cfg.TOS.Region,
		cfg.TOS.Bucket,
		cfg.TOS.AccessKey,
		cfg.TOS.SecretKey,
	)
	if err != nil {
		log.Fatalf("初始化 TOS 客户端失败: %v", err)
	}

	handler := handlers.NewHandler(aiClient, tosClient, cfg.TOS.Prefix)

	mux := http.NewServeMux()

	mux.HandleFunc("/", handler.ServeHome)
	mux.Handle("/downloads/", http.StripPrefix("/downloads/", http.FileServer(http.Dir("downloads"))))
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

	mux.HandleFunc("/api/generate-image", handler.GenerateImage)

	addr := cfg.GetServerAddr()
	log.Printf("服务已启动，前端：http://localhost%s/  接口：http://localhost%s/api/generate-image", addr, addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
