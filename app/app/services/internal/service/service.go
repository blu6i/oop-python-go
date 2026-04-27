package service

import "app.services/internal/client"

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
