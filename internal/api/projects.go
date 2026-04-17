package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Project handlers
func (s *Server) handleListProjects(c *gin.Context) {
	// Get all namespaces managed by Plate (with plate.io/managed=true label)
	namespaces, err := s.services.Kubernetes.GetNamespaces()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get namespaces"})
		return
	}

	// Use all Plate-managed namespaces (they already have the label)
	plateNamespaces := namespaces

	// Collect unique applications across all environments
	applicationMap := make(map[string]*ProjectResponse)

	for _, namespace := range plateNamespaces {
		// First try to get Plate-managed deployments
		plateDeployments, err := s.services.Kubernetes.GetClientset().AppsV1().Deployments(namespace).List(c, metav1.ListOptions{
			LabelSelector: "plate.io/managed=true",
		})
		if err != nil {
			continue
		}

		// Also get all other deployments in the namespace
		allDeployments, err := s.services.Kubernetes.GetClientset().AppsV1().Deployments(namespace).List(c, metav1.ListOptions{})
		if err != nil {
			continue
		}

		// Combine both lists, giving priority to Plate-managed ones
		var deployments []appsv1.Deployment
		deployments = append(deployments, plateDeployments.Items...)
		
		// Add non-Plate deployments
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
			appName := deployment.Labels["app"]
			runtime := deployment.Labels["runtime"]
			if appName == "" {
				appName = deployment.Name
			}
			if runtime == "" {
				runtime = "unknown"
			}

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
				// Add environment to existing app
				existing.Environments = append(existing.Environments, namespace)
				// Update status if this environment has issues
				if status != "active" {
					existing.Status = status
				}
			} else {
				// Create new application entry
				applicationMap[appName] = &ProjectResponse{
					ID:          uint(i + 1),
					Name:        appName,
					Description: fmt.Sprintf("%s application running on Kubernetes", strings.Title(runtime)),
					Repository:  fmt.Sprintf("https://github.com/yourorg/%s.git", appName),
					Runtime:     runtime,
					Status:      status,
					LastDeploy:  lastDeploy,
					Environments: []string{namespace},
				}
			}
		}
	}

	// Convert map to slice
	var projects []ProjectResponse
	for _, project := range applicationMap {
		projects = append(projects, *project)
	}

	c.JSON(http.StatusOK, projects)
}

func (s *Server) handleCreateProject(c *gin.Context) {
	c.JSON(http.StatusGone, gin.H{"error": "database-backed projects removed; use POST /api/v1/onboard"})
}

func (s *Server) handleGetProject(c *gin.Context) {
	c.JSON(http.StatusGone, gin.H{"error": "database-backed projects removed; use GET /api/v1/onboarded"})
}

func (s *Server) handleUpdateProject(c *gin.Context) {
	c.JSON(http.StatusGone, gin.H{"error": "database-backed projects removed"})
}

func (s *Server) handleDeleteProject(c *gin.Context) {
	c.JSON(http.StatusGone, gin.H{"error": "database-backed projects removed"})
}