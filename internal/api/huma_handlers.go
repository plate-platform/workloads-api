package api

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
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
	return nil, huma.Error410Gone("database-backed projects removed; use POST /api/v1/onboard")
}

func (s *Server) HumaGetProject(ctx context.Context, input *GetProjectRequest) (*ProjectResponseWrapper, error) {
	return nil, huma.Error410Gone("database-backed projects removed; use GET /api/v1/onboarded")
}

func (s *Server) HumaUpdateProject(ctx context.Context, input *UpdateProjectRequest) (*ProjectResponseWrapper, error) {
	return nil, huma.Error410Gone("database-backed projects removed")
}

func (s *Server) HumaDeleteProject(ctx context.Context, input *DeleteProjectRequest) (*MessageResponse, error) {
	return nil, huma.Error410Gone("database-backed projects removed")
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
	return nil, huma.Error410Gone("database-backed deployments removed; use POST /api/v1/onboard")
}

func (s *Server) HumaGetDeployment(ctx context.Context, input *GetDeploymentRequest) (*DeploymentResponseWrapper, error) {
	return nil, huma.Error410Gone("database-backed deployments removed; use GET /api/v1/onboarded")
}

func (s *Server) HumaDeleteDeployment(ctx context.Context, input *DeleteDeploymentRequest) (*MessageResponse, error) {
	return nil, huma.Error410Gone("database-backed deployments removed")
}

func (s *Server) HumaGetDeploymentLogs(ctx context.Context, input *GetDeploymentRequest) (*DeploymentLogsResponseWrapper, error) {
	return nil, huma.Error410Gone("database-backed deployment logs removed")
}

func (s *Server) HumaDeploy(ctx context.Context, input *DeployActionRequest) (*DeployActionResponse, error) {
	return nil, huma.Error410Gone("database-backed deploy removed; use POST /api/v1/onboard")
}

// ===== Environments =====

func (s *Server) HumaListEnvironments(ctx context.Context, input *struct{}) (*ListEnvironmentsResponse, error) {
	environments := []EnvironmentResponse{}

	if clientset := s.services.Kubernetes.GetClientset(); clientset != nil {
		namespaces, err := clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{
			LabelSelector: "plate.io/managed=true",
		})
		if err != nil {
			return nil, huma.Error500InternalServerError("Failed to get namespaces")
		}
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
	}

	return &ListEnvironmentsResponse{Body: environments}, nil
}

func (s *Server) HumaCreateEnvironment(ctx context.Context, input *CreateEnvironmentRequestBody) (*EnvironmentResponseWrapper, error) {
	return nil, huma.Error410Gone("database-backed environments removed; environments are Kubernetes namespaces")
}

func (s *Server) HumaGetEnvironment(ctx context.Context, input *GetEnvironmentRequest) (*EnvironmentResponseWrapper, error) {
	return nil, huma.Error410Gone("database-backed environments removed; use GET /api/v1/environments")
}

func (s *Server) HumaUpdateEnvironment(ctx context.Context, input *UpdateEnvironmentRequest) (*EnvironmentResponseWrapper, error) {
	return nil, huma.Error410Gone("database-backed environments removed")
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
	return &DashboardStatsResponseWrapper{
		Body: DashboardStatsResponse{},
	}, nil
}

func (s *Server) HumaGetSystemHealth(ctx context.Context, input *struct{}) (*SystemHealthResponseWrapper, error) {
	return &SystemHealthResponseWrapper{Body: SystemHealthResponse{
		DeploymentEngine: "healthy",
		GitRepository:    "healthy",
		BuildPipeline:    "healthy",
		Monitoring:       "warning",
		LoadBalancer:     "healthy",
	}}, nil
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

// ===== Templates =====

func (s *Server) HumaListTemplates(ctx context.Context, input *struct{}) (*ListTemplatesResponse, error) {
	templates, err := s.services.Template.ListTemplates()
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to list templates", err)
	}

	var response []TemplateResponse
	for _, tmpl := range templates {
		response = append(response, TemplateResponse{
			ID:          tmpl.ID,
			Name:        tmpl.Name,
			Description: tmpl.Description,
			Runtime:     tmpl.Runtime,
			Framework:   tmpl.Framework,
			Version:     tmpl.Version,
			Defaults: TemplateDefaultsResponse{
				Replicas:           tmpl.Defaults.Replicas,
				ServicePort:        tmpl.Defaults.ServicePort,
				CPULimit:           tmpl.Defaults.CPULimit,
				CPURequest:         tmpl.Defaults.CPURequest,
				MemoryLimit:        tmpl.Defaults.MemoryLimit,
				MemoryRequest:      tmpl.Defaults.MemoryRequest,
				AutoscalingEnabled: tmpl.Defaults.AutoscalingEnabled,
				MinReplicas:        tmpl.Defaults.MinReplicas,
				MaxReplicas:        tmpl.Defaults.MaxReplicas,
				IngressEnabled:     tmpl.Defaults.IngressEnabled,
			},
			RequiredEnvVars: tmpl.RequiredEnvVars,
			OptionalEnvVars: tmpl.OptionalEnvVars,
		})
	}

	return &ListTemplatesResponse{Body: response}, nil
}

func (s *Server) HumaGetTemplate(ctx context.Context, input *GetTemplateRequest) (*TemplateResponseWrapper, error) {
	tmpl, err := s.services.Template.GetTemplate(input.ID)
	if err != nil {
		return nil, huma.Error404NotFound("Template not found", err)
	}

	return &TemplateResponseWrapper{
		Body: TemplateResponse{
			ID:          tmpl.ID,
			Name:        tmpl.Name,
			Description: tmpl.Description,
			Runtime:     tmpl.Runtime,
			Framework:   tmpl.Framework,
			Version:     tmpl.Version,
			Defaults: TemplateDefaultsResponse{
				Replicas:           tmpl.Defaults.Replicas,
				ServicePort:        tmpl.Defaults.ServicePort,
				CPULimit:           tmpl.Defaults.CPULimit,
				CPURequest:         tmpl.Defaults.CPURequest,
				MemoryLimit:        tmpl.Defaults.MemoryLimit,
				MemoryRequest:      tmpl.Defaults.MemoryRequest,
				AutoscalingEnabled: tmpl.Defaults.AutoscalingEnabled,
				MinReplicas:        tmpl.Defaults.MinReplicas,
				MaxReplicas:        tmpl.Defaults.MaxReplicas,
				IngressEnabled:     tmpl.Defaults.IngressEnabled,
			},
			RequiredEnvVars: tmpl.RequiredEnvVars,
			OptionalEnvVars: tmpl.OptionalEnvVars,
		},
	}, nil
}

// ===== GitHub Repository Import =====

func (s *Server) HumaImportRepository(ctx context.Context, input *ImportRepositoryRequest) (*ImportRepositoryResponse, error) {
	// Parse repository URL
	owner, repo, err := services.ParseRepositoryURL(input.Body.RepositoryURL)
	if err != nil {
		return nil, huma.Error400BadRequest("Invalid repository URL", err)
	}

	// Get repository info
	repoInfo, err := s.services.GitHub.GetRepository(ctx, owner, repo)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to fetch repository from GitHub", err)
	}

	// Detect framework
	framework, err := s.services.GitHub.DetectFramework(ctx, owner, repo)
	if err != nil {
		framework = "generic"
	}

	return &ImportRepositoryResponse{
		Body: struct {
			Name          string `json:"name" example:"my-app" doc:"Repository name"`
			FullName      string `json:"full_name" example:"owner/my-app" doc:"Full repository name"`
			Description   string `json:"description" doc:"Repository description"`
			Language      string `json:"language" example:"Java" doc:"Primary language"`
			Framework     string `json:"framework" example:"spring-boot" doc:"Detected framework"`
			DefaultBranch string `json:"default_branch" example:"main" doc:"Default branch"`
			Private       bool   `json:"private" example:"false" doc:"Is private repository"`
			Message       string `json:"message" doc:"Import status message"`
		}{
			Name:          repoInfo.Name,
			FullName:      repoInfo.FullName,
			Description:   repoInfo.Description,
			Language:      repoInfo.Language,
			Framework:     framework,
			DefaultBranch: repoInfo.DefaultBranch,
			Private:       repoInfo.Private,
			Message:       fmt.Sprintf("Successfully analyzed repository %s", repoInfo.FullName),
		},
	}, nil
}

// ===== Project Onboarding =====

func (s *Server) HumaOnboardProject(ctx context.Context, input *OnboardProjectRequest) (*OnboardProjectResponse, error) {
	// Create onboarding request
	req := services.OnboardingRequest{
		RepositoryURL:   input.Body.RepositoryURL,
		AppName:         input.Body.AppName,
		Namespace:       input.Body.Namespace,
		TemplateID:      input.Body.TemplateID,
		ImageRepository: input.Body.ImageRepository,
		ImageTag:        input.Body.ImageTag,
		EnvVars:         input.Body.EnvVars,
		IngressHost:     input.Body.IngressHost,
		AutoDetect:      input.Body.AutoDetect,
	}

	// Execute onboarding
	result, err := s.services.Onboarding.OnboardProject(ctx, req)
	if err != nil {
		if result != nil {
			// Partial success - return the result with error details
			return &OnboardProjectResponse{
				Body: struct {
					AppName     string `json:"app_name" example:"my-app" doc:"Application name"`
					Namespace   string `json:"namespace" example:"dev" doc:"Deployment namespace"`
					Framework   string `json:"framework" example:"spring-boot" doc:"Detected/used framework"`
					ChartPath   string `json:"chart_path" doc:"Generated Helm chart path"`
					ReleaseName string `json:"release_name" example:"my-app" doc:"Helm release name"`
					Status      string `json:"status" example:"success" doc:"Onboarding status"`
					Message     string `json:"message" doc:"Status message"`
				}{
					AppName:     result.AppName,
					Namespace:   result.Namespace,
					Framework:   result.Framework,
					ChartPath:   result.ChartPath,
					ReleaseName: result.ReleaseName,
					Status:      result.Status,
					Message:     result.Message,
				},
			}, huma.Error500InternalServerError("Onboarding completed with errors", err)
		}
		return nil, huma.Error500InternalServerError("Failed to onboard project", err)
	}

	return &OnboardProjectResponse{
		Body: struct {
			AppName     string `json:"app_name" example:"my-app" doc:"Application name"`
			Namespace   string `json:"namespace" example:"dev" doc:"Deployment namespace"`
			Framework   string `json:"framework" example:"spring-boot" doc:"Detected/used framework"`
			ChartPath   string `json:"chart_path" doc:"Generated Helm chart path"`
			ReleaseName string `json:"release_name" example:"my-app" doc:"Helm release name"`
			Status      string `json:"status" example:"success" doc:"Onboarding status"`
			Message     string `json:"message" doc:"Status message"`
		}{
			AppName:     result.AppName,
			Namespace:   result.Namespace,
			Framework:   result.Framework,
			ChartPath:   result.ChartPath,
			ReleaseName: result.ReleaseName,
			Status:      result.Status,
			Message:     result.Message,
		},
	}, nil
}

// ===== AI Agent Integration =====

func (s *Server) HumaAIAgentOnboard(ctx context.Context, input *AIAgentOnboardRequest) (*AIAgentOnboardResponse, error) {
	// This endpoint would integrate with the MCP server
	// For now, return a placeholder response indicating that the job was queued

	// In a full implementation, this would:
	// 1. Send request to MCP server
	// 2. MCP server analyzes the repository
	// 3. MCP server calls back to onboarding API
	// 4. Returns job ID for tracking

	jobID := fmt.Sprintf("job-%d", time.Now().Unix())

	return &AIAgentOnboardResponse{
		Body: struct {
			JobID   string `json:"job_id" example:"job-12345" doc:"Onboarding job ID"`
			Status  string `json:"status" example:"processing" doc:"Job status"`
			Message string `json:"message" doc:"Status message"`
		}{
			JobID:   jobID,
			Status:  "queued",
			Message: "AI agent onboarding job queued. The agent will analyze the repository and deploy automatically.",
		},
	}, nil
}

// HumaListOnboardedProjects lists all onboarded projects
func (s *Server) HumaListOnboardedProjects(ctx context.Context, input *ListOnboardedProjectsRequest) (*ListOnboardedProjectsResponse, error) {
	if s.services.Onboarding == nil {
		return nil, fmt.Errorf("onboarding service not available")
	}

	projects, err := s.services.Onboarding.ListOnboardedProjects(ctx, input.Namespace)
	if err != nil {
		return nil, fmt.Errorf("failed to list onboarded projects: %w", err)
	}

	// Convert to response type
	var responseProjects []OnboardedProject
	for _, p := range projects {
		responseProjects = append(responseProjects, OnboardedProject{
			AppName:         p.AppName,
			Namespace:       p.Namespace,
			RepositoryURL:   p.RepositoryURL,
			TemplateID:      p.TemplateID,
			ImageRepository: p.ImageRepository,
			ImageTag:        p.ImageTag,
			IngressHost:     p.IngressHost,
			OnboardedAt:     p.OnboardedAt,
			EnvVars:         p.EnvVars,
		})
	}

	return &ListOnboardedProjectsResponse{
		Body: struct {
			Projects []OnboardedProject `json:"projects" doc:"List of onboarded projects"`
		}{
			Projects: responseProjects,
		},
	}, nil
}

// HumaGetOnboardedProject gets details of a specific onboarded project
func (s *Server) HumaGetOnboardedProject(ctx context.Context, input *GetOnboardedProjectRequest) (*GetOnboardedProjectResponse, error) {
	if s.services.Onboarding == nil {
		return nil, fmt.Errorf("onboarding service not available")
	}

	project, err := s.services.Onboarding.GetOnboardedProject(ctx, input.Namespace, input.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to get onboarded project: %w", err)
	}

	return &GetOnboardedProjectResponse{
		Body: OnboardedProject{
			AppName:         project.AppName,
			Namespace:       project.Namespace,
			RepositoryURL:   project.RepositoryURL,
			TemplateID:      project.TemplateID,
			ImageRepository: project.ImageRepository,
			ImageTag:        project.ImageTag,
			IngressHost:     project.IngressHost,
			OnboardedAt:     project.OnboardedAt,
			EnvVars:         project.EnvVars,
		},
	}, nil
}
