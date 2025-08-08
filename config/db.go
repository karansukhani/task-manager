package config

import (
	"database/sql"
	"fmt"
	"os"
     _ "github.com/lib/pq"
	"github.com/joho/godotenv"
)

var Database *sql.DB

func InitDB() {
	errs := godotenv.Load()

	if errs != nil {
		fmt.Println("Error loading .env file:", errs)
		return
	}

	databaseString := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))

	DB, err := sql.Open("postgres", databaseString)

	if err != nil {
		fmt.Println("Error connecting to the database:", err)
		return
	}
	Database = DB
	err = Database.Ping()

	if err != nil {
		fmt.Println("Error pinging the database:", err)
		return
	}
	MigrateDB()
}

func MigrateDB() {
	tasksTable := `CREATE TABLE IF NOT EXISTS tasks(
id SERIAL PRIMARY KEY,
title VARCHAR(100) NOT NULL,
description TEXT,
status VARCHAR(20) NOT NULL DEFAULT 'pending',
due_date TIMESTAMP,
user_id INT,
FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
);`

	userTable := `CREATE TABLE IF NOT EXISTS users(
id SERIAL PRIMARY KEY,
username VARCHAR(50) NOT NULL UNIQUE,
email VARCHAR(100) NOT NULL UNIQUE,
PASSWORD TEXT NOT NULL);`

	_, err := Database.Exec(userTable)
	if err != nil {
		fmt.Println("Error creating user table:", err)
		return
	}
	_, err = Database.Exec(tasksTable)
	if err != nil {
		fmt.Println("Error creating task table:", err)
		return
	}

}
