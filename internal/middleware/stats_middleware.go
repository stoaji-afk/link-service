package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// StatsMiddleware хранит статистику по запросам
type StatsMiddleware struct {
	mu             sync.RWMutex
	totalRequests  int64
	successful     int64
	failed         int64
	totalDuration  time.Duration
	requestCounts  map[string]int64 // метод → количество
	pathCounts     map[string]int64 // путь → количество
}

// NewStatsMiddleware создаёт новый экземпляр middleware со счётчиками
func NewStatsMiddleware() *StatsMiddleware {
	return &StatsMiddleware{
		requestCounts: make(map[string]int64),
		pathCounts:    make(map[string]int64),
	}
}

// Data возвращает текущую статистику
func (s *StatsMiddleware) Data() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	avgDuration := time.Duration(0)
	if s.totalRequests > 0 {
		avgDuration = s.totalDuration / time.Duration(s.totalRequests)
	}

	return map[string]interface{}{
		"total_requests":   s.totalRequests,
		"successful":       s.successful,
		"failed":           s.failed,
		"total_duration":   s.totalDuration.String(),
		"average_duration": avgDuration.String(),
		"request_counts":   s.requestCounts,
		"path_counts":      s.pathCounts,
	}
}

// Handler создаёт middleware для Gin
func (s *StatsMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Продолжаем обработку запроса
		c.Next()

		duration := time.Since(start)

		s.mu.Lock()
		defer s.mu.Unlock()

		// Обновляем общие счётчики
		s.totalRequests++
		s.totalDuration += duration

		// Считаем успешные и неудачные запросы
		if c.Writer.Status() >= 400 {
			s.failed++
	} else {
		s.successful++
	}

		// Учитываем метод и путь
		method := c.Request.Method
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
	}

		s.requestCounts[method]++
		s.pathCounts[path]++
	}
}

// Reset обнуляет все счётчики статистики
func (s *StatsMiddleware) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.totalRequests = 0
	s.successful = 0
	s.failed = 0
	s.totalDuration = 0

	// Очищаем карты
	for k := range s.requestCounts {
		delete(s.requestCounts, k)
	}
	for k := range s.pathCounts {
		delete(s.pathCounts, k)
	}
}