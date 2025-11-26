package main

import (
	"fmt"
	"log"

	"anti_agent/config"
	"anti_agent/internal/api"
	"anti_agent/internal/core/services"
	"anti_agent/internal/infrastructure/llm"
	"anti_agent/internal/infrastructure/parser"
	"anti_agent/internal/infrastructure/vector"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Load Config
	cfg, err := config.LoadConfig("config/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Initialize Infrastructure
	pdfParser := parser.NewPDFParser()
	
	llmClient, err := llm.NewOpenAIClient(cfg)
	if err != nil {
		log.Fatalf("Failed to init LLM client: %v", err)
	}

	qdrantStore, err := vector.NewQdrantStore(cfg)
	if err != nil {
		log.Fatalf("Failed to init Qdrant client: %v", err)
	}
	// Ensure collection exists (best effort for MVP)
	// qdrantStore.EnsureCollection(context.Background()) 

	// 3. Initialize Service
	tenderService := services.NewTenderService(pdfParser, llmClient, qdrantStore)

	// 4. Initialize API
	handler := api.NewHandler(tenderService)
	r := gin.Default()

	r.POST("/api/tender/upload", handler.UploadTender)
	r.POST("/api/assets", handler.AddCompanyAsset)

	// 5. Run
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Starting server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
