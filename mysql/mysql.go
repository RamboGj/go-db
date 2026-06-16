package mysql

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func Run() {
	db, err := sql.Open("mysql", "root:example@/test")
	if err != nil {
		panic(err)
	}
	// See "Important settings" section.
	db.SetConnMaxLifetime(time.Minute * 3)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	if err := db.Ping(); err != nil {
		panic(err)
	}

	fmt.Println("ok")

	query := `CREATE TABLE foo (id BIGINT AUTO_INCREMENT PRIMARY KEY, bar VARCHAR(255));`

	if _, err := db.Exec(query); err != nil {
		panic(err)
	}

	query = "INSERT INTO foo (bar) VALUES (?)"

	if _, err := db.Exec(query, "abcdef"); err != nil {
		panic(err)
	}

	query = `SELECT * FROM foo LIMIT 1`
	type Foobar struct {
		id  int64
		bar string
	}

	var res Foobar

	if err := db.QueryRow(query).Scan(&res.id, &res.bar); err != nil {
		panic(err)
	}

	fmt.Printf("%#+v\n", res)

}
