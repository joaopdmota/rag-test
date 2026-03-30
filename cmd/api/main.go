package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joaopdmota/rag-test/internal/application/usecase"
	"github.com/joaopdmota/rag-test/internal/infrastructure/drive"
	"github.com/joaopdmota/rag-test/internal/infrastructure/llm"
	"github.com/joaopdmota/rag-test/internal/infrastructure/persistence/postgres"
	delivery "github.com/joaopdmota/rag-test/internal/interfaces/http"
)

func main() {
	ctx := context.Background()

	// 1. Database Setup
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/rag_db?sslmode=disable"
	}
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 2. Infrastracture Setup
	vectorStore := postgres.NewVectorStore(db)
	
	driveCredentials := os.Getenv("GOOGLE_DRIVE_CREDENTIALS")
	driveClient, err := drive.NewDriveClient(ctx, driveCredentials)
	if err != nil {
		log.Printf("Warning: Google Drive client not initialized: %v", err)
	}

	openaiKey := os.Getenv("OPENAI_API_KEY")
	if openaiKey == "" {
		log.Println("Warning: OPENAI_API_KEY not set")
	}
	openaiClient := llm.NewOpenAIClient(openaiKey, "text-embedding-3-small", "gpt-4o-mini")

	// 3. Use Case Setup
	indexUC := usecase.NewIndexDocumentsUseCase(driveClient, openaiClient, vectorStore)
	askUC := usecase.NewAskQuestionUseCase(openaiClient, vectorStore, openaiClient)
	listUC := usecase.NewListDocumentsUseCase(driveClient)

	// 4. Interface Setup
	handler := delivery.NewHandler(indexUC, askUC, listUC)

	http.HandleFunc("/index", handler.Index)
	http.HandleFunc("/ask", handler.Ask)
	http.HandleFunc("/documents", handler.ListDocuments)


	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server listening on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
