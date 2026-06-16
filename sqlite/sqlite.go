package sqlite

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func Run() {
	db, err := sql.Open("sqlite3", ".foo.db")
	if err != nil {
		panic(err)
	}

	_ = db

	createTableSql := `
		CREATE TABLE foo (
			id INTEGER NOT NULL PRIMARY KEY,
			name TEXT
		)
	`

	res, err := db.Exec(createTableSql)
	if err != nil {
		panic(err)
	}

	fmt.Println(res.RowsAffected())

	insertSql := `
		INSERT INTO foo (id, name) values (1, "Rambo")
	`

	res, err = db.Exec(insertSql)
	if err != nil {
		panic(err)
	}

	fmt.Println(res.RowsAffected())

	type User struct {
		ID   int64
		Name string
	}

	querySql := `
		SELECT * FROM foo WHERE id = ?
	`

	var u User
	if err := db.QueryRow(querySql, 1).Scan(&u.ID, &u.Name); err != nil {
		panic(err)
	}

	fmt.Println(u)

	input := "1 OR 1 = 1"

	deleteSql := fmt.Sprintf(`
		DELETE FROM foo WHERE id = %s;
	`, input)

	if _, err := db.Exec(deleteSql); err != nil {
		panic(err)
	}
}
