package repository

import (
	"context"
	"fmt"
	"mysql"
	"mysql/entity"
	"testing"
)

func TestCommentInsert(t *testing.T) {
	commentRepository := NewCommentRepository(mysql.GetConn())

	ctx := context.Background()
	comment := entity.Comment{
		Email:   "repository@test.com",
		Comment: "Test Repository",
	}

	res, err := commentRepository.Insert(ctx, comment)
	if err != nil {
		panic(err)
	}

	fmt.Println(res)
}

func TestCommentFindAll(t *testing.T) {
	commentRepository := NewCommentRepository(mysql.GetConn())
	ctx := context.Background()

	res, err := commentRepository.FindAll(ctx)
	if err != nil {
		panic(err)
	}

	fmt.Println(res)
}

func TestCommentFindById(t *testing.T) {
	commentRepository := NewCommentRepository(mysql.GetConn())
	ctx := context.Background()

	var id int32 = 4

	res, err := commentRepository.FindById(ctx, id)
	if err != nil {
		panic(err)
	}

	fmt.Println(res)
}
