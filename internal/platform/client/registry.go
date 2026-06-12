package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"netprobe/internal/model"
)

type RegistryClient struct {
	BaseURL string
	Client  *http.Client
}

func NewRegistry(baseURL string) *RegistryClient {
	return &RegistryClient{
		BaseURL: baseURL,
		Client:  &http.Client{Timeout: 3 * time.Second},
	}
}

func (c *RegistryClient) ListServices(ctx context.Context) ([]model.Service, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/services", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("registry list services: %s", resp.Status)
	}
	var out []model.Service
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *RegistryClient) RegisterService(ctx context.Context, svc model.Service) error {
	body, err := json.Marshal(svc)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/register-service", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("registry register service: %s", resp.Status)
	}
	return nil
}

func (c *RegistryClient) Heartbeat(ctx context.Context, serviceID string, at time.Time) error {
	payload := map[string]any{"service_id": serviceID, "at": at.UTC()}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/heartbeat", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("registry heartbeat: %s", resp.Status)
	}
	return nil
}

