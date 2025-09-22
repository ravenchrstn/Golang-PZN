package main

import (
	"dependency_injection/helper"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	server := InitializeServer()
	err := server.ListenAndServe()
	helper.PanicError(err)
}
