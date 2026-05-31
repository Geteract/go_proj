package http

import (
	"clean-http-server/internal/service"
	"encoding/json"
	"net/http"
)

type ITestHandler interface {
	HandleTest(w http.ResponseWriter, r *http.Request)
}

type TestHandler struct {
	testService service.ITestService
}

func NewTestHandler(testService service.ITestService) *TestHandler {
	return &TestHandler{
		testService: testService,
	}
}

func (h *TestHandler) HandleTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Method not allowed",
		})
		return
	}

	response := h.testService.GetTestMessage()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
