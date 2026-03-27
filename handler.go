package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// INSERT
func createUser(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	var user User
	json.NewDecoder(r.Body).Decode(&user)

	// Silent DB execution (same as earlier code)
	db.Exec(
		"INSERT INTO users(name, email, address) VALUES (?, ?, ?)",
		user.Name, user.Email, user.Address,
	)

	elapsed := time.Since(start).Milliseconds()

	// CSV logging (restored)
	logCSV("INSERT", elapsed)

	// Silent success
	w.WriteHeader(http.StatusOK)
}

// READ
func getUsers(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	rows, _ := db.Query("SELECT id, name, email, address FROM users")
	defer rows.Close()

	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name, &u.Email, &u.Address)
	}

	elapsed := time.Since(start).Milliseconds()
	logCSV("READ", elapsed)
}

// UPDATE
func updateUser(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var user User
	json.NewDecoder(r.Body).Decode(&user)

	db.Exec(
		"UPDATE users SET name=?, email=?, address=? WHERE id=?",
		user.Name, user.Email, user.Address, id,
	)

	elapsed := time.Since(start).Milliseconds()
	logCSV("UPDATE", elapsed)
}

// DELETE
func deleteUser(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	db.Exec("DELETE FROM users WHERE id=?", id)

	elapsed := time.Since(start).Milliseconds()
	logCSV("DELETE", elapsed)
}

// // INSERT
// func createUser(w http.ResponseWriter, r *http.Request) {
// 	start := time.Now()

// 	var user User
// 	json.NewDecoder(r.Body).Decode(&user)

// 	// Silent DB execution (same as earlier code)
// 	db.Exec(
// 		"INSERT INTO users(name, email, address) VALUES ($1, $2, $3)",
// 		user.Name, user.Email, user.Address,
// 	)

// 	elapsed := time.Since(start).Milliseconds()

// 	// CSV logging (restored)
// 	logCSV("INSERT", elapsed)

// 	// Silent success
// 	w.WriteHeader(http.StatusOK)
// }

// // =======================
// // READ (SELECT)
// // =======================
// func getUsers(w http.ResponseWriter, r *http.Request) {
// 	start := time.Now()

// 	rows, _ := db.Query("SELECT id, name, email, address FROM users")
// 	defer rows.Close()

// 	for rows.Next() {
// 		var u User
// 		_ = rows.Scan(&u.ID, &u.Name, &u.Email, &u.Address)
// 	}

// 	elapsed := time.Since(start).Milliseconds()
// 	logCSV("READ", elapsed)
// }

// // =======================
// // UPDATE
// // =======================
// func updateUser(w http.ResponseWriter, r *http.Request) {
// 	start := time.Now()

// 	id, _ := strconv.Atoi(mux.Vars(r)["id"])
// 	var user User
// 	_ = json.NewDecoder(r.Body).Decode(&user)

// 	_, _ = db.Exec(
// 		"UPDATE users SET name=$1, email=$2, address=$3 WHERE id=$4",
// 		user.Name, user.Email, user.Address, id,
// 	)

// 	elapsed := time.Since(start).Milliseconds()
// 	logCSV("UPDATE", elapsed)
// }

// // =======================
// // DELETE
// // =======================
// func deleteUser(w http.ResponseWriter, r *http.Request) {
// 	start := time.Now()

// 	id, _ := strconv.Atoi(mux.Vars(r)["id"])

// 	_, _ = db.Exec(
// 		"DELETE FROM users WHERE id=$1",
// 		id,
// 	)

// 	elapsed := time.Since(start).Milliseconds()
// 	logCSV("DELETE", elapsed)
// }
