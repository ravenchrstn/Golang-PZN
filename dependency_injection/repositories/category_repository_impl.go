package repositories

import (
	"context"
	"database/sql"
	"dependency_injection/helper"
	"dependency_injection/model/domain"
	"errors"
)

type CategoryRepositoryImpl struct {
	// db
}

func NewCategoryRepository() CategoryRepository {
	return &CategoryRepositoryImpl{}
}

func (repository *CategoryRepositoryImpl) Create(ctx context.Context, tx *sql.Tx, category domain.Category) *domain.Category {
	sql := "insert into category(name) values (?)"
	res, err := tx.ExecContext(ctx, sql, category.Name)
	helper.PanicError(err)

	id, err := res.LastInsertId()
	helper.PanicError(err)

	category.Id = int(id)
	return &category
}

func (repository *CategoryRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, category domain.Category) *domain.Category {
	sql := "update category set name=? where id=?"
	_, err := tx.ExecContext(ctx, sql, category.Name, category.Id)
	helper.PanicError(err)

	return &category
}

func (repository *CategoryRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, category domain.Category) {
	sql := "delete from category where id=?"
	_, err := tx.ExecContext(ctx, sql, category.Id)
	helper.PanicError(err)
}

func (repository *CategoryRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, categoryId int) (*domain.Category, error) {
	sql := "select id, name from category where id=?"
	row, err := tx.QueryContext(ctx, sql, categoryId)
	helper.PanicError(err)
	defer row.Close()

	category := &domain.Category{}
	if row.Next() {
		err := row.Scan(&category.Id, &category.Name)
		helper.PanicError(err)
		return category, nil
	}
	return nil, errors.New("category is not found")
}

func (repository *CategoryRepositoryImpl) FindAll(ctx context.Context, tx *sql.Tx) []domain.Category {
	sql := "select id, name from category"
	rows, err := tx.QueryContext(ctx, sql)
	helper.PanicError(err)
	defer rows.Close()

	var categories []domain.Category
	for rows.Next() {
		category := domain.Category{}
		err := rows.Scan(&category.Id, &category.Name)
		helper.PanicError(err)
		categories = append(categories, category)
	}

	return categories

}
