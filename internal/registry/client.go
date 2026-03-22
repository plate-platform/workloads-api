package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/plate-platform/workloads-api/internal/config"
	"github.com/plate-platform/workloads-api/internal/models"
)

// Client defines the interface for interacting with container registries
type Client interface {
	// SearchImages searches for images in the registry matching the query
	SearchImages(ctx context.Context, query string) ([]string, error)
	
	// ListTags lists all tags for a given image
	ListTags(ctx context.Context, imageName string) ([]string, error)
}

// NewClient creates a registry client based on the registry type
func NewClient(registry *models.ImageRegistry, cfg *config.Config) (Client, error) {
	switch registry.Type {
	case "docker-hub":
		if !cfg.Registries.DockerHub.Enabled {
			return nil, fmt.Errorf("docker-hub registry type is disabled in configuration")
		}
		return NewDockerHubClient(registry, cfg.Registries.DockerHub), nil
	case "ecr", "gcr", "harbor", "private":
		// Check if type is in supported types
		supported := false
		for _, t := range cfg.Registries.SupportedTypes {
			if t == registry.Type {
				supported = true
				break
			}
		}
		if !supported {
			return nil, fmt.Errorf("registry type %s is not in supported types configuration", registry.Type)
		}
		return nil, fmt.Errorf("registry type %s is not yet implemented", registry.Type)
	default:
		return nil, fmt.Errorf("unknown registry type: %s", registry.Type)
	}
}

// DockerHubClient implements the Client interface for Docker Hub
type DockerHubClient struct {
	registry *models.ImageRegistry
	config   config.DockerHubConfig
	username string
	baseURL  string
}

// NewDockerHubClient creates a new Docker Hub registry client
func NewDockerHubClient(registry *models.ImageRegistry, cfg config.DockerHubConfig) *DockerHubClient {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://hub.docker.com/v2"
	}
	
	return &DockerHubClient{
		registry: registry,
		config:   cfg,
		username: registry.Username,
		baseURL:  baseURL,
	}
}

// SearchImages searches for Docker Hub repositories
func (c *DockerHubClient) SearchImages(ctx context.Context, query string) ([]string, error) {
	if query == "" || len(query) < 2 {
		return []string{}, nil
	}

	images := []string{}
	queryLower := strings.ToLower(query)

	// First, try to get user's own repositories if username is configured
	if c.username != "" {
		userRepos, err := c.getUserRepositories(ctx, queryLower)
		if err == nil {
			images = append(images, userRepos...)
		}
	}

	// Also search public Docker Hub repositories
	publicRepos, err := c.searchPublicRepositories(ctx, query)
	if err == nil {
		// Add public repos, avoiding duplicates
		for _, repo := range publicRepos {
			if !contains(images, repo) {
				images = append(images, repo)
			}
		}
	}

	return images, nil
}

// getUserRepositories fetches repositories owned by the configured user
func (c *DockerHubClient) getUserRepositories(ctx context.Context, query string) ([]string, error) {
	repoURL := fmt.Sprintf("%s/repositories/%s/?page_size=100", c.baseURL, url.PathEscape(c.username))
	
	resp, err := http.Get(repoURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user repositories: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Results []struct {
			Name      string `json:"name"`
			Namespace string `json:"namespace"`
		} `json:"results"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	images := []string{}
	for _, repo := range result.Results {
		repoName := fmt.Sprintf("%s/%s", repo.Namespace, repo.Name)
		// Filter by query
		if strings.Contains(strings.ToLower(repoName), query) {
			images = append(images, repoName)
		}
	}

	return images, nil
}

// searchPublicRepositories searches Docker Hub's public registry
func (c *DockerHubClient) searchPublicRepositories(ctx context.Context, query string) ([]string, error) {
	searchURL := fmt.Sprintf("%s/search/repositories/?query=%s&page_size=25", c.baseURL, url.QueryEscape(query))
	
	resp, err := http.Get(searchURL)
	if err != nil {
		return nil, fmt.Errorf("failed to search repositories: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Results []struct {
			RepoName string `json:"repo_name"`
		} `json:"results"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	images := []string{}
	for _, repo := range result.Results {
		images = append(images, repo.RepoName)
	}

	return images, nil
}

// ListTags lists all tags for a given Docker Hub image
func (c *DockerHubClient) ListTags(ctx context.Context, imageName string) ([]string, error) {
	// TODO: Implement tag listing
	// URL format: https://hub.docker.com/v2/repositories/{namespace}/{repo}/tags/?page_size=100
	return []string{}, fmt.Errorf("not implemented yet")
}

// Helper function to check if slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
