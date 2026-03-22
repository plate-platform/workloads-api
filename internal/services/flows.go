package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// FlowsClient handles communication with the Flows API
type FlowsClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewFlowsClient creates a new Flows API client
func NewFlowsClient(baseURL string) *FlowsClient {
	if baseURL == "" {
		baseURL = "http://localhost:8086/api/v1"
	}
	return &FlowsClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// AvailableApp represents a built application from Flows
type AvailableApp struct {
	ID                   uint       `json:"id"`
	Name                 string     `json:"name"`
	Repository           string     `json:"repository"`
	RepositoryURL        string     `json:"repository_url"`
	ImageTag             string     `json:"image_tag"`
	LastImage            string     `json:"last_image"`
	LastBuildTime        *time.Time `json:"last_build_time"`
	Status               string     `json:"status"`
	Language             string     `json:"language,omitempty"`
	Description          string     `json:"description,omitempty"`
	DeployedEnvironments []string   `json:"deployed_environments,omitempty"`
	IsDeployed           bool       `json:"is_deployed"`
}

// ListAvailableApps retrieves all available apps from Flows
func (c *FlowsClient) ListAvailableApps(ctx context.Context) ([]AvailableApp, error) {
	url := fmt.Sprintf("%s/available-apps", c.baseURL)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// If Flows API is unavailable or returns error, return empty list instead of failing
		// This allows Workloads to gracefully handle when Flows has no data or is down
		return []AvailableApp{}, nil
	}

	var apps []AvailableApp
	if err := json.NewDecoder(resp.Body).Decode(&apps); err != nil {
		// If decode fails, return empty list
		return []AvailableApp{}, nil
	}

	// Ensure we never return nil, always return at least empty slice
	if apps == nil {
		return []AvailableApp{}, nil
	}

	return apps, nil
}
