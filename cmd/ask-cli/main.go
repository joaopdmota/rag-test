package main

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"time"


	"github.com/joaopdmota/rag-test/internal/application/usecase"
	"github.com/joaopdmota/rag-test/internal/infrastructure/llm"
	"github.com/joaopdmota/rag-test/internal/infrastructure/persistence/postgres"
	_ "github.com/lib/pq"
)

func main() {
	ctx := context.Background()
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("======================================")
	fmt.Println("🤖 Chat RAG: Brasil nas Copas")
	fmt.Println("======================================")

	// 1. Database Setup
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/rag_db?sslmode=disable"
	}
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Erro ao conectar no banco:", err)
	}
	defer db.Close()

	// 2. Infrastracture Setup
	vectorStore := postgres.NewVectorStore(db)
	
	openaiKey := os.Getenv("OPENAI_API_KEY")
	if openaiKey == "" {
		log.Fatal("Erro: OPENAI_API_KEY não configurada")
	}
	openaiClient := llm.NewOpenAIClient(openaiKey, "text-embedding-3-small", "gpt-4o-mini")

	// 3. Use Case Setup
	askUC := usecase.NewAskQuestionUseCase(openaiClient, vectorStore, openaiClient)

	fmt.Println("Conectado! Digite sua pergunta sobre a Seleção Brasileira (ou 'sair' para encerrar):")

	for {
		fmt.Print("\n❓ Pergunta: ")
		question, _ := reader.ReadString('\n')
		question = strings.TrimSpace(question)

		if question == "sair" || question == "exit" || question == "quit" {
			fmt.Println("\nAté a próxima! 👋")
			break
		}

		if question == "" {
			continue
		}

		fmt.Print("⏳ Pensando")
		stop := make(chan bool)
		go func() {
			for {
				select {
				case <-stop:
					return
				case <-time.After(time.Second):
					fmt.Print(".")
				}
			}
		}()
		
		answer, err := askUC.Execute(ctx, question)
		stop <- true
		fmt.Println() // New line after dots

		if err != nil {
			fmt.Printf("❌ Erro: %v\n", err)
			continue
		}


		fmt.Printf("\n✨ Resposta: %s\n", answer.Text)
		
		if len(answer.Sources) > 0 {
			fmt.Println("\n📚 Fontes:")
			uniqueSources := make(map[string]bool)
			for _, src := range answer.Sources {
				if !uniqueSources[src.DocumentName] {
					fmt.Printf("   - %s\n", src.DocumentName)
					uniqueSources[src.DocumentName] = true
				}
			}
		}
		fmt.Println("\n--------------------------------------")
	}
}
