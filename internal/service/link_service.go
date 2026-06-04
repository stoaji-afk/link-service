package service

import (
	"fmt"
    "encoding/hex"
    "errors"
    "link-service/internal/model"
    "link-service/internal/repository/postgres"
    "log"
	"math/rand"
    "time"
)

type LinkService struct {
    repo *postgres.LinkRepository
}

func NewLinkService(repo *postgres.LinkRepository) *LinkService {
    return &LinkService{repo: repo}
}

// Создание короткой ссылки
func (s *LinkService) CreateShortLink(url string) (string, error) {
    existing, err := s.repo.FindByURL(url)
    if err != nil {
        return "", err
    }
    if existing != nil {
        return existing.ShortCode, nil
    }

    shortCode, err := generateShortCode()
	    if err != nil {
        return "", err
    }

    // Ищем первый свободный ID
    id, err := s.findFreeID()
    if err != nil {
        return "", err
    }

    link := &model.Link{
        ID:        id,
        ShortCode: shortCode,
        UrlCode:   url,
        CreatedAt: time.Now(),
        Visits:    0,
    }

    if err := s.repo.Create(link); err != nil {
        return "", err
    }

    return shortCode, nil
}

// Выбор оригинальной ссылки
func (s *LinkService) GetOriginalURL(shortCode string) (*model.LinkURL, error) {
    
	log.Printf("Searching for short code: %s", shortCode)  // логируем поиск

    link, err := s.repo.FindByShortCode(shortCode)
    if err != nil {
		log.Printf("Error finding link: %v", err)  // логируем ошибку
        return nil, err
    }
    
	log.Printf("Found link: %+v", link)  // логируем найденную запись
    if link == nil {
		log.Printf("link not found: %v", err)
        return nil, errors.New("link not found")
    }

    // Увеличиваем счётчик посещений
    if err := s.repo.IncrementVisits(shortCode); err != nil {
		log.Printf("Failed to increment clicks: %v", err)
        return nil, err
    }

    return &model.LinkURL{
        UrlCode: link.UrlCode,
        Visits:  link.Visits + 1, // Текущее значение +1 после инкремента
    }, nil
}

// Статистика
func (s *LinkService) GetAllLinks(limit, offset int) ([]model.Link, error) {
    return s.repo.GetAll(limit, offset)
}

// Удаление ссылки
func (s *LinkService) DeleteLink(shortCode string) (string, error) {
    link, err := s.repo.FindByShortCode(shortCode)
    if err != nil {
        return "", err
    }
    if link == nil {
        return "", errors.New("link not found")
    }

    if err := s.repo.DeleteByShortCode(shortCode); err != nil {
        return "", err
    }

    return fmt.Sprintf("ссылка: %s удалена", link.UrlCode), nil
}

// Статус
func (s *LinkService) GetStats() ([]model.LinkStatus, error) {
    return s.repo.GetStats()
}

// Постк свободного номера
func (s *LinkService) findFreeID() (int, error) {
    // В реальной реализации здесь должна быть логика поиска свободного ID
    // Для упрощения возвращаем случайное число от 10000000 до 99999999
    return 10000000 + rand.Intn(90000000), nil
}

// Генерация короткого кода
func generateShortCode() (string, error) {
    bytes := make([]byte, 4) // 4 байта = 8 символов в hex
    if _, err := rand.Read(bytes); err != nil {
        return "", err
    }
    return hex.EncodeToString(bytes), nil
}