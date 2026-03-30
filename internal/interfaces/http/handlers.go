package http

import (
	"encoding/json"
	"net/http"
	"github.com/joaopdmota/rag-test/internal/application/usecase"
)

type Handler struct {
	indexUC *usecase.IndexDocumentsUseCase
	askUC   *usecase.AskQuestionUseCase
	listUC  *usecase.ListDocumentsUseCase
}

func NewHandler(
	indexUC *usecase.IndexDocumentsUseCase,
	askUC *usecase.AskQuestionUseCase,
	listUC *usecase.ListDocumentsUseCase,
) *Handler {
	return &Handler{
		indexUC: indexUC,
		askUC:   askUC,
		listUC:  listUC,
	}
}


func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var body struct {
		FolderID string   `json:"folder_id"`
		FileIDs  []string `json:"file_ids"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		// If no body, defaults are empty
		body.FolderID = ""
		body.FileIDs = nil
	}

	if err := h.indexUC.Execute(r.Context(), body.FolderID, body.FileIDs); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}



	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Indexing complete"))
}

func (h *Handler) Ask(w http.ResponseWriter, r *http.Request) {
	var question string

	if r.Method == http.MethodGet {
		question = r.URL.Query().Get("q")
	} else if r.Method == http.MethodPost {
		var body struct {
			Question string `json:"question"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		question = body.Question
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if question == "" {
		http.Error(w, "Question is required (use ?q=... or JSON body)", http.StatusBadRequest)
		return
	}

	answer, err := h.askUC.Execute(r.Context(), question)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(answer)
}


func (h *Handler) ListDocuments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	folderID := r.URL.Query().Get("folder_id")

	docs, err := h.listUC.Execute(r.Context(), folderID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(docs)
}

