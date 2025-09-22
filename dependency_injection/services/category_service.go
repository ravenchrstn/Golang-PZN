package services

import (
	"context"
	"dependency_injection/web"
)

type CategoryService interface {
	Create(ctx context.Context, req web.CategoryCreate) web.CategoryResponse
	Update(ctx context.Context, req web.CategoryUpdate) web.CategoryResponse
	Delete(ctx context.Context, categoryId int)
	FindById(ctx context.Context, categoryId int) web.CategoryResponse
	FindAll(ctx context.Context) []web.CategoryResponse
}
