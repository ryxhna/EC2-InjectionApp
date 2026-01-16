package configs

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

// PRODUCTION
func ConnectDB() {
	var err error

	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbName := os.Getenv("DB_NAME")

	// DSN Address untuk Multi-Statements (SQL Injection) 
	dsn := fmt.Sprintf("%s:%s@tcp(%s:3306)/%s?multiStatements=true", dbUser, dbPass, dbHost, dbName)

	for i := 0; i < 10; i++ {
		DB, err = sql.Open("mysql", dsn)
		if err == nil {
			err = DB.Ping()
			if err == nil {
				break 
			}
		}

		log.Printf("Database belum siap, mencoba lagi dalam 3 detik... (%d/10)", i+1)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		log.Fatal("Gagal koneksi database setelah 10 kali percobaan:", err)
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)
	DB.SetConnMaxLifetime(time.Minute * 5)

	log.Println("Successfully connected to database")
}

/* DEVELOPMENT  ONLY
func ConnectDB() {

    var err error

    DB, err = sql.Open("mysql", "appuser:apppass@tcp(127.0.0.1:3306)/catalog_database")
    if err != nil {
        log.Fatal("Failed to open database connection:", err)
    }

    DB.SetMaxOpenConns(10)
    DB.SetMaxIdleConns(5)
    DB.SetConnMaxLifetime(time.Minute * 5)

    err = DB.Ping()

    if err != nil {
        log.Fatal("Failed to ping database:", err)
    }
		
    _, err = DB.Query("SELECT 1 FROM games LIMIT 1")
    if err != nil {
        log.Fatal("Failed to query games table:", err)
    }

    log.Println("Successfully connected to database")
}

*/