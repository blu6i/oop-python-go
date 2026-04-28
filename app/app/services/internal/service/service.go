package service

import (
	"fmt"
	"strings"

	"app.services/internal/client"
)

// Service агрегирует бизнес-логику и делает вызовы к Python-бэкенду.
// Service агрегирует бизнес-логику и предоставляет высокоуровневые методы для работы с API
type Service struct {
	client *client.API
	cache  *Cache
}

// NewService создает новый экземпляр Service с инициализацией кэша
func NewService(c *client.API) *Service {
	return &Service{
		client: c,
		cache:  NewCache(),
	}
}

// validateString проверяет, что строка не пуста и содержит значимые символы
func (s *Service) validateString(val string, fieldName string) error {
	if strings.TrimSpace(val) == "" {
		return fmt.Errorf("%s cannot be empty or only spaces", fieldName)
	}
	return nil
}
