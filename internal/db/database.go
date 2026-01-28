package db

import (
	"database/sql"
	"fmt"
	"go_server_mysql/internal/config"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

// Connect to DB
func Connect() {
	// Define error
	var err error

	// load env
	config.LoadEnv()
	cfg := config.LoadConfig()

	database_dsn := cfg.DATABASE_DSN

	// Open connection to DB
	DB, err = sql.Open("mysql", database_dsn)

	// Check error
	if err != nil {
		log.Fatal("Failed to open DB connection", err)
	}

	// Check connection with ping
	if err := DB.Ping(); err != nil {
		log.Fatal("Failed to connect DB", err)
	}

	fmt.Println("Connected to MySql Successfully")
}
