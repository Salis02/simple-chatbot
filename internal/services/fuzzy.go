// internal/services/fuzzy.go
package services

import (
    "chatbot-fuzzy/internal/models"
    "chatbot-fuzzy/internal/repository"
    "fmt"
    "sort"
    "strings"

    "github.com/texttheater/golang-levenshtein/levenshtein"
)

type FuzzyService interface {
    FindBestMatch(userMessage string) (*models.ChatResponse, error)
}

type fuzzyService struct {
    faqRepo repository.FAQRepository
}

type FAQMatch struct {
    FAQ        models.FAQ
    Similarity float64
}

func NewFuzzyService(faqRepo repository.FAQRepository) FuzzyService {
    return &fuzzyService{faqRepo: faqRepo}
}

func (s *fuzzyService) FindBestMatch(userMessage string) (*models.ChatResponse, error) {
    // Get all FAQs from database
    faqs, err := s.faqRepo.GetAllFAQs()
    if err != nil {
        return nil, fmt.Errorf("error fetching FAQs: %v", err)
    }

    if len(faqs) == 0 {
        return &models.ChatResponse{
            Answer:     "Maaf, belum ada data FAQ yang tersedia.",
            Similarity: 0,
            Success:    false,
        }, nil
    }

    // Find best matches
    matches := s.calculateSimilarities(userMessage, faqs)
    
    // Sort by similarity score
    sort.Slice(matches, func(i, j int) bool {
        return matches[i].Similarity > matches[j].Similarity
    })

    // Return best match if similarity is good enough
    bestMatch := matches[0]
    threshold := 0.3 // Minimum similarity threshold
    
    if bestMatch.Similarity >= threshold {
        return &models.ChatResponse{
            Answer:     bestMatch.FAQ.Answer,
            Question:   bestMatch.FAQ.Question,
            Similarity: bestMatch.Similarity,
            Success:    true,
        }, nil
    }

    // If no good match found
    return &models.ChatResponse{
        Answer:     "Maaf, saya tidak dapat menemukan jawaban yang tepat untuk pertanyaan Anda. Silakan hubungi customer service untuk bantuan lebih lanjut.",
        Similarity: bestMatch.Similarity,
        Success:    false,
    }, nil
}

func (s *fuzzyService) calculateSimilarities(userMessage string, faqs []models.FAQ) []FAQMatch {
    var matches []FAQMatch
    userMessage = strings.ToLower(strings.TrimSpace(userMessage))

    for _, faq := range faqs {
        // Calculate similarity with question
        questionSimilarity := s.calculateLevenshteinSimilarity(userMessage, strings.ToLower(faq.Question))
        
        // Calculate similarity with keywords
        keywordsSimilarity := s.calculateKeywordsSimilarity(userMessage, strings.ToLower(faq.Keywords))
        
        // Combined similarity (weighted)
        combinedSimilarity := (questionSimilarity * 0.7) + (keywordsSimilarity * 0.3)

        matches = append(matches, FAQMatch{
            FAQ:        faq,
            Similarity: combinedSimilarity,
        })
    }

    return matches
}

func (s *fuzzyService) calculateLevenshteinSimilarity(str1, str2 string) float64 {
    if str1 == str2 {
        return 1.0
    }

    distance := levenshtein.DistanceForStrings([]rune(str1), []rune(str2), levenshtein.DefaultOptions)
    maxLen := maxInt(len([]rune(str1)), len([]rune(str2)))
    
    if maxLen == 0 {
        return 1.0
    }

    similarity := 1.0 - (float64(distance) / float64(maxLen))
    return maxFloat64(0.0, similarity) // Fixed: use maxFloat64 instead of max
}

func (s *fuzzyService) calculateKeywordsSimilarity(userMessage, keywords string) float64 {
    if keywords == "" {
        return 0
    }

    keywordList := strings.Split(keywords, " ")
    userWords := strings.Split(userMessage, " ")
    
    matchCount := 0
    for _, userWord := range userWords {
        for _, keyword := range keywordList {
            if strings.Contains(keyword, userWord) || strings.Contains(userWord, keyword) {
                matchCount++
                break
            }
        }
    }

    if len(userWords) == 0 {
        return 0
    }

    return float64(matchCount) / float64(len(userWords))
}

// Helper functions with correct types
func maxInt(a, b int) int {
    if a > b {
        return a
    }
    return b
}

func maxFloat64(a, b float64) float64 {
    if a > b {
        return a
    }
    return b
}