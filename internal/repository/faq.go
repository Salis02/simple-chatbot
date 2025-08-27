// internal/repository/faq.go
package repository

import (
    "chatbot-fuzzy/internal/database"
    "chatbot-fuzzy/internal/models"
)

type FAQRepository interface {
    GetAllFAQs() ([]models.FAQ, error)
    GetFAQByID(id int) (*models.FAQ, error)
    SearchFAQs(keyword string) ([]models.FAQ, error)
}

type faqRepository struct {
    db *database.DB
}

func NewFAQRepository(db *database.DB) FAQRepository {
    return &faqRepository{db: db}
}

func (r *faqRepository) GetAllFAQs() ([]models.FAQ, error) {
    query := `SELECT id, question, answer, category, keywords, created_at, updated_at FROM faqs ORDER BY created_at DESC`
    
    rows, err := r.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var faqs []models.FAQ
    for rows.Next() {
        var faq models.FAQ
        err := rows.Scan(&faq.ID, &faq.Question, &faq.Answer, &faq.Category, &faq.Keywords, &faq.CreatedAt, &faq.UpdatedAt)
        if err != nil {
            return nil, err
        }
        faqs = append(faqs, faq)
    }

    return faqs, nil
}

func (r *faqRepository) GetFAQByID(id int) (*models.FAQ, error) {
    query := `SELECT id, question, answer, category, keywords, created_at, updated_at FROM faqs WHERE id = ?`
    
    var faq models.FAQ
    err := r.db.QueryRow(query, id).Scan(&faq.ID, &faq.Question, &faq.Answer, &faq.Category, &faq.Keywords, &faq.CreatedAt, &faq.UpdatedAt)
    if err != nil {
        return nil, err
    }

    return &faq, nil
}

func (r *faqRepository) SearchFAQs(keyword string) ([]models.FAQ, error) {
    query := `SELECT id, question, answer, category, keywords, created_at, updated_at 
              FROM faqs 
              WHERE question LIKE ? OR keywords LIKE ? OR answer LIKE ?`
    
    searchTerm := "%" + keyword + "%"
    rows, err := r.db.Query(query, searchTerm, searchTerm, searchTerm)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var faqs []models.FAQ
    for rows.Next() {
        var faq models.FAQ
        err := rows.Scan(&faq.ID, &faq.Question, &faq.Answer, &faq.Category, &faq.Keywords, &faq.CreatedAt, &faq.UpdatedAt)
        if err != nil {
            return nil, err
        }
        faqs = append(faqs, faq)
    }

    return faqs, nil
}