package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sage-ai-v2/internal/api"
	"sage-ai-v2/internal/knowledge"
	"sage-ai-v2/internal/llm"
	"sage-ai-v2/internal/orchestrator"
	"sage-ai-v2/pkg/logger"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Parse command-line flags
	port := flag.Int("port", 8080, "API server port")
	pythonServiceURL := flag.String("python-url", "http://localhost:8000", "Python LLM service URL")
	dbPath := flag.String("db", "./data/sageai.db", "SQLite database path")
	flag.Parse()

	// Create data directories if they don't exist
	dataDir := filepath.Join("data")
	uploadDir := filepath.Join(dataDir, "uploads")
	trainingDir := filepath.Join(dataDir, "training")
	knowledgeDir := filepath.Join(dataDir, "knowledge")

	for _, dir := range []string{uploadDir, trainingDir, knowledgeDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			logger.ErrorLogger.Fatalf("Failed to create directory %s: %v", dir, err)
		}
	}

	// Initialize database
	db, err := sql.Open("sqlite3", *dbPath)
	if err != nil {
		logger.ErrorLogger.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Initialize components
	bridge := llm.CreateBridge(*pythonServiceURL)

	// Initialize in-memory vector database with persistence
	persistPath := filepath.Join(knowledgeDir, "vector_store.json")
	vectorDB, err := knowledge.CreateMemoryVectorDB(persistPath)
	if err != nil {
		logger.ErrorLogger.Fatalf("Failed to create vector database: %v", err)
	}
	defer vectorDB.Close()

	// Initialize knowledge manager
	knowledgeManager := knowledge.CreateKnowledgeManager(vectorDB, trainingDir)

	// Initialize orchestrator with knowledge manager
	orch := orchestrator.CreateOrchestrator(bridge, knowledgeManager)

	// Set up routes with db and orchestrator
	handler := api.SetupRoutes(db, orch)

	// Configure server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", *port),
		Handler:      handler,
		ReadTimeout:  120 * time.Second,
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in a goroutine
	logger.InfoLogger.Printf("Starting server on port %d", *port)
	go func() {
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			logger.ErrorLogger.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Handle graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.InfoLogger.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.ErrorLogger.Fatalf("Server shutdown failed: %v", err)
	}

	logger.InfoLogger.Println("Server shutdown complete")
}
