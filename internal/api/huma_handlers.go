package api

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/plate-platform/workloads-api/internal/models"
	"github.com/plate-platform/workloads-api/internal/services"
	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// getManagedNamespaces returns a list of namespace names that have the plate.io/managed=true label
func (s *Server) getManagedNamespaces(ctx context.Context) ([]string, error) {
	nsList, err := s.services.Kubernetes.GetClientset().CoreV1().Namespaces().List(ctx, metav1.ListOptions{
		LabelSelector: "plate.io/managed=true",
	})
	if err != nil {
		return nil, err
	}

	namespaces := []string{}
	for _, ns := range nsList.Items {
		namespaces = append(namespaces, ns.Name)
	}
	return namespaces, nil
}

// detectDeploymentMethod checks labels and annotations to determine how an application was deployed
// Returns: "jenkins", "github-actions", "gitlab-ci", "circleci", "argocd", "flux", "helm", or "manual"
func detectDeploymentMethod(labels map[string]string, annotations map[string]string) string {
	// Check common CI/CD labels
	// Priority order: plate.io/cicd > cicd > deployed-by > app.kubernetes.io/managed-by

	// Check plate.io specific label first
	if cicd, ok := labels["plate.io/cicd"]; ok {
		return normalizeCICDName(cicd)
	}

	// Check generic cicd label
	if cicd, ok := labels["cicd"]; ok {
		return normalizeCICDName(cicd)
	}

	// Check deployed-by label (common convention)
	if deployedBy, ok := labels["deployed-by"]; ok {
		return normalizeCICDName(deployedBy)
	}

	// Check app.kubernetes.io/managed-by (Kubernetes standard label)
	if managedBy, ok := labels["app.kubernetes.io/managed-by"]; ok {
		normalized := normalizeCICDName(managedBy)
		if normalized != "manual" {
			return normalized
		}
	}

	// Check annotations as fallback
	if annotations != nil {
		// Check for ArgoCD annotations
		if _, ok := annotations["argocd.argoproj.io/sync-wave"]; ok {
			return "argocd"
		}
		if _, ok := annotations["argocd.argoproj.io/hook"]; ok {
			return "argocd"
		}

		// Check for Flux annotations
		if _, ok := annotations["fluxcd.io/sync-checksum"]; ok {
			return "flux"
		}
		if _, ok := annotations["kustomize.toolkit.fluxcd.io/checksum"]; ok {
			return "flux"
		}

		// Check for GitHub Actions annotation
		if _, ok := annotations["github.com/run-id"]; ok {
			return "github-actions"
		}

		// Check meta.helm.sh/release-name for Helm-based deployments
		if _, ok := annotations["meta.helm.sh/release-name"]; ok {
			// Helm was used, but we don't know if it was via CI/CD or manual
			// Check if there's additional context
			if labels["app.kubernetes.io/managed-by"] == "Helm" {
				return "helm"
			}
		}
	}

	// No CI/CD labels found - this was deployed manually (kubectl apply, helm install from CLI, etc.)
	return "manual"
}

// normalizeCICDName normalizes CI/CD system names to a consistent format
func normalizeCICDName(name string) string {
	lower := strings.ToLower(strings.TrimSpace(name))

	switch {
	case strings.Contains(lower, "jenkins"):
		return "jenkins"
	case strings.Contains(lower, "github") || strings.Contains(lower, "gh-actions"):
		return "github-actions"
	case strings.Contains(lower, "gitlab"):
		return "gitlab-ci"
	case strings.Contains(lower, "circle"):
		return "circleci"
	case strings.Contains(lower, "azure") || strings.Contains(lower, "ado"):
		return "azure-devops"
	case strings.Contains(lower, "argo"):
		return "argocd"
	case strings.Contains(lower, "flux"):
		return "flux"
	case strings.Contains(lower, "helm"):
		return "helm"
	case strings.Contains(lower, "tekton"):
		return "tekton"
	case strings.Contains(lower, "spinnaker"):
		return "spinnaker"
	default:
		// If there's a value but we don't recognize it, return it as-is
		if lower != "" {
			return lower
		}
		return "manual"
	}
}

// ===== Health =====

func (s *Server) HumaHealthCheck(ctx context.Context, input *struct{}) (*HealthResponse, error) {
	return &HealthResponse{
		Body: struct {
			Status string `json:"status" example:"healthy" doc:"Service health status"`
		}{Status: "healthy"},
	}, nil
}

// ===== Projects =====

func (s *Server) HumaListProjects(ctx context.Context, input *ListProjectsRequest) (*ListProjectsResponse, error) {
	var plateNamespaces []string
	var err error

	// If environment filter is provided, only query that namespace
	if input.Environment != "" {
		plateNamespaces = []string{input.Environment}
	} else {
		plateNamespaces, err = s.getManagedNamespaces(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("Failed to get managed namespaces")
		}
	}

	applicationMap := make(map[string]*ProjectResponse)

	for _, namespace := range plateNamespaces {
		plateDeployments, err := s.services.Kubernetes.GetClientset().AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{
			LabelSelector: "plate.io/managed=true",
		})
		if err != nil {
			continue
		}

		allDeployments, err := s.services.Kubernetes.GetClientset().AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
		if err != nil {
			continue
		}

		var deployments []appsv1.Deployment
		deployments = append(deployments, plateDeployments.Items...)

		for _, deployment := range allDeployments.Items {
			isPlateManaged := false
			for _, plateDeployment := range plateDeployments.Items {
				if deployment.Name == plateDeployment.Name {
					isPlateManaged = true
					break
				}
			}
			if !isPlateManaged {
				deployments = append(deployments, deployment)
			}
		}

		for i, deployment := range deployments {
			// Determine app name with priority:
			// 1. app.kubernetes.io/instance (Helm release name)
			// 2. app label
			// 3. deployment name as fallback
			appName := deployment.Labels["app.kubernetes.io/instance"]
			if appName == "" {
				appName = deployment.Labels["app"]
			}
			if appName == "" {
				appName = deployment.Name
			}
			
			runtime := deployment.Labels["runtime"]
			if runtime == "" {
				runtime = "unknown"
			}

			// Detect deployment method from CI/CD labels
			// Check for common CI/CD labels: plate.io/cicd, cicd, deployed-by, app.kubernetes.io/managed-by
			deploymentMethod := detectDeploymentMethod(deployment.Labels, deployment.Annotations)

			status := "active"
			if deployment.Status.ReadyReplicas == 0 {
				status = "inactive"
			} else if deployment.Status.ReadyReplicas < *deployment.Spec.Replicas {
				status = "building"
			}

			lastDeploy := "unknown"
			if deployment.Status.Conditions != nil && len(deployment.Status.Conditions) > 0 {
				lastUpdate := deployment.Status.Conditions[len(deployment.Status.Conditions)-1].LastUpdateTime
				lastDeploy = lastUpdate.Format("2006-01-02 15:04")
			}

			if existing, exists := applicationMap[appName]; exists {
				existing.Environments = append(existing.Environments, namespace)
				if status != "active" {
					existing.Status = status
				}
			} else {
				applicationMap[appName] = &ProjectResponse{
					ID:               uint(i + 1),
					Name:             appName,
					Description:      fmt.Sprintf("%s application running on Kubernetes", strings.Title(runtime)),
					Repository:       fmt.Sprintf("https://github.com/yourorg/%s.git", appName),
					Runtime:          runtime,
					Status:           status,
					LastDeploy:       lastDeploy,
					Environments:     []string{namespace},
					DeploymentMethod: deploymentMethod,
				}
			}
		}
	}

	projects := []ProjectResponse{} // Initialize as empty slice, not nil
	for _, project := range applicationMap {
		projects = append(projects, *project)
	}

	return &ListProjectsResponse{Body: projects}, nil
}

func (s *Server) HumaCreateProject(ctx context.Context, input *CreateProjectRequestBody) (*ProjectResponseWrapper, error) {
	if err := s.services.Project.Create(&input.Body); err != nil {
		return nil, huma.Error500InternalServerError("Failed to create project", err)
	}

	return &ProjectResponseWrapper{
		Body: ProjectResponse{
			ID:          input.Body.ID,
			Name:        input.Body.Name,
			Description: input.Body.Description,
			Repository:  input.Body.Repository,
			Runtime:     input.Body.Runtime,
			Status:      "active",
		},
	}, nil
}

func (s *Server) HumaGetProject(ctx context.Context, input *GetProjectRequest) (*ProjectResponseWrapper, error) {
	id, err := strconv.ParseUint(input.ID, 10, 32)
	if err != nil {
		return nil, huma.Error400BadRequest("Invalid project ID")
	}

	project, err := s.services.Project.GetByID(uint(id))
	if err != nil {
		return nil, huma.Error404NotFound("Project not found")
	}

	return &ProjectResponseWrapper{
		Body: ProjectResponse{
			ID:          project.ID,
			Name:        project.Name,
			Description: project.Description,
			Repository:  project.Repository,
			Runtime:     project.Runtime,
		},
	}, nil
}

func (s *Server) HumaUpdateProject(ctx context.Context, input *UpdateProjectRequest) (*ProjectResponseWrapper, error) {
	id, err := strconv.ParseUint(input.ID, 10, 32)
	if err != nil {
		return nil, huma.Error400BadRequest("Invalid project ID")
	}

	input.Body.ID = uint(id)
	if err := s.services.Project.Update(&input.Body); err != nil {
		return nil, huma.Error500InternalServerError("Failed to update project", err)
	}

	return &ProjectResponseWrapper{
		Body: ProjectResponse{
			ID:          input.Body.ID,
			Name:        input.Body.Name,
			Description: input.Body.Description,
			Repository:  input.Body.Repository,
			Runtime:     input.Body.Runtime,
		},
	}, nil
}

func (s *Server) HumaDeleteProject(ctx context.Context, input *DeleteProjectRequest) (*MessageResponse, error) {
	id, err := strconv.ParseUint(input.ID, 10, 32)
	if err != nil {
		return nil, huma.Error400BadRequest("Invalid project ID")
	}

	if err := s.services.Project.Delete(uint(id)); err != nil {
		return nil, huma.Error500InternalServerError("Failed to delete project", err)
	}

	return &MessageResponse{
		Body: struct {
			Message string `json:"message" example:"Operation completed successfully" doc:"Human-readable message"`
		}{Message: "Project deleted successfully"},
	}, nil
}

// ===== Applications =====
// Applications endpoint returns deployments for a specific environment/namespace

func (s *Server) HumaListApplications(ctx context.Context, input *ListApplicationsRequest) (*ListApplicationsResponse, error) {
	// Get the namespace to query (environment or namespace query param)
	namespace := input.Environment
	if namespace == "" {
		namespace = input.Namespace
	}
	
	// If no namespace specified, return error
	if namespace == "" {
		return nil, huma.Error400BadRequest("environment or namespace query parameter is required")
	}
	
	// Get deployments from the specified namespace
	deployments, err := s.services.Kubernetes.GetClientset().AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to list deployments", err)
	}
	
	var apps []ApplicationResponse
	for i, deployment := range deployments.Items {
		appName := deployment.Labels["app"]
		runtime := deployment.Labels["runtime"]
		if appName == "" {
			appName = deployment.Name
		}
		if runtime == "" {
			runtime = "unknown"
		}
		
		status := "running"
		if deployment.Status.ReadyReplicas == 0 {
			status = "stopped"
		} else if deployment.Status.ReadyReplicas < *deployment.Spec.Replicas {
			status = "deploying"
		}
		
		// Get image from first container
		image := ""
		if len(deployment.Spec.Template.Spec.Containers) > 0 {
			image = deployment.Spec.Template.Spec.Containers[0].Image
		}
		
		// Get version from labels or image tag
		version := deployment.Labels["version"]
		if version == "" {
			version = "latest"
		}
		
		lastDeploy := "unknown"
		if deployment.Status.Conditions != nil && len(deployment.Status.Conditions) > 0 {
			lastUpdate := deployment.Status.Conditions[len(deployment.Status.Conditions)-1].LastUpdateTime
			lastDeploy = lastUpdate.Format("2006-01-02 15:04")
		}
		
		deploymentMethod := detectDeploymentMethod(deployment.Labels, deployment.Annotations)
		
		apps = append(apps, ApplicationResponse{
			ID:               fmt.Sprintf("%s-%s", namespace, deployment.Name),
			Name:             appName,
			Description:      fmt.Sprintf("%s application in %s", strings.Title(runtime), namespace),
			Environment:      namespace,
			Namespace:        namespace,
			Image:            image,
			Status:           status,
			Runtime:          runtime,
			Replicas:         *deployment.Spec.Replicas,
			ReadyReplicas:    deployment.Status.ReadyReplicas,
			Version:          version,
			LastDeploy:       lastDeploy,
			DeploymentMethod: deploymentMethod,
		})
		_ = i // avoid unused variable warning
	}
	
	return &ListApplicationsResponse{Body: apps}, nil
}

// ===== Deployments =====
// NOTE: Deployments endpoint is a placeholder for the CI/CD integration hub.
// Users will be able to link their apps to various CI/CD systems (Jenkins, CircleCI, GitHub Actions, etc.)
// that will perform helm install on targeted environments.

func (s *Server) HumaListDeployments(ctx context.Context, input *struct{}) (*ListDeploymentsResponse, error) {
	// Return empty array - CI/CD integration not yet implemented
	return &ListDeploymentsResponse{Body: []DeploymentResponse{}}, nil
}

func (s *Server) HumaCreateDeployment(ctx context.Context, input *CreateDeploymentRequestBody) (*DeploymentResponseWrapper, error) {
	if err := s.services.Deployment.Create(&input.Body); err != nil {
		return nil, huma.Error500InternalServerError("Failed to create deployment", err)
	}

	return &DeploymentResponseWrapper{
		Body: DeploymentResponse{
			ID:      input.Body.ID,
			Version: input.Body.Version,
			Status:  input.Body.Status,
		},
	}, nil
}

func (s *Server) HumaGetDeployment(ctx context.Context, input *GetDeploymentRequest) (*DeploymentResponseWrapper, error) {
	id, err := strconv.ParseUint(input.ID, 10, 32)
	if err != nil {
		return nil, huma.Error400BadRequest("Invalid deployment ID")
	}

	deployment, err := s.services.Deployment.GetByID(uint(id))
	if err != nil {
		return nil, huma.Error404NotFound("Deployment not found")
	}

	return &DeploymentResponseWrapper{
		Body: DeploymentResponse{
			ID:      deployment.ID,
			Version: deployment.Version,
			Status:  deployment.Status,
			URL:     deployment.URL,
		},
	}, nil
}

func (s *Server) HumaDeleteDeployment(ctx context.Context, input *DeleteDeploymentRequest) (*MessageResponse, error) {
	id, err := strconv.ParseUint(input.ID, 10, 32)
	if err != nil {
		return nil, huma.Error400BadRequest("Invalid deployment ID")
	}

	if err := s.services.Deployment.Delete(uint(id)); err != nil {
		return nil, huma.Error500InternalServerError("Failed to delete deployment", err)
	}

	return &MessageResponse{
		Body: struct {
			Message string `json:"message" example:"Operation completed successfully" doc:"Human-readable message"`
		}{Message: "Deployment deleted successfully"},
	}, nil
}

func (s *Server) HumaGetDeploymentLogs(ctx context.Context, input *GetDeploymentRequest) (*DeploymentLogsResponseWrapper, error) {
	id, err := strconv.ParseUint(input.ID, 10, 32)
	if err != nil {
		return nil, huma.Error400BadRequest("Invalid deployment ID")
	}

	logs, err := s.services.Deployment.GetLogs(uint(id))
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to get logs", err)
	}

	return &DeploymentLogsResponseWrapper{Body: logs}, nil
}

func (s *Server) HumaDeploy(ctx context.Context, input *DeployActionRequest) (*DeployActionResponse, error) {
	// Check if this is an image deployment (name + image provided) or project deployment
	if input.Body.Image != "" && input.Body.Name != "" {
		// Direct image deployment using Helm
		namespace := input.Body.Namespace
		if namespace == "" {
			namespace = "default"
		}

		replicas := input.Body.Replicas
		if replicas == 0 {
			replicas = 1
		}

		helmChart := input.Body.HelmChart
		if helmChart == "" {
			helmChart = "https://github.com/plate-platform/plate-app-charts/raw/main/charts/plate-app"
		}

		// Deploy using Helm service
		deployReq := &services.DeployImageRequest{
			Name:        input.Body.Name,
			Namespace:   namespace,
			Image:       input.Body.Image,
			Port:        input.Body.Port,
			Replicas:    replicas,
			IngressHost: input.Body.IngressHost,
			ChartPath:   helmChart,
		}

		// Use upgrade with --install to create or update
		if err := s.services.Helm.UpgradePlateApp(ctx, deployReq); err != nil {
			return nil, huma.Error500InternalServerError("Failed to deploy image", err)
		}

		// Create deployment record
		imageDeployment := &models.ImageDeployment{
			Name:        input.Body.Name,
			Namespace:   namespace,
			Image:       input.Body.Image,
			Status:      "deployed",
			HelmRelease: input.Body.Name,
		}

		return &DeployActionResponse{Body: models.Deployment{
			Version: input.Body.Image,
			Status:  "deployed",
			HelmRelease: imageDeployment.HelmRelease,
		}}, nil
	}

	// Original project-based deployment
	deployment, err := s.services.Deployment.Deploy(input.Body.ProjectID, input.Body.EnvironmentID, input.Body.Version)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to deploy", err)
	}

	return &DeployActionResponse{Body: *deployment}, nil
}

// ===== Environments =====

func (s *Server) HumaListEnvironments(ctx context.Context, input *struct{}) (*ListEnvironmentsResponse, error) {
	namespaces, err := s.services.Kubernetes.GetClientset().CoreV1().Namespaces().List(ctx, metav1.ListOptions{
		LabelSelector: "plate.io/managed=true",
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to get namespaces")
	}

	environments := []EnvironmentResponse{} // Initialize as empty slice, not nil
	for i, ns := range namespaces.Items {
		envType := ns.Labels["environment"]
		if envType == "" {
			envType = ns.Name
		}

		status := "active"
		if ns.Status.Phase != "Active" {
			status = "inactive"
		}

		environments = append(environments, EnvironmentResponse{
			ID:     uint(i + 1),
			Name:   ns.Name,
			Type:   envType,
			Region: "local",
			Status: status,
		})
	}

	return &ListEnvironmentsResponse{Body: environments}, nil
}

func (s *Server) HumaCreateEnvironment(ctx context.Context, input *CreateEnvironmentRequestBody) (*EnvironmentResponseWrapper, error) {
	if err := s.services.Environment.Create(&input.Body); err != nil {
		return nil, huma.Error500InternalServerError("Failed to create environment", err)
	}

	return &EnvironmentResponseWrapper{
		Body: EnvironmentResponse{
			ID:     input.Body.ID,
			Name:   input.Body.Name,
			Status: "active",
		},
	}, nil
}

func (s *Server) HumaGetEnvironment(ctx context.Context, input *GetEnvironmentRequest) (*EnvironmentResponseWrapper, error) {
	id, err := strconv.ParseUint(input.ID, 10, 32)
	if err != nil {
		return nil, huma.Error400BadRequest("Invalid environment ID")
	}

	env, err := s.services.Environment.GetByID(uint(id))
	if err != nil {
		return nil, huma.Error404NotFound("Environment not found")
	}

	return &EnvironmentResponseWrapper{
		Body: EnvironmentResponse{
			ID:     env.ID,
			Name:   env.Name,
			Status: "active",
		},
	}, nil
}

func (s *Server) HumaUpdateEnvironment(ctx context.Context, input *UpdateEnvironmentRequest) (*EnvironmentResponseWrapper, error) {
	id, err := strconv.ParseUint(input.ID, 10, 32)
	if err != nil {
		return nil, huma.Error400BadRequest("Invalid environment ID")
	}

	input.Body.ID = uint(id)
	if err := s.services.Environment.Update(&input.Body); err != nil {
		return nil, huma.Error500InternalServerError("Failed to update environment", err)
	}

	return &EnvironmentResponseWrapper{
		Body: EnvironmentResponse{
			ID:     input.Body.ID,
			Name:   input.Body.Name,
			Status: "active",
		},
	}, nil
}

// ===== Platform Queries =====

func (s *Server) HumaListProjectsByPlatform(ctx context.Context, input *PlatformRequest) (*PlatformProjectsResponse, error) {
	projects := s.getProjectsForPlatformHuma(ctx, input.PlatformID)

	return &PlatformProjectsResponse{
		Body: struct {
			PlatformID string            `json:"platform_id" doc:"Platform ID"`
			Projects   []ProjectResponse `json:"projects" doc:"Projects linked to this platform"`
			Total      int               `json:"total" example:"5" doc:"Total count"`
		}{
			PlatformID: input.PlatformID,
			Projects:   projects,
			Total:      len(projects),
		},
	}, nil
}

func (s *Server) HumaListDeploymentsByPlatform(ctx context.Context, input *PlatformRequest) (*PlatformDeploymentsResponse, error) {
	deployments := s.getDeploymentsForPlatformHuma(ctx, input.PlatformID)

	return &PlatformDeploymentsResponse{
		Body: struct {
			PlatformID  string               `json:"platform_id" doc:"Platform ID"`
			Deployments []DeploymentResponse `json:"deployments" doc:"Deployments on this platform"`
			Total       int                  `json:"total" example:"10" doc:"Total count"`
		}{
			PlatformID:  input.PlatformID,
			Deployments: deployments,
			Total:       len(deployments),
		},
	}, nil
}

func (s *Server) HumaListEnvironmentsByPlatform(ctx context.Context, input *PlatformRequest) (*PlatformEnvironmentsResponse, error) {
	environments := s.getEnvironmentsForPlatformHuma(ctx, input.PlatformID)

	return &PlatformEnvironmentsResponse{
		Body: struct {
			PlatformID   string                `json:"platform_id" doc:"Platform ID"`
			Environments []EnvironmentResponse `json:"environments" doc:"Environments on this platform"`
			Total        int                   `json:"total" example:"3" doc:"Total count"`
		}{
			PlatformID:   input.PlatformID,
			Environments: environments,
			Total:        len(environments),
		},
	}, nil
}

func (s *Server) HumaGetPlatformSummary(ctx context.Context, input *PlatformRequest) (*PlatformSummaryResponseWrapper, error) {
	projects := s.getProjectsForPlatformHuma(ctx, input.PlatformID)
	deployments := s.getDeploymentsForPlatformHuma(ctx, input.PlatformID)
	environments := s.getEnvironmentsForPlatformHuma(ctx, input.PlatformID)

	activeCount := 0
	failedCount := 0
	for _, d := range deployments {
		if d.Status == "live" || d.Status == "running" {
			activeCount++
		} else if d.Status == "failed" {
			failedCount++
		}
	}

	recentProjects := projects
	if len(recentProjects) > 5 {
		recentProjects = recentProjects[:5]
	}

	recentDeployments := deployments
	if len(recentDeployments) > 5 {
		recentDeployments = recentDeployments[:5]
	}

	return &PlatformSummaryResponseWrapper{
		Body: PlatformSummaryResponse{
			PlatformID:        input.PlatformID,
			PlatformName:      input.PlatformID,
			TotalProjects:     len(projects),
			TotalDeployments:  len(deployments),
			TotalEnvironments: len(environments),
			ActiveDeployments: activeCount,
			FailedDeployments: failedCount,
			RecentProjects:    recentProjects,
			RecentDeployments: recentDeployments,
		},
	}, nil
}

// ===== Namespace Queries =====

func (s *Server) HumaListProjectsByNamespace(ctx context.Context, input *NamespaceRequest) (*NamespaceProjectsResponse, error) {
	projects := []ProjectResponse{}
	namespace := input.Namespace

	deployments, err := s.services.Kubernetes.GetClientset().AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to get deployments for namespace")
	}

	for i, deployment := range deployments.Items {
		// Determine app name with priority:
		// 1. app.kubernetes.io/instance (Helm release name)
		// 2. app label
		// 3. deployment name as fallback
		appName := deployment.Labels["app.kubernetes.io/instance"]
		if appName == "" {
			appName = deployment.Labels["app"]
		}
		if appName == "" {
			appName = deployment.Name
		}
		
		runtime := deployment.Labels["runtime"]
		if runtime == "" {
			runtime = "unknown"
		}

		// Detect deployment method from CI/CD labels
		deploymentMethod := detectDeploymentMethod(deployment.Labels, deployment.Annotations)

		status := "active"
		if deployment.Status.ReadyReplicas == 0 {
			status = "inactive"
		} else if deployment.Status.ReadyReplicas < *deployment.Spec.Replicas {
			status = "deploying"
		}

		lastDeploy := "unknown"
		if deployment.Status.Conditions != nil && len(deployment.Status.Conditions) > 0 {
			lastUpdate := deployment.Status.Conditions[len(deployment.Status.Conditions)-1].LastUpdateTime
			lastDeploy = lastUpdate.Format("2006-01-02 15:04")
		}

		projects = append(projects, ProjectResponse{
			ID:               uint(i + 1),
			Name:             appName,
			Description:      fmt.Sprintf("%s application running in %s", strings.Title(runtime), namespace),
			Repository:       fmt.Sprintf("https://github.com/yourorg/%s.git", appName),
			Runtime:          runtime,
			Status:           status,
			LastDeploy:       lastDeploy,
			Environments:     []string{namespace},
			DeploymentMethod: deploymentMethod,
		})
	}

	return &NamespaceProjectsResponse{
		Body: struct {
			Namespace string            `json:"namespace" doc:"Kubernetes namespace"`
			Projects  []ProjectResponse `json:"projects" doc:"Projects in this namespace"`
			Total     int               `json:"total" example:"5" doc:"Total count"`
		}{
			Namespace: namespace,
			Projects:  projects,
			Total:     len(projects),
		},
	}, nil
}

// Helper functions for Huma handlers
func (s *Server) getProjectsForPlatformHuma(ctx context.Context, platformId string) []ProjectResponse {
	projects := []ProjectResponse{} // Initialize as empty slice, not nil
	namespaces, err := s.getManagedNamespaces(ctx)
	if err != nil {
		return projects
	}
	applicationMap := make(map[string]*ProjectResponse)

	for _, namespace := range namespaces {
		deployments, err := s.services.Kubernetes.GetClientset().AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
		if err != nil {
			continue
		}

		for _, deployment := range deployments.Items {
			// Determine app name with priority:
			// 1. app.kubernetes.io/instance (Helm release name)
			// 2. app label
			// 3. deployment name as fallback
			appName := deployment.Labels["app.kubernetes.io/instance"]
			if appName == "" {
				appName = deployment.Labels["app"]
			}
			if appName == "" {
				appName = deployment.Name
			}
			
			runtime := deployment.Labels["runtime"]
			appPlatform := deployment.Labels["platform"]

			if platformId != "" && appPlatform != "" && appPlatform != platformId {
				continue
			}

			if runtime == "" {
				runtime = "unknown"
			}

			// Detect deployment method from CI/CD labels
			deploymentMethod := detectDeploymentMethod(deployment.Labels, deployment.Annotations)

			status := "active"
			if deployment.Status.ReadyReplicas == 0 {
				status = "inactive"
			}

			if existing, exists := applicationMap[appName]; exists {
				existing.Environments = append(existing.Environments, namespace)
			} else {
				applicationMap[appName] = &ProjectResponse{
					ID:               uint(len(applicationMap) + 1),
					Name:             appName,
					Runtime:          runtime,
					Status:           status,
					Environments:     []string{namespace},
					DeploymentMethod: deploymentMethod,
					PlatformID:       platformId,
					PlatformName:     platformId,
				}
			}
		}
	}

	for _, p := range applicationMap {
		projects = append(projects, *p)
	}

	return projects
}

func (s *Server) getDeploymentsForPlatformHuma(ctx context.Context, platformId string) []DeploymentResponse {
	deployments := []DeploymentResponse{} // Initialize as empty slice, not nil
	namespaces, err := s.getManagedNamespaces(ctx)
	if err != nil {
		return deployments
	}

	for _, namespace := range namespaces {
		k8sDeployments, err := s.services.Kubernetes.GetClientset().AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
		if err != nil {
			continue
		}

		for i, deployment := range k8sDeployments.Items {
			appName := deployment.Labels["app"]
			appPlatform := deployment.Labels["platform"]

			if platformId != "" && appPlatform != "" && appPlatform != platformId {
				continue
			}

			if appName == "" {
				appName = deployment.Name
			}

			version := deployment.Labels["version"]
			if version == "" {
				version = "latest"
			}

			// Detect deployment method from CI/CD labels
			deploymentMethod := detectDeploymentMethod(deployment.Labels, deployment.Annotations)

			status := "live"
			if deployment.Status.ReadyReplicas == 0 {
				status = "failed"
			}

			deployedAt := "unknown"
			if !deployment.CreationTimestamp.Time.IsZero() {
				deployedAt = deployment.CreationTimestamp.Format("2006-01-02 15:04")
			}

			deployments = append(deployments, DeploymentResponse{
				ID:                uint(len(deployments) + i + 1),
				Application:       appName,
				Environment:       namespace,
				Version:           version,
				Status:            status,
				DeployedAt:        deployedAt,
				DesiredReplicas:   *deployment.Spec.Replicas,
				ReadyReplicas:     deployment.Status.ReadyReplicas,
				AvailableReplicas: deployment.Status.AvailableReplicas,
				DeploymentMethod:  deploymentMethod,
				PlatformID:        platformId,
				PlatformName:      platformId,
			})
		}
	}

	return deployments
}

func (s *Server) getEnvironmentsForPlatformHuma(ctx context.Context, platformId string) []EnvironmentResponse {
	environments := []EnvironmentResponse{} // Initialize as empty slice, not nil

	namespaces, err := s.services.Kubernetes.GetClientset().CoreV1().Namespaces().List(ctx, metav1.ListOptions{
		LabelSelector: "plate.io/managed=true",
	})
	if err != nil {
		return environments
	}

	for i, ns := range namespaces.Items {
		nsPlatform := ns.Labels["platform"]
		if platformId != "" && nsPlatform != "" && nsPlatform != platformId {
			continue
		}

		envType := ns.Labels["environment"]
		if envType == "" {
			envType = ns.Name
		}

		status := "active"
		if ns.Status.Phase != "Active" {
			status = "inactive"
		}

		environments = append(environments, EnvironmentResponse{
			ID:           uint(i + 1),
			Name:         ns.Name,
			Type:         envType,
			Region:       "local",
			Status:       status,
			PlatformID:   platformId,
			PlatformName: platformId,
		})
	}

	return environments
}

// ===== Dashboard =====

func (s *Server) HumaGetDashboardStats(ctx context.Context, input *struct{}) (*DashboardStatsResponseWrapper, error) {
	// Return static data for now - Supabase query has data type issues with UUID vs uint
	return &DashboardStatsResponseWrapper{
		Body: DashboardStatsResponse{
			TotalProjects:      0,
			TotalDeployments:   0,
			ActiveDeployments:  0,
			SuccessDeployments: 0,
			FailedDeployments:  0,
			TotalEnvironments:  0,
			SuccessRate:        0,
		},
	}, nil
}

func (s *Server) HumaGetSystemHealth(ctx context.Context, input *struct{}) (*SystemHealthResponseWrapper, error) {
	health := SystemHealthResponse{
		DeploymentEngine: "healthy",
		GitRepository:    "healthy",
		BuildPipeline:    "healthy",
		Monitoring:       "warning",
		LoadBalancer:     "healthy",
	}

	if s.services.IsSupabaseEnabled() {
		supabase := s.services.GetSupabaseClient()
		if supabase != nil {
			if err := supabase.Ping(); err != nil {
				health.Supabase = "unhealthy"
			} else {
				health.Supabase = "healthy"
			}
		}
	}

	return &SystemHealthResponseWrapper{Body: health}, nil
}

// ===== App Management =====

func (s *Server) HumaGetAppStatus(ctx context.Context, input *AppNameRequest) (*AppStatusResponse, error) {
	namespaces, err := s.getManagedNamespaces(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to get managed namespaces")
	}
	appStatus := make(map[string]interface{})

	for _, namespace := range namespaces {
		// Use GetDeploymentByAppName to search by Helm release name (app.kubernetes.io/instance)
		status, err := s.services.Kubernetes.GetDeploymentByAppName(namespace, input.Name)
		if err != nil {
			continue
		}
		appStatus[namespace] = status
	}

	if len(appStatus) == 0 {
		return nil, huma.Error404NotFound("Application not found in any environment")
	}

	return &AppStatusResponse{
		Body: struct {
			Application  string                 `json:"application" doc:"Application name"`
			Environments map[string]interface{} `json:"environments" doc:"Status per environment"`
		}{
			Application:  input.Name,
			Environments: appStatus,
		},
	}, nil
}

func (s *Server) HumaScaleApp(ctx context.Context, input *ScaleRequest) (*MessageResponse, error) {
	if input.Env == "" {
		return nil, huma.Error400BadRequest("Environment parameter 'env' is required")
	}

	// Resolve app name to deployment name (supports Helm release names)
	deploymentName, err := s.services.Kubernetes.ResolveDeploymentName(input.Env, input.Name)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to find deployment", err)
	}

	if err := s.services.Kubernetes.ScaleDeployment(input.Env, deploymentName, input.Body.Replicas); err != nil {
		return nil, huma.Error500InternalServerError("Failed to scale application", err)
	}

	return &MessageResponse{
		Body: struct {
			Message string `json:"message" example:"Operation completed successfully" doc:"Human-readable message"`
		}{Message: "Application scaled successfully"},
	}, nil
}

func (s *Server) HumaStopApp(ctx context.Context, input *AppEnvRequest) (*MessageResponse, error) {
	if input.Env == "" {
		return nil, huma.Error400BadRequest("Environment parameter 'env' is required")
	}

	// Resolve app name to deployment name (supports Helm release names)
	deploymentName, err := s.services.Kubernetes.ResolveDeploymentName(input.Env, input.Name)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to find deployment", err)
	}

	if err := s.services.Kubernetes.StopDeployment(input.Env, deploymentName); err != nil {
		return nil, huma.Error500InternalServerError("Failed to stop application", err)
	}

	return &MessageResponse{
		Body: struct {
			Message string `json:"message" example:"Operation completed successfully" doc:"Human-readable message"`
		}{Message: "Application stopped successfully"},
	}, nil
}

func (s *Server) HumaStartApp(ctx context.Context, input *AppEnvRequest) (*MessageResponse, error) {
	if input.Env == "" {
		return nil, huma.Error400BadRequest("Environment parameter 'env' is required")
	}

	// Resolve app name to deployment name (supports Helm release names)
	deploymentName, err := s.services.Kubernetes.ResolveDeploymentName(input.Env, input.Name)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to find deployment", err)
	}

	if err := s.services.Kubernetes.StartDeployment(input.Env, deploymentName, 1); err != nil {
		return nil, huma.Error500InternalServerError("Failed to start application", err)
	}

	return &MessageResponse{
		Body: struct {
			Message string `json:"message" example:"Operation completed successfully" doc:"Human-readable message"`
		}{Message: "Application started successfully"},
	}, nil
}

func (s *Server) HumaRestartApp(ctx context.Context, input *AppEnvRequest) (*MessageResponse, error) {
	if input.Env == "" {
		return nil, huma.Error400BadRequest("Environment parameter 'env' is required")
	}

	// Resolve app name to deployment name (supports Helm release names)
	deploymentName, err := s.services.Kubernetes.ResolveDeploymentName(input.Env, input.Name)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to find deployment", err)
	}

	if err := s.services.Kubernetes.RestartDeployment(input.Env, deploymentName); err != nil {
		return nil, huma.Error500InternalServerError("Failed to restart application", err)
	}

	return &MessageResponse{
		Body: struct {
			Message string `json:"message" example:"Operation completed successfully" doc:"Human-readable message"`
		}{Message: "Application restarted successfully"},
	}, nil
}

// ===== Low-level Deployment Management =====

func (s *Server) HumaGetDeploymentStatus(ctx context.Context, input *DeploymentManageRequest) (*DeploymentStatusResponse, error) {
	status, err := s.services.Kubernetes.GetDeploymentStatus(input.Namespace, input.Name)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to get deployment status", err)
	}

	return &DeploymentStatusResponse{Body: status}, nil
}

func (s *Server) HumaScaleDeployment(ctx context.Context, input *DeploymentScaleRequest) (*MessageResponse, error) {
	if err := s.services.Kubernetes.ScaleDeployment(input.Namespace, input.Name, input.Body.Replicas); err != nil {
		return nil, huma.Error500InternalServerError("Failed to scale deployment", err)
	}

	return &MessageResponse{
		Body: struct {
			Message string `json:"message" example:"Operation completed successfully" doc:"Human-readable message"`
		}{Message: "Deployment scaled successfully"},
	}, nil
}

func (s *Server) HumaStopDeployment(ctx context.Context, input *DeploymentManageRequest) (*MessageResponse, error) {
	if err := s.services.Kubernetes.StopDeployment(input.Namespace, input.Name); err != nil {
		return nil, huma.Error500InternalServerError("Failed to stop deployment", err)
	}

	return &MessageResponse{
		Body: struct {
			Message string `json:"message" example:"Operation completed successfully" doc:"Human-readable message"`
		}{Message: "Deployment stopped successfully"},
	}, nil
}

func (s *Server) HumaStartDeployment(ctx context.Context, input *DeploymentStartRequest) (*MessageResponse, error) {
	replicas := input.Body.Replicas
	if replicas <= 0 {
		replicas = 1
	}

	if err := s.services.Kubernetes.StartDeployment(input.Namespace, input.Name, replicas); err != nil {
		return nil, huma.Error500InternalServerError("Failed to start deployment", err)
	}

	return &MessageResponse{
		Body: struct {
			Message string `json:"message" example:"Operation completed successfully" doc:"Human-readable message"`
		}{Message: "Deployment started successfully"},
	}, nil
}

func (s *Server) HumaRestartDeployment(ctx context.Context, input *DeploymentManageRequest) (*MessageResponse, error) {
	if err := s.services.Kubernetes.RestartDeployment(input.Namespace, input.Name); err != nil {
		return nil, huma.Error500InternalServerError("Failed to restart deployment", err)
	}

	return &MessageResponse{
		Body: struct {
			Message string `json:"message" example:"Operation completed successfully" doc:"Human-readable message"`
		}{Message: "Deployment restarted successfully"},
	}, nil
}
