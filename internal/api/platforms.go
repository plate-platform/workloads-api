package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// handleListProjectsByPlatform returns all projects/applications linked to a specific platform
// This enables the hierarchical navigation: Platform -> Applications
func (s *Server) handleListProjectsByPlatform(c *gin.Context) {
	platformId := c.Param("platformId")
	
	if platformId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Platform ID is required"})
		return
	}

	// For now, filter from all projects
	// In a full implementation, this would query by platform_id from database
	allProjects := s.getProjectsForPlatform(c, platformId)
	
	c.JSON(http.StatusOK, gin.H{
		"platform_id": platformId,
		"projects":    allProjects,
		"total":       len(allProjects),
	})
}

// handleListDeploymentsByPlatform returns all deployments running on a specific platform
func (s *Server) handleListDeploymentsByPlatform(c *gin.Context) {
	platformId := c.Param("platformId")
	
	if platformId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Platform ID is required"})
		return
	}

	// Get deployments filtered by platform
	deployments := s.getDeploymentsForPlatform(c, platformId)
	
	c.JSON(http.StatusOK, gin.H{
		"platform_id":  platformId,
		"deployments":  deployments,
		"total":        len(deployments),
	})
}

// handleListEnvironmentsByPlatform returns all environments associated with a platform
func (s *Server) handleListEnvironmentsByPlatform(c *gin.Context) {
	platformId := c.Param("platformId")
	
	if platformId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Platform ID is required"})
		return
	}

	// Get environments filtered by platform
	environments := s.getEnvironmentsForPlatform(c, platformId)
	
	c.JSON(http.StatusOK, gin.H{
		"platform_id":   platformId,
		"environments":  environments,
		"total":         len(environments),
	})
}

// handleGetPlatformSummary returns a summary of all resources linked to a platform
// This provides the overview for the Platform detail page
func (s *Server) handleGetPlatformSummary(c *gin.Context) {
	platformId := c.Param("platformId")
	
	if platformId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Platform ID is required"})
		return
	}

	// Get all resources for this platform
	projects := s.getProjectsForPlatform(c, platformId)
	deployments := s.getDeploymentsForPlatform(c, platformId)
	environments := s.getEnvironmentsForPlatform(c, platformId)
	
	// Calculate deployment stats
	activeCount := 0
	failedCount := 0
	for _, d := range deployments {
		if d.Status == "live" || d.Status == "running" {
			activeCount++
		} else if d.Status == "failed" {
			failedCount++
		}
	}
	
	// Limit recent items
	recentProjects := projects
	if len(recentProjects) > 5 {
		recentProjects = recentProjects[:5]
	}
	
	recentDeployments := deployments
	if len(recentDeployments) > 5 {
		recentDeployments = recentDeployments[:5]
	}

	summary := PlatformSummaryResponse{
		PlatformID:        platformId,
		PlatformName:      platformId, // Would be resolved from origin
		TotalProjects:     len(projects),
		TotalDeployments:  len(deployments),
		TotalEnvironments: len(environments),
		ActiveDeployments: activeCount,
		FailedDeployments: failedCount,
		RecentProjects:    recentProjects,
		RecentDeployments: recentDeployments,
	}
	
	c.JSON(http.StatusOK, summary)
}

// Helper functions to get resources filtered by platform

func (s *Server) getProjectsForPlatform(c *gin.Context, platformId string) []ProjectResponse {
	// This would query from database with platform_id filter
	// For now, return all projects and let UI handle filtering
	// In production, this should query: SELECT * FROM projects WHERE platform_id = ?
	
	var projects []ProjectResponse
	
	// Try to get from Kubernetes (existing implementation)
	// In a full implementation, we'd filter by platform
	namespaces := []string{"dev", "staging", "production"}
	applicationMap := make(map[string]*ProjectResponse)

	for _, namespace := range namespaces {
		deployments, err := s.services.Kubernetes.GetClientset().AppsV1().Deployments(namespace).List(c, metav1.ListOptions{})
		if err != nil {
			continue
		}

		for _, deployment := range deployments.Items {
			appName := deployment.Labels["app"]
			runtime := deployment.Labels["runtime"]
			appPlatform := deployment.Labels["platform"] // Check if deployment has platform label
			
			// Filter by platform if the deployment has a platform label
			if platformId != "" && appPlatform != "" && appPlatform != platformId {
				continue
			}
			
			if appName == "" {
				appName = deployment.Name
			}
			if runtime == "" {
				runtime = "unknown"
			}

			status := "active"
			if deployment.Status.ReadyReplicas == 0 {
				status = "inactive"
			}

			if existing, exists := applicationMap[appName]; exists {
				existing.Environments = append(existing.Environments, namespace)
			} else {
				applicationMap[appName] = &ProjectResponse{
					ID:           uint(len(applicationMap) + 1),
					Name:         appName,
					Runtime:      runtime,
					Status:       status,
					Environments: []string{namespace},
					PlatformID:   platformId,
					PlatformName: platformId,
				}
			}
		}
	}

	for _, p := range applicationMap {
		projects = append(projects, *p)
	}

	return projects
}

func (s *Server) getDeploymentsForPlatform(c *gin.Context, platformId string) []DeploymentResponse {
	var deployments []DeploymentResponse
	
	namespaces := []string{"dev", "staging", "production"}

	for _, namespace := range namespaces {
		k8sDeployments, err := s.services.Kubernetes.GetClientset().AppsV1().Deployments(namespace).List(c, metav1.ListOptions{})
		if err != nil {
			continue
		}

		for i, deployment := range k8sDeployments.Items {
			appName := deployment.Labels["app"]
			appPlatform := deployment.Labels["platform"]
			
			// Filter by platform if the deployment has a platform label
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

			status := "live"
			if deployment.Status.ReadyReplicas == 0 {
				status = "failed"
			} else if deployment.Status.ReadyReplicas < *deployment.Spec.Replicas {
				status = "building"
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
				PlatformID:        platformId,
				PlatformName:      platformId,
			})
		}
	}

	return deployments
}

func (s *Server) getEnvironmentsForPlatform(c *gin.Context, platformId string) []EnvironmentResponse {
	// Return standard environments for the platform
	// In a full implementation, this would query environments linked to the platform
	environments := []EnvironmentResponse{
		{ID: 1, Name: "dev", Type: "development", Region: "local", Status: "active", PlatformID: platformId},
		{ID: 2, Name: "staging", Type: "staging", Region: "local", Status: "active", PlatformID: platformId},
		{ID: 3, Name: "production", Type: "production", Region: "local", Status: "active", PlatformID: platformId},
	}
	
	return environments
}
