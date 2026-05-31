package http

import (
	"clean-http-server/internal/model"
	"clean-http-server/internal/service"
	"encoding/json"
	"net/http"
)

type IDBTestHandler interface {
	HandleDBTest(w http.ResponseWriter, r *http.Request)
}

type DBTestHandler struct {
	dbService service.IDBService
}

func NewDBTestHandler(dbService service.IDBService) *DBTestHandler {
	return &DBTestHandler{
		dbService: dbService,
	}
}

func (h *DBTestHandler) HandleDBTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Method not allowed",
		})
		return
	}

	var req model.DBTestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	if req.Content == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Content is required",
		})
		return
	}

	err := h.dbService.SaveTestContent(r.Context(), req.Content)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	response := model.DBTestResponse{
		Message: "Content saved successfully",
		Content: req.Content,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
