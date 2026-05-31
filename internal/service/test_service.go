package service

import (
	"clean-http-server/internal/model"
	"clean-http-server/internal/repository"
)

type ITestService interface {
	GetTestMessage() *model.Response
}

type TestService struct {
	repo repository.ITestRepository
}

func NewTestService(repo repository.ITestRepository) *TestService {
	return &TestService{
		repo: repo,
	}
}

func (s *TestService) GetTestMessage() *model.Response {
	return s.repo.GetMessage()
}
