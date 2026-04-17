package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/plate-platform/workloads-api/internal/config"
)

type GiteaService struct {
	config config.Gitea
	client *http.Client
}

func NewGiteaService(cfg config.Gitea) *GiteaService {
	return &GiteaService{
		config: cfg,
		client: &http.Client{},
	}
}

func (s *GiteaService) Initialize() error {
	if s.config.URL == "" || s.config.Token == "" {
		fmt.Printf("Gitea not configured (url=%q token set=%v), skipping\n", s.config.URL, s.config.Token != "")
		return nil
	}
	fmt.Printf("Initializing Gitea client for: %s\n", s.config.URL)

	_, err := s.doRequest(context.Background(), http.MethodGet, "/api/v1/user", nil)
	if err != nil {
		return fmt.Errorf("gitea: connection test failed: %w", err)
	}
	fmt.Println("Gitea connection verified")
	return nil
}

// doRequest performs an authenticated request to the Gitea API.
// path must start with /api/v1/...
func (s *GiteaService) doRequest(ctx context.Context, method, path string, body interface{}) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, s.config.URL+path, reqBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "token "+s.config.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gitea request %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("gitea API error %s %s: %s - %s", method, path, resp.Status, string(respBytes))
	}
	return respBytes, nil
}

// CreateRepository creates a new repository in the configured organization.
func (s *GiteaService) CreateRepository(ctx context.Context, name, description string, private bool) (*GiteaRepository, error) {
	path := fmt.Sprintf("/api/v1/orgs/%s/repos", s.config.OrgName)
	payload := map[string]interface{}{
		"name":        name,
		"description": description,
		"private":     private,
		"auto_init":   true,
		"default_branch": "main",
	}

	data, err := s.doRequest(ctx, http.MethodPost, path, payload)
	if err != nil {
		return nil, err
	}

	var repo GiteaRepository
	if err := json.Unmarshal(data, &repo); err != nil {
		return nil, fmt.Errorf("decode repository response: %w", err)
	}
	return &repo, nil
}

// DeleteRepository deletes a repository from the configured organization.
func (s *GiteaService) DeleteRepository(ctx context.Context, name string) error {
	path := fmt.Sprintf("/api/v1/repos/%s/%s", s.config.OrgName, name)
	_, err := s.doRequest(ctx, http.MethodDelete, path, nil)
	return err
}

// GetRepository fetches a repository from the configured organization.
func (s *GiteaService) GetRepository(ctx context.Context, name string) (*GiteaRepository, error) {
	path := fmt.Sprintf("/api/v1/repos/%s/%s", s.config.OrgName, name)
	data, err := s.doRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var repo GiteaRepository
	if err := json.Unmarshal(data, &repo); err != nil {
		return nil, fmt.Errorf("decode repository response: %w", err)
	}
	return &repo, nil
}

// ListRepositories lists repositories in the configured organization.
func (s *GiteaService) ListRepositories(ctx context.Context) ([]GiteaRepository, error) {
	path := fmt.Sprintf("/api/v1/orgs/%s/repos", s.config.OrgName)
	data, err := s.doRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var repos []GiteaRepository
	if err := json.Unmarshal(data, &repos); err != nil {
		return nil, fmt.Errorf("decode repositories response: %w", err)
	}
	return repos, nil
}

// CreateWebhook creates a push webhook for the repository.
func (s *GiteaService) CreateWebhook(ctx context.Context, repoName, webhookURL, secret string) (*GiteaWebhook, error) {
	path := fmt.Sprintf("/api/v1/repos/%s/%s/hooks", s.config.OrgName, repoName)
	payload := map[string]interface{}{
		"type":   "gitea",
		"active": true,
		"events": []string{"push", "pull_request"},
		"config": map[string]string{
			"url":          webhookURL,
			"content_type": "json",
			"secret":       secret,
		},
	}

	data, err := s.doRequest(ctx, http.MethodPost, path, payload)
	if err != nil {
		return nil, err
	}

	var hook GiteaWebhook
	if err := json.Unmarshal(data, &hook); err != nil {
		return nil, fmt.Errorf("decode webhook response: %w", err)
	}
	return &hook, nil
}

// DeleteWebhook deletes a webhook from a repository.
func (s *GiteaService) DeleteWebhook(ctx context.Context, repoName string, webhookID int) error {
	path := fmt.Sprintf("/api/v1/repos/%s/%s/hooks/%d", s.config.OrgName, repoName, webhookID)
	_, err := s.doRequest(ctx, http.MethodDelete, path, nil)
	return err
}

// GetBranches returns branch names for a repository.
func (s *GiteaService) GetBranches(ctx context.Context, repoName string) ([]string, error) {
	path := fmt.Sprintf("/api/v1/repos/%s/%s/branches", s.config.OrgName, repoName)
	data, err := s.doRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var branches []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &branches); err != nil {
		return nil, fmt.Errorf("decode branches response: %w", err)
	}

	names := make([]string, len(branches))
	for i, b := range branches {
		names[i] = b.Name
	}
	return names, nil
}

// GetCommits returns commits for a branch.
func (s *GiteaService) GetCommits(ctx context.Context, repoName, branch string) ([]GiteaCommit, error) {
	path := fmt.Sprintf("/api/v1/repos/%s/%s/commits?sha=%s&limit=20", s.config.OrgName, repoName, branch)
	data, err := s.doRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var result struct {
		Commits []struct {
			SHA    string `json:"sha"`
			Commit struct {
				Message string `json:"message"`
				Author  struct {
					Name string `json:"name"`
					Date string `json:"date"`
				} `json:"author"`
			} `json:"commit"`
		} `json:"commits"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode commits response: %w", err)
	}

	commits := make([]GiteaCommit, len(result.Commits))
	for i, c := range result.Commits {
		commits[i] = GiteaCommit{
			SHA:       c.SHA,
			Message:   c.Commit.Message,
			Author:    c.Commit.Author.Name,
			Timestamp: c.Commit.Author.Date,
		}
	}
	return commits, nil
}

// CreatePullRequest creates a pull request in a repository.
func (s *GiteaService) CreatePullRequest(ctx context.Context, repoName, title, description, sourceBranch, targetBranch string) (*GiteaPullRequest, error) {
	path := fmt.Sprintf("/api/v1/repos/%s/%s/pulls", s.config.OrgName, repoName)
	payload := map[string]interface{}{
		"title": title,
		"body":  description,
		"head":  sourceBranch,
		"base":  targetBranch,
	}

	data, err := s.doRequest(ctx, http.MethodPost, path, payload)
	if err != nil {
		return nil, err
	}

	var pr GiteaPullRequest
	if err := json.Unmarshal(data, &pr); err != nil {
		return nil, fmt.Errorf("decode pull request response: %w", err)
	}
	return &pr, nil
}

// --- Types ---

// GiteaRepository represents a Gitea repository.
type GiteaRepository struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	FullName      string `json:"full_name"`
	Description   string `json:"description"`
	CloneURL      string `json:"clone_url"`
	SSHURL        string `json:"ssh_url"`
	HTMLURL       string `json:"html_url"`
	DefaultBranch string `json:"default_branch"`
	Private       bool   `json:"private"`
	Empty         bool   `json:"empty"`
}

// GiteaWebhook represents a Gitea webhook.
type GiteaWebhook struct {
	ID     int    `json:"id"`
	Type   string `json:"type"`
	Active bool   `json:"active"`
}

// GiteaCommit represents a Gitea commit.
type GiteaCommit struct {
	SHA       string `json:"sha"`
	Message   string `json:"message"`
	Author    string `json:"author"`
	Timestamp string `json:"timestamp"`
}

// GiteaPullRequest represents a Gitea pull request.
type GiteaPullRequest struct {
	ID     int    `json:"id"`
	Number int    `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Author string `json:"user"`
}
