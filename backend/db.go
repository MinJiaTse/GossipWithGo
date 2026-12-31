package main

import (
	"database/sql" //Go's standard database interface
	"log" //for printing errors

	_ "modernc.org/sqlite" //SQLite package
)

func openDatabase() *sql.DB { //returns a pointer to database object
	db, err := sql.Open("sqlite", "forum.db") //attempt to open db
	//forum.db is the database name
	if err != nil {
		log.Fatal(err)
	}

	//creation of tables required (IF tables currently do not exist on a new run of the project)
	//users, topics, posts, comments
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS topics (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		description TEXT NOT NULL,
		created_by INTEGER NOT NULL REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		topic_id INTEGER NOT NULL REFERENCES topics(id),
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		author_id INTEGER NOT NULL REFERENCES users(id),
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL REFERENCES posts(id),
		content TEXT NOT NULL,
		author_id INTEGER NOT NULL REFERENCES users(id),
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	`
	//catch any errors from creating database
	if _, err := db.Exec(schema); err != nil {
		log.Fatal(err)
	}

	return db //database returned
}