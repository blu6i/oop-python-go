package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type APIError struct {
	Status int
	Body   []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error (status %d): %s", e.Status, string(e.Body))
}

type PythonClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewPythonClient(baseURL string) *PythonClient {
	return &PythonClient{
		BaseURL: baseURL, // Тот самый localhost:8000/api/v1
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// FetchAll выполняет GET запрос и парсит массив элементов типа T
func FetchAll[T any](c *PythonClient, ctx context.Context, endpoint string) ([]T, error) {
	url := fmt.Sprintf("%s%s", c.BaseURL, endpoint)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create list request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do list request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status fetching list %s: %d", endpoint, resp.StatusCode)
	}

	var result []T
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode list response: %w", err)
	}

	return result, nil
}

// FetchOne выполняет GET запрос и парсит один элемент типа T
func FetchOne[T any](c *PythonClient, ctx context.Context, endpoint string) (*T, error) {
	url := fmt.Sprintf("%s%s", c.BaseURL, endpoint)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create single request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do single request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil // Not found - возвращаем nil (без ошибки)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status fetching %s: %d", endpoint, resp.StatusCode)
	}

	var result T
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode single response: %w", err)
	}

	return &result, nil
}

// Create выполняет POST запрос с телом in и возвращает результат T
func Create[T any](c *PythonClient, ctx context.Context, endpoint string, in any) (*T, error) {
	url := fmt.Sprintf("%s%s", c.BaseURL, endpoint)

	bodyData, err := json.Marshal(in)
	if err != nil {
		return nil, fmt.Errorf("marshal create input: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(bodyData))
	if err != nil {
		return nil, fmt.Errorf("create POST request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do POST request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		bodyErr, _ := io.ReadAll(resp.Body)
		return nil, &APIError{Status: resp.StatusCode, Body: bodyErr}
	}

	var result T
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode POST response: %w", err)
	}

	return &result, nil
}

// Update выполняет PATCH запрос
func Update[T any](c *PythonClient, ctx context.Context, endpoint string, in any) (*T, error) {
	url := fmt.Sprintf("%s%s", c.BaseURL, endpoint)

	bodyData, err := json.Marshal(in)
	if err != nil {
		return nil, fmt.Errorf("marshal update input: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, url, bytes.NewBuffer(bodyData))
	if err != nil {
		return nil, fmt.Errorf("create PATCH request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do PATCH request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyErr, _ := io.ReadAll(resp.Body)
		return nil, &APIError{Status: resp.StatusCode, Body: bodyErr}
	}

	var result T
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode PATCH response: %w", err)
	}

	return &result, nil
}

// Delete выполняет DELETE запрос
func Delete(c *PythonClient, ctx context.Context, endpoint string) error {
	url := fmt.Sprintf("%s%s", c.BaseURL, endpoint)

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("create DELETE request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("do DELETE request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		bodyErr, _ := io.ReadAll(resp.Body)
		return &APIError{Status: resp.StatusCode, Body: bodyErr}
	}

	return nil
}
