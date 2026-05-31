package model

type DBTestRequest struct {
	Content string `json:"content"`
}

type DBTestResponse struct {
	Message string `json:"message"`
	Content string `json:"content"`
}
