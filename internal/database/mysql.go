// internal/database/mysql.go
package database

import (
    "database/sql"
    "fmt"
    "log"
    
    _ "github.com/go-sql-driver/mysql"
)

type DB struct {
    *sql.DB
}

func NewConnection(databaseURL string) (*DB, error) {
    db, err := sql.Open("mysql", databaseURL)
    if err != nil {
        return nil, fmt.Errorf("error opening database: %v", err)
    }

    // Test connection
    if err := db.Ping(); err != nil {
        return nil, fmt.Errorf("error connecting to database: %v", err)
    }

    // Connection pool settings
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(25)

    log.Println("Database connected successfully")
    return &DB{db}, nil
}