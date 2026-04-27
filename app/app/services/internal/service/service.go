package service

import (
	"fmt"
	"strings"

	"app.services/internal/client"
)

// Service агрегирует бизнес-логику и делает вызовы к Python-бэкенду.
type Service struct {
	client *client.API
	cache  *Cache
}

func NewService(c *client.API) *Service {
	return &Service{
		client: c,
		cache:  NewCache(),
	}
}

func (s *Service) validateString(val string, fieldName string) error {
	if strings.TrimSpace(val) == "" {
		return fmt.Errorf("%s cannot be empty or only spaces", fieldName)
	}
	return nil
}
