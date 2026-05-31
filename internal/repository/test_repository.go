package repository

import (
	"clean-http-server/internal/model"
)

type ITestRepository interface {
	GetMessage() *model.Response
}

type TestRepository struct{}

func NewTestRepository() *TestRepository {
	return &TestRepository{}
}

func (r *TestRepository) GetMessage() *model.Response {
	return &model.Response{
		Message: "Hello!",
	}

}
