package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
)

func TestExecSQL(t *testing.T) {
	db := GetConn()

	ctx := context.Background()

	script := "INSERT INTO customer(id, name) VALUES ('void', 'Void')"
	_, err := db.ExecContext(ctx, script)
	if err != nil {
		panic(err)
	}

	fmt.Println("Success insert new customer")

	defer db.Close()
}

func TestQuerySQL(t *testing.T) {
	db := GetConn()
	ctx := context.Background()

	script := "SELECT id, name, email, balance, rating, birth_date, married, created_at FROM customer"
	rows, err := db.QueryContext(ctx, script)
	if err != nil {
		panic(err)
	}

	for rows.Next() {
		var id, name, email sql.NullString
		var balance int32
		var rating float64
		var birth_date, created_at sql.NullTime
		var married bool
		err := rows.Scan(&id, &name, &email, &balance, &rating, &birth_date, &married, &created_at)
		if err != nil {
			panic(err)
		}
		fmt.Println("==================================")
		fmt.Println("id:", id.String)
		fmt.Println("name:", name.String)
		if email.Valid {
			fmt.Println("email:", email.String)
		}
		fmt.Println("balance:", balance)
		fmt.Println("rating:", rating)
		if birth_date.Valid {
			fmt.Println("birth_date:", birth_date.Time)
		}
		if created_at.Valid {
			fmt.Println("created_at:", created_at.Time)
		}
		fmt.Println("married:", married)
	}

	defer rows.Close()
}

func TestSQLInjection(t *testing.T) {
	db := GetConn()
	ctx := context.Background()

	username := "admin"
	password := "admin"

	script := "SELECT username FROM user WHERE username = ? AND PASSWORD = ? LIMIT 1"
	rows, err := db.QueryContext(ctx, script, username, password)
	if err != nil {
		panic(err)
	}

	if rows.Next() {
		var username string
		err := rows.Scan(&username)
		if err != nil {
			panic(err)
		}
		fmt.Println("Sukses Login:", username)
	} else {
		fmt.Println("Gagal Login")
	}

	username = "anya"
	password = "anya"
	script = "INSERT INTO user(username, password) VALUES (?, ?)"
	_, err = db.ExecContext(ctx, script, username, password)
	if err != nil {
		panic(err)
	}

	defer rows.Close()
	defer db.Close()
}

func TestPrepareStatement(t *testing.T) {
	db := GetConn()
	defer db.Close()

	ctx := context.Background()

	script := "INSERT INTO comments(email, comments) VALUES (?, ?)"
	stmt, err := db.PrepareContext(ctx, script)
	if err != nil {
		panic(err)
	}

	defer stmt.Close()
	for i := 0; i < 10; i++ {
		email := fmt.Sprintf("ravenchrstn%d@gmail.com", i)
		comment := "ini comment"
		res, err := stmt.ExecContext(ctx, email, comment)
		if err != nil {
			panic(err)
		}

		insertId, err := res.LastInsertId()
		if err != nil {
			panic(err)
		}
		fmt.Println("insert comments with id", insertId)

	}
}

func TestDatabaseTransaction(t *testing.T) {
	db := GetConn()
	defer db.Close()

	ctx := context.Background()
	tx, err := db.Begin()
	if err != nil {
		panic(err)
	}

	// do transaction
	script := "INSERT INTO comments(email, comments) VALUES (?, ?)"
	for i := 0; i < 10; i++ {
		email := fmt.Sprintf("ravenchristian%d@gmail.com", i)
		comment := "ini comment"
		res, err := tx.ExecContext(ctx, script, email, comment)
		if err != nil {
			panic(err)
		}

		insertId, err := res.LastInsertId()
		if err != nil {
			panic(err)
		}
		fmt.Println("insert comments with id", insertId)

	}

	err = tx.Rollback()
	if err != nil {
		panic(err)
	}
}
