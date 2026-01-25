package api

import "time"

// Developer-friendly response structures that hide infrastructure complexity

type ProjectResponse struct {
	ID           uint     `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Repository   string   `json:"repository"`
	Runtime      string   `json:"runtime"`
	Status       string   `json:"status"`
	LastDeploy   string   `json:"last_deploy"`
	Environments []string `json:"environments"`
	
	// Deployment method indicates how this app was deployed
	// Values: "jenkins", "github-actions", "gitlab-ci", "argocd", "flux", "manual"
	// "manual" means deployed via kubectl/helm directly without CI/CD pipeline
	DeploymentMethod string `json:"deployment_method"`
	
	// Replica information for detailed status
	Replicas      int32 `json:"replicas,omitempty"`
	ReadyReplicas int32 `json:"ready_replicas,omitempty"`
	
	// Platform association
	PlatformID   string   `json:"platform_id,omitempty"`
	PlatformName string   `json:"platform_name,omitempty"`
	
	CreatedAt   time.Time `json:"created_at"`
}

type DeploymentResponse struct {
	ID                uint   `json:"id"`
	Application       string `json:"application"`
	Environment       string `json:"environment"`
	Version           string `json:"version"`
	Status            string `json:"status"`
	URL               string `json:"url,omitempty"`
	DeployedAt        string `json:"deployed_at"`
	Duration          string `json:"duration,omitempty"`
	DesiredReplicas   int32  `json:"desired_replicas"`
	ReadyReplicas     int32  `json:"ready_replicas"`
	AvailableReplicas int32  `json:"available_replicas"`
	
	// Deployment method indicates how this was deployed
	// Values: "jenkins", "github-actions", "gitlab-ci", "argocd", "flux", "helm", "manual"
	DeploymentMethod string `json:"deployment_method"`
	
	// Platform association
	PlatformID   string `json:"platform_id,omitempty"`
	PlatformName string `json:"platform_name,omitempty"`
}

type EnvironmentResponse struct {
	ID     uint   `json:"id"`
	Name   string `json:"name"`
	Type   string `json:"type"` // development, staging, production
	Region string `json:"region"`
	Status string `json:"status"`
	
	// Platform association
	PlatformID   string `json:"platform_id,omitempty"`
	PlatformName string `json:"platform_name,omitempty"`
}

// ApplicationResponse represents an application deployment in a specific environment
type ApplicationResponse struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Environment  string `json:"environment"`
	Namespace    string `json:"namespace"`
	Image        string `json:"image"`
	Status       string `json:"status"`
	Runtime      string `json:"runtime"`
	Replicas     int32  `json:"replicas"`
	ReadyReplicas int32 `json:"ready_replicas"`
	Version      string `json:"version"`
	LastDeploy   string `json:"last_deploy"`
	
	// Deployment method
	DeploymentMethod string `json:"deployment_method"`
}

// PlatformSummaryResponse provides a summary of resources linked to a platform
// This enables the hierarchical view: Platform -> Apps/Deployments/Environments
type PlatformSummaryResponse struct {
	PlatformID       string `json:"platform_id"`
	PlatformName     string `json:"platform_name"`
	TotalProjects    int    `json:"total_projects"`
	TotalDeployments int    `json:"total_deployments"`
	TotalEnvironments int   `json:"total_environments"`
	ActiveDeployments int   `json:"active_deployments"`
	FailedDeployments int   `json:"failed_deployments"`
	
	// Quick access lists (limited to top items)
	RecentProjects    []ProjectResponse    `json:"recent_projects,omitempty"`
	RecentDeployments []DeploymentResponse `json:"recent_deployments,omitempty"`
}

type ApplicationStatusResponse struct {
	Application string `json:"application"`
	Environment string `json:"environment"`
	Status      string `json:"status"`
	Health      string `json:"health"`
	URL         string `json:"url,omitempty"`
	Version     string `json:"version"`
	Uptime      string `json:"uptime"`
	LastUpdate  string `json:"last_update"`
}

type DetailedStatusResponse struct {
	Environment  string                      `json:"environment"`
	Region       string                      `json:"region"`
	Status       string                      `json:"status"`
	Applications []ApplicationStatusResponse `json:"applications"`
	LastUpdate   string                      `json:"last_update"`
}

type BuildLogResponse struct {
	Timestamp string `json:"timestamp"`
	Stage     string `json:"stage"`
	Message   string `json:"message"`
	Level     string `json:"level"`
}

type DeploymentLogsResponse struct {
	Application string             `json:"application"`
	Environment string             `json:"environment"`
	Logs        []BuildLogResponse `json:"logs"`
}

// DashboardStatsResponse contains aggregated statistics for the UI dashboard
type DashboardStatsResponse struct {
	TotalProjects      int64   `json:"total_projects"`
	TotalDeployments   int64   `json:"total_deployments"`
	ActiveDeployments  int64   `json:"active_deployments"`
	SuccessDeployments int64   `json:"success_deployments"`
	FailedDeployments  int64   `json:"failed_deployments"`
	TotalEnvironments  int64   `json:"total_environments"`
	HealthyServices    int64   `json:"healthy_services"`
	TotalServices      int64   `json:"total_services"`
	AvgDeployTime      string  `json:"avg_deploy_time"`
	SuccessRate        float64 `json:"success_rate"`
}

// SystemHealthResponse contains system health information
type SystemHealthResponse struct {
	DeploymentEngine string `json:"deployment_engine"`
	GitRepository    string `json:"git_repository"`
	BuildPipeline    string `json:"build_pipeline"`
	Monitoring       string `json:"monitoring"`
	LoadBalancer     string `json:"load_balancer"`
	Supabase         string `json:"supabase,omitempty"`
}