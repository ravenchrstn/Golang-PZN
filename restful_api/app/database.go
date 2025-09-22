package app

import (
	"database/sql"
	"restful_api/helper"
)

func NewDB() *sql.DB {
	db, err := sql.Open("mysql", "root:@tcp(localhost:3306)/golang_todolist?parseTime=true")
	helper.PanicError(err)
	return db
}
