package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (s *Server) handleListEnvironments(c *gin.Context) {
	// Get namespaces managed by Plate
	namespaces, err := s.services.Kubernetes.GetClientset().CoreV1().Namespaces().List(c, metav1.ListOptions{
		LabelSelector: "plate.io/managed=true",
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get namespaces"})
		return
	}

	var environments []EnvironmentResponse
	for i, ns := range namespaces.Items {
		envType := ns.Labels["environment"]
		if envType == "" {
			envType = ns.Name
		}

		// Determine status based on namespace phase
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

	c.JSON(http.StatusOK, environments)
}

func (s *Server) handleCreateEnvironment(c *gin.Context) {
	c.JSON(http.StatusGone, gin.H{"error": "database-backed environments removed; environments are Kubernetes namespaces"})
}

func (s *Server) handleGetEnvironment(c *gin.Context) {
	c.JSON(http.StatusGone, gin.H{"error": "database-backed environments removed; use GET /api/v1/environments"})
}

func (s *Server) handleUpdateEnvironment(c *gin.Context) {
	c.JSON(http.StatusGone, gin.H{"error": "database-backed environments removed"})
}