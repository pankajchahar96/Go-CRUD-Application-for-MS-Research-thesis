package main

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func initDB() error {
	var err error
	dsn := "root:alpha@tcp(localhost:3306)/benchmark"
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		return err
	}

	return db.Ping()
}

// import (
// 	"database/sql"

// 	_ "github.com/lib/pq"
// )

// var db *sql.DB

// func initDB() error {
// 	var err error

// 	dsn := "host=localhost port=5432 user=postgres password=alpha dbname=benchmark sslmode=disable"

// 	db, err = sql.Open("postgres", dsn)
// 	if err != nil {
// 		return err
// 	}

// 	return db.Ping()
// }
