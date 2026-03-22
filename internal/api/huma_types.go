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

// --- Supabase ---

type SupabaseQueryRequest struct {
	Table string `path:"table" doc:"Table name to query" example:"projects"`
}

type SupabaseQueryResponse struct {
	Body interface{}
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
