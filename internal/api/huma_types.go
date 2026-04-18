package api

import (
	"github.com/plate-platform/workloads-api/internal/models"
)

// ===== Huma Request/Response Types for automatic OpenAPI generation =====

// --- Generic Types ---

type MessageResponse struct {
	Body struct {
		Message string `json:"message" example:"Operation completed successfully" doc:"Human-readable message"`
	}
}

type ErrorDetail struct {
	Error   string `json:"error" example:"Resource not found" doc:"Error message"`
	Details string `json:"details,omitempty" example:"Additional context" doc:"Additional error details"`
}

// --- Health ---

type HealthResponse struct {
	Body struct {
		Status string `json:"status" example:"healthy" doc:"Service health status"`
	}
}

// --- Projects ---

type ListProjectsRequest struct {
	Environment string `query:"environment" doc:"Filter by environment/namespace name" example:"dev"`
}

type ListProjectsResponse struct {
	Body []ProjectResponse
}

type ProjectResponseWrapper struct {
	Body ProjectResponse
}

type GetProjectRequest struct {
	ID string `path:"id" doc:"Project ID" example:"1"`
}

type CreateProjectRequestBody struct {
	Body models.Project
}

type UpdateProjectRequest struct {
	ID   string `path:"id" doc:"Project ID" example:"1"`
	Body models.Project
}

type DeleteProjectRequest struct {
	ID string `path:"id" doc:"Project ID" example:"1"`
}

// --- Deployments ---

type ListDeploymentsResponse struct {
	Body []DeploymentResponse
}

type DeploymentResponseWrapper struct {
	Body DeploymentResponse
}

type GetDeploymentRequest struct {
	ID string `path:"id" doc:"Deployment ID" example:"1"`
}

type CreateDeploymentRequestBody struct {
	Body models.Deployment
}

type DeleteDeploymentRequest struct {
	ID string `path:"id" doc:"Deployment ID" example:"1"`
}

type DeploymentLogsResponseWrapper struct {
	Body []models.DeploymentLog
}

// --- Applications ---

type ListApplicationsRequest struct {
	Environment string `query:"environment" doc:"Filter by environment/namespace name" example:"dev1"`
	Namespace   string `query:"namespace" doc:"Alias for environment filter" example:"dev1"`
}

type ListApplicationsResponse struct {
	Body []ApplicationResponse
}

// --- Environments ---

type ListEnvironmentsResponse struct {
	Body []EnvironmentResponse
}

type EnvironmentResponseWrapper struct {
	Body EnvironmentResponse
}

type GetEnvironmentRequest struct {
	ID string `path:"id" doc:"Environment ID" example:"1"`
}

type CreateEnvironmentRequestBody struct {
	Body models.Environment
}

type UpdateEnvironmentRequest struct {
	ID   string `path:"id" doc:"Environment ID" example:"1"`
	Body models.Environment
}

// --- Platform Queries ---

type PlatformRequest struct {
	PlatformID string `path:"platformId" doc:"Platform ID from infrastructure service" example:"platform-123"`
}

// --- Namespace Queries ---

type NamespaceRequest struct {
	Namespace string `path:"namespace" doc:"Kubernetes namespace (environment)" example:"dev"`
}

type NamespaceProjectsResponse struct {
	Body struct {
		Namespace string            `json:"namespace" doc:"Kubernetes namespace"`
		Projects  []ProjectResponse `json:"projects" doc:"Projects in this namespace"`
		Total     int               `json:"total" example:"5" doc:"Total count"`
	}
}

type PlatformProjectsResponse struct {
	Body struct {
		PlatformID string            `json:"platform_id" doc:"Platform ID"`
		Projects   []ProjectResponse `json:"projects" doc:"Projects linked to this platform"`
		Total      int               `json:"total" example:"5" doc:"Total count"`
	}
}

type PlatformDeploymentsResponse struct {
	Body struct {
		PlatformID  string               `json:"platform_id" doc:"Platform ID"`
		Deployments []DeploymentResponse `json:"deployments" doc:"Deployments on this platform"`
		Total       int                  `json:"total" example:"10" doc:"Total count"`
	}
}

type PlatformEnvironmentsResponse struct {
	Body struct {
		PlatformID   string                `json:"platform_id" doc:"Platform ID"`
		Environments []EnvironmentResponse `json:"environments" doc:"Environments on this platform"`
		Total        int                   `json:"total" example:"3" doc:"Total count"`
	}
}

type PlatformSummaryResponseWrapper struct {
	Body PlatformSummaryResponse
}

// --- Deploy Action ---

type DeployActionRequest struct {
	Body struct {
		ProjectID     uint              `json:"project_id,omitempty" doc:"Project ID to deploy (for existing project)"`
		EnvironmentID uint              `json:"environment_id,omitempty" doc:"Target environment ID (for existing env)"`
		Version       string            `json:"version,omitempty" doc:"Version to deploy"`
		// Image deployment fields
		Name          string            `json:"name,omitempty" doc:"Deployment name (for image deployment)"`
		Namespace     string            `json:"namespace,omitempty" doc:"Target namespace (for image deployment)"`
		Image         string            `json:"image,omitempty" doc:"Container image (e.g., nginx:latest)"`
		Port          int               `json:"port,omitempty" doc:"Container port" example:"8080"`
		Replicas      int               `json:"replicas,omitempty" doc:"Number of replicas" example:"1"`
		IngressHost   string            `json:"ingress_host,omitempty" doc:"Ingress hostname (e.g., myapp.konsolit.org)"`
		HelmChart     string            `json:"helm_chart,omitempty" doc:"Helm chart path or URL"`
		EnvVars       map[string]string `json:"env_vars,omitempty" doc:"Environment variables"`
		Resources     map[string]string `json:"resources,omitempty" doc:"Resource limits/requests"`
	}
}

type DeployActionResponse struct {
	Body models.Deployment
}

// --- Status ---

type StatusQueryParams struct {
	Env      string `query:"env" doc:"Filter by environment" example:"dev"`
	Detailed string `query:"detailed" doc:"Return detailed status" example:"true"`
}

type StatusResponse struct {
	Body interface{}
}

// --- Dashboard ---

type DashboardStatsResponseWrapper struct {
	Body DashboardStatsResponse
}

type SystemHealthResponseWrapper struct {
	Body SystemHealthResponse
}

// --- App Management ---

type AppNameRequest struct {
	Name string `path:"name" doc:"Application name" example:"my-app"`
}

type AppEnvRequest struct {
	Name string `path:"name" doc:"Application name" example:"my-app"`
	Env  string `query:"env" doc:"Target environment (required)" example:"dev"`
}

type AppStatusResponse struct {
	Body struct {
		Application  string                 `json:"application" doc:"Application name"`
		Environments map[string]interface{} `json:"environments" doc:"Status per environment"`
	}
}

type ScaleRequest struct {
	Name string `path:"name" doc:"Application name" example:"my-app"`
	Env  string `query:"env" doc:"Target environment" example:"dev"`
	Body struct {
		Replicas int32 `json:"replicas" doc:"Number of replicas"`
	}
}

// --- Low-level Deployment Management ---

type DeploymentManageRequest struct {
	Namespace string `path:"namespace" doc:"Kubernetes namespace" example:"dev"`
	Name      string `path:"name" doc:"Deployment name" example:"my-deployment"`
}

type DeploymentScaleRequest struct {
	Namespace string `path:"namespace" doc:"Kubernetes namespace" example:"dev"`
	Name      string `path:"name" doc:"Deployment name" example:"my-deployment"`
	Body      struct {
		Replicas int32 `json:"replicas" doc:"Number of replicas"`
	}
}

type DeploymentStartRequest struct {
	Namespace string `path:"namespace" doc:"Kubernetes namespace" example:"dev"`
	Name      string `path:"name" doc:"Deployment name" example:"my-deployment"`
	Body      struct {
		Replicas int32 `json:"replicas,omitempty" doc:"Initial replicas (default: 1)"`
	}
}

type DeploymentStatusResponse struct {
	Body interface{}
}

// --- Templates ---

type ListTemplatesResponse struct {
	Body []TemplateResponse
}

type TemplateResponse struct {
	ID              string                   `json:"id" example:"spring-boot" doc:"Template ID"`
	Name            string                   `json:"name" example:"Spring Boot" doc:"Template display name"`
	Description     string                   `json:"description" doc:"Template description"`
	Runtime         string                   `json:"runtime" example:"java" doc:"Runtime platform"`
	Framework       string                   `json:"framework" example:"spring-boot" doc:"Framework identifier"`
	Version         string                   `json:"version" example:"1.0.0" doc:"Template version"`
	Defaults        TemplateDefaultsResponse `json:"defaults" doc:"Default configuration values"`
	RequiredEnvVars []string                 `json:"requiredEnvVars" doc:"Required environment variables"`
	OptionalEnvVars []string                 `json:"optionalEnvVars" doc:"Optional environment variables"`
}

type TemplateDefaultsResponse struct {
	Replicas           int    `json:"replicas" example:"2" doc:"Default replica count"`
	ServicePort        int    `json:"servicePort" example:"8080" doc:"Default service port"`
	CPULimit           string `json:"cpuLimit" example:"1000m" doc:"CPU limit"`
	CPURequest         string `json:"cpuRequest" example:"500m" doc:"CPU request"`
	MemoryLimit        string `json:"memoryLimit" example:"1Gi" doc:"Memory limit"`
	MemoryRequest      string `json:"memoryRequest" example:"512Mi" doc:"Memory request"`
	AutoscalingEnabled bool   `json:"autoscalingEnabled" example:"true" doc:"Enable autoscaling"`
	MinReplicas        int    `json:"minReplicas" example:"2" doc:"Minimum replicas for autoscaling"`
	MaxReplicas        int    `json:"maxReplicas" example:"10" doc:"Maximum replicas for autoscaling"`
	IngressEnabled     bool   `json:"ingressEnabled" example:"true" doc:"Enable ingress"`
}

type GetTemplateRequest struct {
	ID string `path:"id" doc:"Template ID" example:"spring-boot"`
}

type TemplateResponseWrapper struct {
	Body TemplateResponse
}

// --- GitHub Repository Import ---

type ImportRepositoryRequest struct {
	Body struct {
		RepositoryURL string `json:"repository_url" example:"https://github.com/owner/repo" doc:"GitHub repository URL"`
		AppName       string `json:"app_name,omitempty" example:"my-app" doc:"Application name (auto-detected if not provided)"`
	}
}

type ImportRepositoryResponse struct {
	Body struct {
		Name          string `json:"name" example:"my-app" doc:"Repository name"`
		FullName      string `json:"full_name" example:"owner/my-app" doc:"Full repository name"`
		Description   string `json:"description" doc:"Repository description"`
		Language      string `json:"language" example:"Java" doc:"Primary language"`
		Framework     string `json:"framework" example:"spring-boot" doc:"Detected framework"`
		DefaultBranch string `json:"default_branch" example:"main" doc:"Default branch"`
		Private       bool   `json:"private" example:"false" doc:"Is private repository"`
		Message       string `json:"message" doc:"Import status message"`
	}
}

// --- Project Onboarding ---

type OnboardProjectRequest struct {
	Body struct {
		RepositoryURL   string            `json:"repository_url" example:"https://github.com/owner/repo" doc:"GitHub repository URL"`
		AppName         string            `json:"app_name,omitempty" example:"my-app" doc:"Application name (defaults to repo name)"`
		Namespace       string            `json:"namespace,omitempty" example:"dev" doc:"Target namespace (defaults to 'dev')"`
		TemplateID      string            `json:"template_id,omitempty" example:"spring-boot" doc:"Template to use (auto-detected if not provided)"`
		ImageRepository string            `json:"image_repository" example:"harbor.example.com/myapp" doc:"Container image repository"`
		ImageTag        string            `json:"image_tag,omitempty" example:"latest" doc:"Container image tag"`
		EnvVars         map[string]string `json:"env_vars,omitempty" doc:"Environment variables"`
		IngressHost     string            `json:"ingress_host,omitempty" example:"myapp.example.com" doc:"Ingress hostname"`
		AutoDetect      bool              `json:"auto_detect,omitempty" example:"true" doc:"Auto-detect framework"`
	}
}

type OnboardProjectResponse struct {
	Body struct {
		AppName     string `json:"app_name" example:"my-app" doc:"Application name"`
		Namespace   string `json:"namespace" example:"dev" doc:"Deployment namespace"`
		Framework   string `json:"framework" example:"spring-boot" doc:"Detected/used framework"`
		ChartPath   string `json:"chart_path" doc:"Generated Helm chart path"`
		ReleaseName string `json:"release_name" example:"my-app" doc:"Helm release name"`
		Status      string `json:"status" example:"success" doc:"Onboarding status"`
		Message     string `json:"message" doc:"Status message"`
	}
}

// --- AI Agent Integration ---

type AIAgentOnboardRequest struct {
	Body struct {
		RepositoryURL string            `json:"repository_url" example:"https://github.com/owner/repo" doc:"GitHub repository URL"`
		Namespace     string            `json:"namespace,omitempty" example:"dev" doc:"Target namespace"`
		Instructions  string            `json:"instructions,omitempty" doc:"Additional instructions for the AI agent"`
		EnvVars       map[string]string `json:"env_vars,omitempty" doc:"Environment variables"`
	}
}

type AIAgentOnboardResponse struct {
	Body struct {
		JobID   string `json:"job_id" example:"job-12345" doc:"Onboarding job ID"`
		Status  string `json:"status" example:"processing" doc:"Job status"`
		Message string `json:"message" doc:"Status message"`
	}
}

// --- Onboarded Projects Query ---

type OnboardedProject struct {
	AppName         string            `json:"app_name" example:"my-app" doc:"Application name"`
	Namespace       string            `json:"namespace" example:"dev" doc:"Namespace"`
	RepositoryURL   string            `json:"repository_url" example:"https://github.com/owner/repo" doc:"GitHub repository URL"`
	TemplateID      string            `json:"template_id" example:"spring-boot" doc:"Helm template used"`
	ImageRepository string            `json:"image_repository" example:"harbor.io/myapp" doc:"Container image repository"`
	ImageTag        string            `json:"image_tag" example:"latest" doc:"Container image tag"`
	IngressHost     string            `json:"ingress_host,omitempty" example:"myapp.example.com" doc:"Ingress hostname"`
	OnboardedAt     string            `json:"onboarded_at" example:"2024-01-01T00:00:00Z" doc:"Onboarding timestamp"`
	EnvVars         map[string]string `json:"env_vars,omitempty" doc:"Environment variables"`
}

type ListOnboardedProjectsRequest struct {
	Namespace string `query:"namespace" doc:"Filter by namespace (optional)" example:"dev"`
}

type ListOnboardedProjectsResponse struct {
	Body struct {
		Projects []OnboardedProject `json:"projects" doc:"List of onboarded projects"`
	}
}

type GetOnboardedProjectRequest struct {
	Namespace string `path:"namespace" doc:"Kubernetes namespace" example:"dev"`
	Name      string `path:"name" doc:"Application name" example:"my-app"`
}

type GetOnboardedProjectResponse struct {
	Body OnboardedProject
}
