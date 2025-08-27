// cmd/server/main.go
package main

import (
    "chatbot-fuzzy/internal/config"
    "chatbot-fuzzy/internal/database"
    "chatbot-fuzzy/internal/handlers"
    "chatbot-fuzzy/internal/repository"
    "chatbot-fuzzy/internal/services"
    "log"
    "net/http"

    "github.com/gorilla/mux"
)

func main() {
    // Load configuration
    cfg := config.Load()

    // Connect to database
    db, err := database.NewConnection(cfg.DatabaseURL)
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    defer db.Close()

    // Initialize layers
    faqRepo := repository.NewFAQRepository(db)
    fuzzyService := services.NewFuzzyService(faqRepo)
    chatbotHandler := handlers.NewChatbotHandler(fuzzyService)

    // Setup routes
    router := mux.NewRouter()
    
    // API routes
    api := router.PathPrefix("/api").Subrouter()
    api.HandleFunc("/chat", chatbotHandler.HandleChat).Methods("POST")
    api.HandleFunc("/health", chatbotHandler.HandleHealthCheck).Methods("GET")

    // Static files
    router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("web/static/"))))
    
    // Main page
    router.HandleFunc("/", chatbotHandler.HandleHome).Methods("GET")

    // Add logging middleware
    router.Use(loggingMiddleware)
    router.Use(corsMiddleware)

    log.Printf("Server starting on port %s", cfg.ServerPort)
    log.Fatal(http.ListenAndServe(":"+cfg.ServerPort, router))
}

func loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Printf("%s %s %s", r.Method, r.RequestURI, r.RemoteAddr)
        next.ServeHTTP(w, r)
    })
}

func corsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }

        next.ServeHTTP(w, r)
    })
}