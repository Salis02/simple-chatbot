package main

import (
    "database/sql"
    "fmt"
    "log"
    
    _ "github.com/go-sql-driver/mysql"
)

func main() {
    // Ganti password sesuai dengan MySQL Anda
    db, err := sql.Open("mysql", "root:@tcp(localhost:3306)/chatbot_db?charset=utf8mb4&parseTime=True&loc=Local")
    if err != nil {
        log.Fatal("Error opening database:", err)
    }
    defer db.Close()

    if err := db.Ping(); err != nil {
        log.Fatal("Error connecting to database:", err)
    }

    fmt.Println("Database connection successful!")
    
    // Test query
    rows, err := db.Query("SELECT COUNT(*) FROM faqs")
    if err != nil {
        log.Fatal("Error querying database:", err)
    }
    defer rows.Close()
    
    var count int
    if rows.Next() {
        rows.Scan(&count)
    }
    
    fmt.Printf("Total FAQs in database: %d\n", count)
}