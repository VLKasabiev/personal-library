package external

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "personal-library/internal/models"
    "time"
    "strings"
    "regexp"
    "strconv"
)

type OpenLibraryClient struct {
    httpClient *http.Client
    baseURL    string
}

func NewOpenLibraryClient() *OpenLibraryClient {
    return &OpenLibraryClient{
        httpClient: &http.Client{Timeout: 10 * time.Second},
        baseURL:    "https://openlibrary.org",
    }
}

func (c *OpenLibraryClient) GetBookByISBN(ctx context.Context, isbn string) (*models.Book, error) {
    // Делаем запрос к API
    url := fmt.Sprintf("%s/api/books?bibkeys=ISBN:%s&format=json&jscmd=data", c.baseURL, isbn)
    
    req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    // Парсим ответ
    var result map[string]struct {
        Title  string `json:"title"`
        Authors []struct { Name string `json:"name"` } `json:"authors"`
        PublishDate string `json:"publish_date"`
    }
    
    json.NewDecoder(resp.Body).Decode(&result)
    
    key := fmt.Sprintf("ISBN:%s", isbn)
    bookData, exists := result[key]
    if !exists {
        return nil, fmt.Errorf("book not found")
    }

    // 🔥 УЛУЧШЕННЫЙ ПАРСИНГ ГОДА
    year := 0
    if bookData.PublishDate != "" {
        year = extractYear(bookData.PublishDate)
    }

    // Заполняем модель
    return &models.Book{
        Title:  bookData.Title,
        Author: bookData.Authors[0].Name,
        Year:   year,
        ISBN:   isbn,
        Status: models.StatusWant,
    }, nil
}


func extractYear(publishDate string) int {
    re := regexp.MustCompile(`\b(1[0-9]{3}|20[0-9]{2})\b`)
    matches := re.FindStringSubmatch(publishDate)
    if len(matches) > 0 {
        year, _ := strconv.Atoi(matches[0])
        if year >= 1000 && year <= 2100 {
            return year
        }
    }
    
    if strings.Contains(publishDate, "xxxx") || 
       strings.Contains(publishDate, "uuuu") ||
       strings.Contains(publishDate, "????") {
        return 0
    }
    
    return 0
}