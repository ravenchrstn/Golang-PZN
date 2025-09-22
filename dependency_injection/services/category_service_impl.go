package services

import (
	"context"
	"database/sql"
	"dependency_injection/errors"
	"dependency_injection/helper"
	"dependency_injection/model/domain"
	"dependency_injection/repositories"
	"dependency_injection/web"

	"github.com/go-playground/validator/v10"
)

type CategoryServiceImpl struct {
	repo     repositories.CategoryRepository
	db       *sql.DB
	validate *validator.Validate
}

func NewCategoryService(repo repositories.CategoryRepository, db *sql.DB, validate *validator.Validate) CategoryService {
	return &CategoryServiceImpl{
		repo:     repo,
		db:       db,
		validate: validate,
	}
}

func (service *CategoryServiceImpl) Create(ctx context.Context, req web.CategoryCreate) web.CategoryResponse {
	err := service.validate.Struct(req)
	helper.PanicError(err)

	tx, err := service.db.Begin()
	helper.PanicError(err)

	defer helper.CommitOrRollback(tx)

	category := &domain.Category{
		Name: req.Name,
	}

	category = service.repo.Create(ctx, tx, *category)
	return helper.ToCategoryResponse(category)
}

func (service *CategoryServiceImpl) Update(ctx context.Context, req web.CategoryUpdate) web.CategoryResponse {
	err := service.validate.Struct(req)
	helper.PanicError(err)

	tx, err := service.db.Begin()
	helper.PanicError(err)
	defer helper.CommitOrRollback(tx)

	category := &domain.Category{
		Id:   req.Id,
		Name: req.Name,
	}

	_, err = service.repo.FindById(ctx, tx, req.Id)
	if err != nil {
		panic(errors.NewNotFoundError(err.Error()))
	}

	category = service.repo.Update(ctx, tx, *category)
	return helper.ToCategoryResponse(category)
}

func (service *CategoryServiceImpl) Delete(ctx context.Context, categoryId int) {
	tx, err := service.db.Begin()
	helper.PanicError(err)

	category, err := service.repo.FindById(ctx, tx, categoryId)
	if err != nil {
		panic(errors.NewNotFoundError(err.Error()))
	}

	service.repo.Delete(ctx, tx, *category)
	defer helper.CommitOrRollback(tx)
}

func (service *CategoryServiceImpl) FindById(ctx context.Context, categoryId int) web.CategoryResponse {
	tx, err := service.db.Begin()
	helper.PanicError(err)

	defer helper.CommitOrRollback(tx)

	category, err := service.repo.FindById(ctx, tx, categoryId)
	if err != nil {
		panic(errors.NewNotFoundError(err.Error()))
	}

	return helper.ToCategoryResponse(category)
}

func (service *CategoryServiceImpl) FindAll(ctx context.Context) []web.CategoryResponse {
	tx, err := service.db.Begin()
	helper.PanicError(err)

	defer helper.CommitOrRollback(tx) // error above won't be detected

	categories := service.repo.FindAll(ctx, tx)

	return helper.ToCategoryResponses(categories)
}
