package service

import (
	"context"
	"fmt"
)

type IDBService interface {
	SaveTestContent(ctx context.Context, content string) error
}

type IDBRepository interface {
	SaveTestContent(ctx context.Context, content string) error
}

type DBService struct {
	repo IDBRepository
}

func NewDBService(repo IDBRepository) *DBService {
	return &DBService{
		repo: repo,
	}
}

func (s *DBService) SaveTestContent(ctx context.Context, content string) error {
	if content == "" {
		return fmt.Errorf("content cannot be empty")
	}

	err := s.repo.SaveTestContent(ctx, content)
	if err != nil {
		return fmt.Errorf("failed to save content: %w", err)
	}

	return nil
}
