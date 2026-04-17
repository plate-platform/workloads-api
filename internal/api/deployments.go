package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (s *Server) handleListDeployments(c *gin.Context) {
	// Get deployments from all Plate-managed namespaces
	namespaces := []string{"dev", "staging", "production"}
	var allDeployments []DeploymentResponse

	for _, namespace := range namespaces {
		deployments, err := s.services.Kubernetes.GetClientset().AppsV1().Deployments(namespace).List(c, metav1.ListOptions{
			LabelSelector: "plate.io/managed=true",
		})
		if err != nil {
			continue
		}

		for i, deployment := range deployments.Items {
			appName := deployment.Labels["app"]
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
			if deployment.CreationTimestamp.Time.IsZero() == false {
				deployedAt = deployment.CreationTimestamp.Format("2006-01-02 15:04")
			}

			// Generate URL for web services
			url := ""
			if strings.Contains(appName, "web") || strings.Contains(appName, "frontend") {
				url = fmt.Sprintf("https://%s.%s.yourapp.com", appName, namespace)
			} else if strings.Contains(appName, "api") {
				url = fmt.Sprintf("https://api.%s.yourapp.com", namespace)
			}

			allDeployments = append(allDeployments, DeploymentResponse{
				ID:                uint(len(allDeployments) + i + 1),
				Application:       appName,
				Environment:       namespace,
				Version:           version,
				Status:            status,
				URL:               url,
				DeployedAt:        deployedAt,
				Duration:          "N/A",
				DesiredReplicas:   *deployment.Spec.Replicas,
				ReadyReplicas:     deployment.Status.ReadyReplicas,
				AvailableReplicas: deployment.Status.AvailableReplicas,
			})
		}
	}

	c.JSON(http.StatusOK, allDeployments)
}

func (s *Server) handleCreateDeployment(c *gin.Context) {
	c.JSON(http.StatusGone, gin.H{"error": "database-backed deployments removed; use POST /api/v1/onboard"})
}

func (s *Server) handleGetDeployment(c *gin.Context) {
	c.JSON(http.StatusGone, gin.H{"error": "database-backed deployments removed; use GET /api/v1/onboarded"})
}

func (s *Server) handleDeleteDeployment(c *gin.Context) {
	c.JSON(http.StatusGone, gin.H{"error": "database-backed deployments removed"})
}

func (s *Server) handleGetDeploymentLogs(c *gin.Context) {
	c.JSON(http.StatusGone, gin.H{"error": "database-backed deployment logs removed"})
}

func (s *Server) handleDeploy(c *gin.Context) {
	c.JSON(http.StatusGone, gin.H{"error": "database-backed deploy removed; use POST /api/v1/onboard"})
}

func (s *Server) handleGetStatus(c *gin.Context) {
	env := c.Query("env")
	detailed := c.Query("detailed") == "true"

	if detailed {
		// Return detailed status from Kubernetes
		namespaces := []string{"dev", "staging", "production"}
		if env != "" {
			namespaces = []string{env}
		}

		var statuses []DetailedStatusResponse
		for _, namespace := range namespaces {
			deployments, err := s.services.Kubernetes.GetClientset().AppsV1().Deployments(namespace).List(c, metav1.ListOptions{
				LabelSelector: "plate.io/managed=true",
			})
			if err != nil {
				continue
			}

			var applications []ApplicationStatusResponse
			overallStatus := "healthy"

			for _, deployment := range deployments.Items {
				appName := deployment.Labels["app"]
				if appName == "" {
					appName = deployment.Name
				}
				version := deployment.Labels["version"]
				if version == "" {
					version = "latest"
				}

				status := "live"
				health := "healthy"
				uptime := "99.9%"
				
				if deployment.Status.ReadyReplicas == 0 {
					status = "failed"
					health = "unhealthy"
					uptime = "0%"
					overallStatus = "degraded"
				} else if deployment.Status.ReadyReplicas < *deployment.Spec.Replicas {
					status = "building"
					health = "unknown"
					uptime = "N/A"
					if overallStatus == "healthy" {
						overallStatus = "degraded"
					}
				}

				url := ""
				if strings.Contains(appName, "web") || strings.Contains(appName, "frontend") {
					url = fmt.Sprintf("https://%s.%s.yourapp.com", appName, namespace)
				} else if strings.Contains(appName, "api") {
					url = fmt.Sprintf("https://api.%s.yourapp.com", namespace)
				}

				lastUpdate := "unknown"
				if !deployment.CreationTimestamp.Time.IsZero() {
					lastUpdate = deployment.CreationTimestamp.Format("2006-01-02 15:04")
				}

				applications = append(applications, ApplicationStatusResponse{
					Application: appName,
					Environment: namespace,
					Status:      status,
					Health:      health,
					URL:         url,
					Version:     version,
					Uptime:      uptime,
					LastUpdate:  lastUpdate,
				})
			}

			if len(applications) > 0 {
				statuses = append(statuses, DetailedStatusResponse{
					Environment:  namespace,
					Region:       "local",
					Status:       overallStatus,
					Applications: applications,
					LastUpdate:   "2025-09-22T10:30:00Z",
				})
			}
		}

		c.JSON(http.StatusOK, statuses)
		return
	}

	// Return simple status from Kubernetes
	namespaces := []string{"dev", "staging", "production"}
	status := gin.H{}

	for _, namespace := range namespaces {
		deployments, err := s.services.Kubernetes.GetClientset().AppsV1().Deployments(namespace).List(c, metav1.ListOptions{
			LabelSelector: "plate.io/managed=true",
		})
		if err != nil {
			continue
		}

		for _, deployment := range deployments.Items {
			appName := deployment.Labels["app"]
			if appName == "" {
				appName = deployment.Name
			}

			key := fmt.Sprintf("%s-%s", appName, namespace)
			deploymentStatus := "live"
			
			if deployment.Status.ReadyReplicas == 0 {
				deploymentStatus = "failed"
			} else if deployment.Status.ReadyReplicas < *deployment.Spec.Replicas {
				deploymentStatus = "building"
			}

			status[key] = deploymentStatus
		}
	}

	// Filter by environment if specified
	if env != "" {
		filtered := gin.H{}
		for key, value := range status {
			if strings.Contains(key, "-"+env) {
				filtered[key] = value
			}
		}
		c.JSON(http.StatusOK, filtered)
		return
	}

	c.JSON(http.StatusOK, status)
}