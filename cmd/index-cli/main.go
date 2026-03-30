package main

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joaopdmota/rag-test/internal/application/usecase"
	"github.com/joaopdmota/rag-test/internal/infrastructure/drive"
	"github.com/joaopdmota/rag-test/internal/infrastructure/llm"
	"github.com/joaopdmota/rag-test/internal/infrastructure/persistence/postgres"
	_ "github.com/lib/pq"
)

func main() {
	ctx := context.Background()
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("======================================")
	fmt.Println("🚀 Bem-vindo ao Indexador Inteligente!")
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
	
	driveCredentials := os.Getenv("GOOGLE_DRIVE_CREDENTIALS")
	if driveCredentials == "" {
		driveCredentials = "credentials.json"
	}
	driveClient, err := drive.NewDriveClient(ctx, driveCredentials)
	if err != nil {
		log.Fatal("Erro ao inicializar Google Drive:", err)
	}

	openaiKey := os.Getenv("OPENAI_API_KEY")
	if openaiKey == "" {
		log.Fatal("Erro: OPENAI_API_KEY não configurada")
	}
	openaiClient := llm.NewOpenAIClient(openaiKey, "text-embedding-3-small", "gpt-4o-mini")


	// 3. Use Case Setup
	indexUC := usecase.NewIndexDocumentsUseCase(driveClient, openaiClient, vectorStore)
	listUC := usecase.NewListDocumentsUseCase(driveClient)

	// 4. Interactive Flow
	fmt.Print("Digite o ID da pasta (ou deixe em branco para raiz): ")
	folderID, _ := reader.ReadString('\n')
	folderID = strings.TrimSpace(folderID)

	fmt.Println("\n🔍 Buscando arquivos disponíveis...")
	docs, err := listUC.Execute(ctx, folderID)
	if err != nil {
		log.Fatal("Erro ao buscar documentos:", err)
	}

	if len(docs) == 0 {
		fmt.Println("Nenhum arquivo encontrado.")
		return
	}

	fmt.Println("\nArquivos encontrados:")
	var files []struct{ id, name string }
	idx := 1
	for _, doc := range docs {
		if doc.MimeType == "application/vnd.google-apps.folder" {
			continue
		}
		fmt.Printf("[%d] %s (ID: %s)\n", idx, doc.Name, doc.DriveFileID)
		files = append(files, struct{ id, name string }{doc.DriveFileID, doc.Name})
		idx++
	}

	if len(files) == 0 {
		fmt.Println("Nenhum arquivo (apenas pastas) encontrado.")
		return
	}

	fmt.Print("\nEscolha os números dos arquivos para indexar (ex: 1,2) ou 'all': ")
	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(choice)

	var toIndex []string
	if choice == "all" {
		for _, f := range files {
			toIndex = append(toIndex, f.id)
		}
	} else {
		parts := strings.Split(choice, ",")
		for _, p := range parts {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err == nil && n > 0 && n <= len(files) {
				toIndex = append(toIndex, files[n-1].id)
			}
		}
	}

	if len(toIndex) == 0 {
		fmt.Println("Nenhuma escolha válida. Saindo...")
		return
	}

	fmt.Printf("\n⚙️  Indexando %d arquivo(s)...\n", len(toIndex))
	if err := indexUC.Execute(ctx, "", toIndex); err != nil {
		log.Fatal("\n❌ Erro durante a indexação:", err)
	}

	fmt.Println("\n✅ Tudo pronto! O conhecimento foi alimentado com sucesso.")
}
