package main

import (
	"context"
	"fmt"
	"github.com/google/generative-ai-go/genai"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"interactive-story/internal/app"
	"interactive-story/internal/handler"
	"interactive-story/internal/repository"
	"interactive-story/internal/router"
	"interactive-story/internal/service"
	"interactive-story/pkg/imageclient"
	"interactive-story/pkg/llmclient"
)

func main() {
	cfg := app.LoadConfig()

	// Connect to MySQL
	db, err := app.NewMySQL(cfg.DBDSN)
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}
	defer db.Close()
	log.Println("Connected to MySQL")

	// Connect to Redis
	rdb := app.NewRedis(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisMaxOpenConn, cfg.RedisMaxIdleConn)
	ctx := context.Background()
	if err := app.PingRedis(ctx, rdb); err != nil {
		log.Printf("Warning: Redis not available: %v", err)
	} else {
		log.Println("Connected to Redis")
	}
	_ = rdb

	// Repositories
	storyRepo := repository.NewStoryRepository(db)
	nodeRepo := repository.NewNodeRepository(db)
	choiceRepo := repository.NewChoiceRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	generationRepo := repository.NewGenerationRepository(db)
	userRepo := repository.NewUserRepository(db)
	ctxRepo := repository.NewContextRepository(db)
	eventRepo := repository.NewDynamicEventRepository(db)
	historyRepo := repository.NewHistoryLogRepository(db)

	// AI clients
	llmClient, err := llmclient.NewLLMClient(cfg.LLMProvider, cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel)
	if err != nil {
		log.Fatalf("Failed to create LLM client: %v", err)
	}
	log.Printf("LLM client initialized: provider=%s, model=%s", cfg.LLMProvider, cfg.LLMModel)
	imgClient := imageclient.NewOpenAIClient(cfg.ImageBaseURL, cfg.ImageAPIKey, cfg.ImageModel)

	// Services
	storySvc := service.NewStoryService(storyRepo, nodeRepo, choiceRepo)
	playSvc := service.NewPlayService(storyRepo, nodeRepo, choiceRepo, sessionRepo)
	genSvc := service.NewGenerationService(storyRepo, nodeRepo, choiceRepo, generationRepo, llmClient, imgClient)
	comicSvc := service.NewComicService(storyRepo, nodeRepo, choiceRepo, sessionRepo)
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	storyEngineSvc := service.NewStoryEngineService(storyRepo, nodeRepo, choiceRepo, ctxRepo, eventRepo, historyRepo, sessionRepo, llmClient)

	// Handlers
	storyHandler := handler.NewStoryHandler(storySvc, storyEngineSvc)
	playHandler := handler.NewPlayHandler(playSvc)
	genHandler := handler.NewGenerationHandler(genSvc)
	comicHandler := handler.NewComicHandler(comicSvc)
	authHandler := handler.NewAuthHandler(authSvc)

	// Router
	r := router.NewEngine(authSvc, storyHandler, playHandler, genHandler, comicHandler, authHandler)

	// Start server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	fmt.Println("Server exited")
}

func printResponse(resp *genai.GenerateContentResponse) {
	for _, cand := range resp.Candidates {
		if cand.Content != nil {
			for _, part := range cand.Content.Parts {
				fmt.Println(part)
			}
		}
	}
	fmt.Println("---")
}
