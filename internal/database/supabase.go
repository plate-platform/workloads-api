package database

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/plate-platform/workloads-api/internal/config"
	"github.com/plate-platform/workloads-api/internal/models"
)

// SupabaseClient handles all Supabase REST API interactions
type SupabaseClient struct {
	baseURL    string
	anonKey    string
	serviceKey string
	httpClient *http.Client
}

// NewSupabaseClient creates a new Supabase client instance
func NewSupabaseClient(cfg config.Supabase) (*SupabaseClient, error) {
	if cfg.URL == "" {
		return nil, fmt.Errorf("supabase URL is required")
	}
	if cfg.ServiceKey == "" && cfg.AnonKey == "" {
		return nil, fmt.Errorf("supabase service_key or anon_key is required")
	}

	return &SupabaseClient{
		baseURL:    cfg.URL,
		anonKey:    cfg.AnonKey,
		serviceKey: cfg.ServiceKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// getAuthKey returns the appropriate auth key (prefer service key for server operations)
func (c *SupabaseClient) getAuthKey() string {
	if c.serviceKey != "" {
		return c.serviceKey
	}
	return c.anonKey
}

// makeRequest performs an HTTP request to the Supabase REST API
func (c *SupabaseClient) makeRequest(method, endpoint string, body interface{}) (*http.Response, error) {
	url := fmt.Sprintf("%s/rest/v1/%s", c.baseURL, endpoint)

	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("apikey", c.getAuthKey())
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.getAuthKey()))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=representation")

	return c.httpClient.Do(req)
}

// ===== Project Operations =====

// ListProjects retrieves all projects from Supabase
func (c *SupabaseClient) ListProjects() ([]models.Project, error) {
	resp, err := c.makeRequest("GET", "projects?select=*", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list projects: %s - %s", resp.Status, string(body))
	}

	var projects []models.Project
	if err := json.NewDecoder(resp.Body).Decode(&projects); err != nil {
		return nil, fmt.Errorf("failed to decode projects: %w", err)
	}

	return projects, nil
}

// GetProject retrieves a single project by ID
func (c *SupabaseClient) GetProject(id uint) (*models.Project, error) {
	endpoint := fmt.Sprintf("projects?id=eq.%d&select=*", id)
	resp, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get project: %s - %s", resp.Status, string(body))
	}

	var projects []models.Project
	if err := json.NewDecoder(resp.Body).Decode(&projects); err != nil {
		return nil, fmt.Errorf("failed to decode project: %w", err)
	}

	if len(projects) == 0 {
		return nil, fmt.Errorf("project not found")
	}

	return &projects[0], nil
}

// CreateProject creates a new project in Supabase
func (c *SupabaseClient) CreateProject(project *models.Project) error {
	resp, err := c.makeRequest("POST", "projects", project)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to create project: %s - %s", resp.Status, string(body))
	}

	var created []models.Project
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		return fmt.Errorf("failed to decode created project: %w", err)
	}

	if len(created) > 0 {
		*project = created[0]
	}

	return nil
}

// UpdateProject updates an existing project in Supabase
func (c *SupabaseClient) UpdateProject(project *models.Project) error {
	endpoint := fmt.Sprintf("projects?id=eq.%d", project.ID)
	resp, err := c.makeRequest("PATCH", endpoint, project)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to update project: %s - %s", resp.Status, string(body))
	}

	return nil
}

// DeleteProject deletes a project from Supabase
func (c *SupabaseClient) DeleteProject(id uint) error {
	endpoint := fmt.Sprintf("projects?id=eq.%d", id)
	resp, err := c.makeRequest("DELETE", endpoint, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete project: %s - %s", resp.Status, string(body))
	}

	return nil
}

// ===== Environment Operations =====

// ListEnvironments retrieves all environments from Supabase
func (c *SupabaseClient) ListEnvironments() ([]models.Environment, error) {
	resp, err := c.makeRequest("GET", "environments?select=*", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list environments: %s - %s", resp.Status, string(body))
	}

	var environments []models.Environment
	if err := json.NewDecoder(resp.Body).Decode(&environments); err != nil {
		return nil, fmt.Errorf("failed to decode environments: %w", err)
	}

	return environments, nil
}

// GetEnvironment retrieves a single environment by ID
func (c *SupabaseClient) GetEnvironment(id uint) (*models.Environment, error) {
	endpoint := fmt.Sprintf("environments?id=eq.%d&select=*", id)
	resp, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get environment: %s - %s", resp.Status, string(body))
	}

	var environments []models.Environment
	if err := json.NewDecoder(resp.Body).Decode(&environments); err != nil {
		return nil, fmt.Errorf("failed to decode environment: %w", err)
	}

	if len(environments) == 0 {
		return nil, fmt.Errorf("environment not found")
	}

	return &environments[0], nil
}

// CreateEnvironment creates a new environment in Supabase
func (c *SupabaseClient) CreateEnvironment(env *models.Environment) error {
	resp, err := c.makeRequest("POST", "environments", env)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to create environment: %s - %s", resp.Status, string(body))
	}

	var created []models.Environment
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		return fmt.Errorf("failed to decode created environment: %w", err)
	}

	if len(created) > 0 {
		*env = created[0]
	}

	return nil
}

// UpdateEnvironment updates an existing environment in Supabase
func (c *SupabaseClient) UpdateEnvironment(env *models.Environment) error {
	endpoint := fmt.Sprintf("environments?id=eq.%d", env.ID)
	resp, err := c.makeRequest("PATCH", endpoint, env)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to update environment: %s - %s", resp.Status, string(body))
	}

	return nil
}

// ===== Deployment Operations =====

// ListDeployments retrieves all deployments from Supabase
func (c *SupabaseClient) ListDeployments() ([]models.Deployment, error) {
	resp, err := c.makeRequest("GET", "deployments?select=*,project:projects(*),environment:environments(*)", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list deployments: %s - %s", resp.Status, string(body))
	}

	var deployments []models.Deployment
	if err := json.NewDecoder(resp.Body).Decode(&deployments); err != nil {
		return nil, fmt.Errorf("failed to decode deployments: %w", err)
	}

	return deployments, nil
}

// GetDeployment retrieves a single deployment by ID
func (c *SupabaseClient) GetDeployment(id uint) (*models.Deployment, error) {
	endpoint := fmt.Sprintf("deployments?id=eq.%d&select=*,project:projects(*),environment:environments(*)", id)
	resp, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get deployment: %s - %s", resp.Status, string(body))
	}

	var deployments []models.Deployment
	if err := json.NewDecoder(resp.Body).Decode(&deployments); err != nil {
		return nil, fmt.Errorf("failed to decode deployment: %w", err)
	}

	if len(deployments) == 0 {
		return nil, fmt.Errorf("deployment not found")
	}

	return &deployments[0], nil
}

// CreateDeployment creates a new deployment in Supabase
func (c *SupabaseClient) CreateDeployment(deployment *models.Deployment) error {
	resp, err := c.makeRequest("POST", "deployments", deployment)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to create deployment: %s - %s", resp.Status, string(body))
	}

	var created []models.Deployment
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		return fmt.Errorf("failed to decode created deployment: %w", err)
	}

	if len(created) > 0 {
		*deployment = created[0]
	}

	return nil
}

// UpdateDeployment updates an existing deployment in Supabase
func (c *SupabaseClient) UpdateDeployment(deployment *models.Deployment) error {
	endpoint := fmt.Sprintf("deployments?id=eq.%d", deployment.ID)
	resp, err := c.makeRequest("PATCH", endpoint, deployment)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to update deployment: %s - %s", resp.Status, string(body))
	}

	return nil
}

// DeleteDeployment deletes a deployment from Supabase
func (c *SupabaseClient) DeleteDeployment(id uint) error {
	endpoint := fmt.Sprintf("deployments?id=eq.%d", id)
	resp, err := c.makeRequest("DELETE", endpoint, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete deployment: %s - %s", resp.Status, string(body))
	}

	return nil
}

// ===== Deployment Log Operations =====

// ListDeploymentLogs retrieves all logs for a specific deployment
func (c *SupabaseClient) ListDeploymentLogs(deploymentID uint) ([]models.DeploymentLog, error) {
	endpoint := fmt.Sprintf("deployment_logs?deployment_id=eq.%d&select=*&order=timestamp.asc", deploymentID)
	resp, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list deployment logs: %s - %s", resp.Status, string(body))
	}

	var logs []models.DeploymentLog
	if err := json.NewDecoder(resp.Body).Decode(&logs); err != nil {
		return nil, fmt.Errorf("failed to decode deployment logs: %w", err)
	}

	return logs, nil
}

// CreateDeploymentLog creates a new deployment log entry in Supabase
func (c *SupabaseClient) CreateDeploymentLog(log *models.DeploymentLog) error {
	resp, err := c.makeRequest("POST", "deployment_logs", log)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to create deployment log: %s - %s", resp.Status, string(body))
	}

	return nil
}

// ===== Repository Operations =====

// ListRepositories retrieves all repositories from Supabase
func (c *SupabaseClient) ListRepositories() ([]models.Repository, error) {
	resp, err := c.makeRequest("GET", "repositories?select=*,project:projects(*)", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list repositories: %s - %s", resp.Status, string(body))
	}

	var repositories []models.Repository
	if err := json.NewDecoder(resp.Body).Decode(&repositories); err != nil {
		return nil, fmt.Errorf("failed to decode repositories: %w", err)
	}

	return repositories, nil
}

// GetRepositoryByProjectID retrieves a repository by project ID
func (c *SupabaseClient) GetRepositoryByProjectID(projectID uint) (*models.Repository, error) {
	endpoint := fmt.Sprintf("repositories?project_id=eq.%d&select=*", projectID)
	resp, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get repository: %s - %s", resp.Status, string(body))
	}

	var repositories []models.Repository
	if err := json.NewDecoder(resp.Body).Decode(&repositories); err != nil {
		return nil, fmt.Errorf("failed to decode repository: %w", err)
	}

	if len(repositories) == 0 {
		return nil, fmt.Errorf("repository not found")
	}

	return &repositories[0], nil
}

// CreateRepository creates a new repository in Supabase
func (c *SupabaseClient) CreateRepository(repo *models.Repository) error {
	resp, err := c.makeRequest("POST", "repositories", repo)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to create repository: %s - %s", resp.Status, string(body))
	}

	var created []models.Repository
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		return fmt.Errorf("failed to decode created repository: %w", err)
	}

	if len(created) > 0 {
		*repo = created[0]
	}

	return nil
}

// ===== Dashboard/Stats Operations =====

// DashboardStats holds aggregated statistics for the dashboard
type DashboardStats struct {
	TotalProjects      int64 `json:"total_projects"`
	TotalDeployments   int64 `json:"total_deployments"`
	ActiveDeployments  int64 `json:"active_deployments"`
	SuccessDeployments int64 `json:"success_deployments"`
	FailedDeployments  int64 `json:"failed_deployments"`
	TotalEnvironments  int64 `json:"total_environments"`
}

// GetDashboardStats retrieves aggregated statistics for the dashboard
func (c *SupabaseClient) GetDashboardStats() (*DashboardStats, error) {
	stats := &DashboardStats{}

	// Get project count
	projects, err := c.ListProjects()
	if err != nil {
		return nil, fmt.Errorf("failed to get project count: %w", err)
	}
	stats.TotalProjects = int64(len(projects))

	// Get deployments and calculate stats
	deployments, err := c.ListDeployments()
	if err != nil {
		return nil, fmt.Errorf("failed to get deployment stats: %w", err)
	}
	stats.TotalDeployments = int64(len(deployments))

	for _, d := range deployments {
		switch d.Status {
		case "running":
			stats.ActiveDeployments++
		case "success":
			stats.SuccessDeployments++
		case "failed":
			stats.FailedDeployments++
		}
	}

	// Get environment count
	environments, err := c.ListEnvironments()
	if err != nil {
		return nil, fmt.Errorf("failed to get environment count: %w", err)
	}
	stats.TotalEnvironments = int64(len(environments))

	return stats, nil
}

// ===== Health Check =====

// Ping checks if Supabase is reachable
func (c *SupabaseClient) Ping() error {
	resp, err := c.makeRequest("GET", "?", nil)
	if err != nil {
		return fmt.Errorf("failed to ping supabase: %w", err)
	}
	defer resp.Body.Close()

	// Accept any successful response
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	body, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("supabase ping failed: %s - %s", resp.Status, string(body))
}

// ===== Generic Query Operations =====

// QueryTable performs a generic query on any Supabase table
// This allows the UI to fetch any data from Supabase tables
func (c *SupabaseClient) QueryTable(table string, queryParams map[string][]string) (interface{}, error) {
	// Build query string from params
	endpoint := table + "?"
	for key, values := range queryParams {
		for _, value := range values {
			endpoint += key + "=" + value + "&"
		}
	}

	resp, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to query table %s: %s - %s", table, resp.Status, string(body))
	}

	var result interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

// InsertIntoTable inserts data into any Supabase table
func (c *SupabaseClient) InsertIntoTable(table string, data interface{}) (interface{}, error) {
	resp, err := c.makeRequest("POST", table, data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to insert into table %s: %s - %s", table, resp.Status, string(body))
	}

	var result interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

// UpdateTable updates data in any Supabase table with a filter
func (c *SupabaseClient) UpdateTable(table string, filter string, data interface{}) (interface{}, error) {
	endpoint := table + "?" + filter
	resp, err := c.makeRequest("PATCH", endpoint, data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to update table %s: %s - %s", table, resp.Status, string(body))
	}

	var result interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

// DeleteFromTable deletes data from any Supabase table with a filter
func (c *SupabaseClient) DeleteFromTable(table string, filter string) error {
	endpoint := table + "?" + filter
	resp, err := c.makeRequest("DELETE", endpoint, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete from table %s: %s - %s", table, resp.Status, string(body))
	}

	return nil
}
