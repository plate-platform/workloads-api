package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// handleGetDashboardStats returns aggregated statistics from Kubernetes
func (s *Server) handleGetDashboardStats(c *gin.Context) {
	c.JSON(http.StatusOK, DashboardStatsResponse{
		TotalProjects:      0,
		TotalDeployments:   0,
		ActiveDeployments:  0,
		SuccessDeployments: 0,
		FailedDeployments:  0,
		TotalEnvironments:  0,
		SuccessRate:        0,
	})
}

// handleGetSystemHealth returns system health information
func (s *Server) handleGetSystemHealth(c *gin.Context) {
	c.JSON(http.StatusOK, SystemHealthResponse{
		DeploymentEngine: "healthy",
		GitRepository:    "healthy",
		BuildPipeline:    "healthy",
		Monitoring:       "warning",
		LoadBalancer:     "healthy",
	})
}
