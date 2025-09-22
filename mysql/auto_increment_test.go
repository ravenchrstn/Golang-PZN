package mysql

import (
	"context"
	"fmt"
	"testing"
)

func TestAutoIncrement(t *testing.T) {
	db := GetConn()

	ctx := context.Background()

	email := "ea@gmail.com"
	comments := "test komen"

	script := "INSERT INTO comments(email, comments) VALUES (?, ?)"
	result, err := db.ExecContext(ctx, script, email, comments)
	if err != nil {
		panic(err)
	}

	insertId, err := result.LastInsertId()
	if err != nil {
		panic(err)
	}

	fmt.Println("Success insert new comments with id", insertId)

	defer db.Close()
}
