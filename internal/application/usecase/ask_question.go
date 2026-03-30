package usecase

import (
	"context"
	"fmt"
	"github.com/joaopdmota/rag-test/internal/domain"
)

type AskQuestionUseCase struct {
	embedder   domain.Embedder
	repository domain.ChunkRepository
	llm        domain.ChatModel
}

func NewAskQuestionUseCase(
	embedder domain.Embedder,
	repository domain.ChunkRepository,
	llm domain.ChatModel,
) *AskQuestionUseCase {
	return &AskQuestionUseCase{
		embedder:   embedder,
		repository: repository,
		llm:        llm,
	}
}

func (uc *AskQuestionUseCase) Execute(ctx context.Context, question string) (*domain.Answer, error) {
	// 0. Check if we have any data
	count, err := uc.repository.Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to check knowledge base: %w", err)
	}
	if count == 0 {
		return &domain.Answer{
			Text: "Ops! Eu ainda não tenho conhecimento sobre esse assunto. Por favor, indexe alguns documentos primeiro usando o comando 'make index-cli'.",
		}, nil
	}

	// 1. Generate embedding for the question

	qEmbedding, err := uc.embedder.GenerateEmbedding(ctx, question)
	if err != nil {
		return nil, fmt.Errorf("failed to generate question embedding: %w", err)
	}

	// 2. Search for similar chunks
	chunks, err := uc.repository.Search(ctx, qEmbedding, 5) // Top 5
	if err != nil {
		return nil, fmt.Errorf("failed to search relevant chunks: %w", err)
	}

	if len(chunks) == 0 {
		return &domain.Answer{
			Text: "Desculpe, não encontrei informações suficientes nos meus documentos para responder essa pergunta.",
		}, nil
	}

	// 3. Construct prompt
	contextText := ""
	var sources []domain.SourceReference
	for _, chunk := range chunks {
		contextText += fmt.Sprintf("\n---\n%s\n", chunk.Content)
		sources = append(sources, domain.SourceReference{
			DocumentName: "Document", // Ideally we'd have the document name here or in metadata
			ChunkIndex:   chunk.ChunkIndex,
		})
	}

	prompt := fmt.Sprintf(`Você é um especialista em Copas do Mundo e na Seleção Brasileira.
Responda a pergunta do usuário baseando-se APENAS no contexto fornecido abaixo.
Se a resposta não estiver no contexto, diga que não sabe.

Contexto:
%s

Pergunta: %s

Resposta:`, contextText, question)

	// 4. Generate answer
	answerText, err := uc.llm.GenerateResponse(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to generate answer: %w", err)
	}

	return &domain.Answer{
		Text:    answerText,
		Sources: sources,
	}, nil
}
