// internal/handlers/chatbot.go
package handlers

import (
    "chatbot-fuzzy/internal/models"
    "chatbot-fuzzy/internal/services"
    "encoding/json"
    "html/template"
    "net/http"
    "path/filepath"
)

type ChatbotHandler struct {
    fuzzyService services.FuzzyService
    templates    *template.Template
}

func NewChatbotHandler(fuzzyService services.FuzzyService) *ChatbotHandler {
    templates := template.Must(template.ParseGlob(filepath.Join("web", "templates", "*.html")))
    
    return &ChatbotHandler{
        fuzzyService: fuzzyService,
        templates:    templates,
    }
}

func (h *ChatbotHandler) HandleHome(w http.ResponseWriter, r *http.Request) {
    if err := h.templates.ExecuteTemplate(w, "index.html", nil); err != nil {
        http.Error(w, "Internal Server Error", http.StatusInternalServerError)
        return
    }
}

func (h *ChatbotHandler) HandleChat(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var req models.ChatRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }

    if req.Message == "" {
        http.Error(w, "Message cannot be empty", http.StatusBadRequest)
        return
    }

    response, err := h.fuzzyService.FindBestMatch(req.Message)
    if err != nil {
        http.Error(w, "Internal Server Error", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func (h *ChatbotHandler) HandleHealthCheck(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}