// internal/models/faq.go
package models

import "time"

type FAQ struct {
    ID        int       `json:"id"`
    Question  string    `json:"question"`
    Answer    string    `json:"answer"`
    Category  string    `json:"category"`
    Keywords  string    `json:"keywords"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type ChatRequest struct {
    Message string `json:"message"`
}

type ChatResponse struct {
    Answer     string  `json:"answer"`
    Question   string  `json:"matched_question"`
    Similarity float64 `json:"similarity"`
    Success    bool    `json:"success"`
}