package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// handleGetDashboardStats returns aggregated statistics for the dashboard UI
func (s *Server) handleGetDashboardStats(c *gin.Context) {
	// Check if Supabase is enabled and fetch stats from there
	if s.services.IsSupabaseEnabled() {
		supabase := s.services.GetSupabaseClient()
		if supabase != nil {
			supabaseStats, err := supabase.GetDashboardStats()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":   "Failed to fetch stats from Supabase",
					"details": err.Error(),
				})
				return
			}

			// Calculate success rate
			successRate := 0.0
			if supabaseStats.TotalDeployments > 0 {
				successRate = float64(supabaseStats.SuccessDeployments) / float64(supabaseStats.TotalDeployments) * 100
			}

			c.JSON(http.StatusOK, DashboardStatsResponse{
				TotalProjects:      supabaseStats.TotalProjects,
				TotalDeployments:   supabaseStats.TotalDeployments,
				ActiveDeployments:  supabaseStats.ActiveDeployments,
				SuccessDeployments: supabaseStats.SuccessDeployments,
				FailedDeployments:  supabaseStats.FailedDeployments,
				TotalEnvironments:  supabaseStats.TotalEnvironments,
				SuccessRate:        successRate,
			})
			return
		}
	}

	// Return default stats if Supabase is not enabled
	// This provides basic mock data for testing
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
	health := SystemHealthResponse{
		DeploymentEngine: "healthy",
		GitRepository:    "healthy",
		BuildPipeline:    "healthy",
		Monitoring:       "warning",
		LoadBalancer:     "healthy",
	}

	// Check Supabase health if enabled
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

	c.JSON(http.StatusOK, health)
}

// handleListProjectsFromSupabase handles listing projects from Supabase
func (s *Server) handleListProjectsFromSupabase(c *gin.Context) {
	if !s.services.IsSupabaseEnabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Supabase is not enabled",
		})
		return
	}

	supabase := s.services.GetSupabaseClient()
	projects, err := supabase.ListProjects()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch projects from Supabase",
			"details": err.Error(),
		})
		return
	}

	// Convert to ProjectResponse for UI
	var responses []ProjectResponse
	for _, p := range projects {
		responses = append(responses, ProjectResponse{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
			Repository:  p.Repository,
			Runtime:     p.Runtime,
			Status:      "active",
			CreatedAt:   p.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, responses)
}

// handleListDeploymentsFromSupabase handles listing deployments from Supabase
func (s *Server) handleListDeploymentsFromSupabase(c *gin.Context) {
	if !s.services.IsSupabaseEnabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Supabase is not enabled",
		})
		return
	}

	supabase := s.services.GetSupabaseClient()
	deployments, err := supabase.ListDeployments()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch deployments from Supabase",
			"details": err.Error(),
		})
		return
	}

	// Convert to DeploymentResponse for UI
	var responses []DeploymentResponse
	for _, d := range deployments {
		responses = append(responses, DeploymentResponse{
			ID:          d.ID,
			Application: d.Project.Name,
			Environment: d.Environment.Name,
			Version:     d.Version,
			Status:      d.Status,
			URL:         d.URL,
			DeployedAt:  d.CreatedAt.Format("2006-01-02 15:04"),
		})
	}

	c.JSON(http.StatusOK, responses)
}

// handleListEnvironmentsFromSupabase handles listing environments from Supabase
func (s *Server) handleListEnvironmentsFromSupabase(c *gin.Context) {
	if !s.services.IsSupabaseEnabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Supabase is not enabled",
		})
		return
	}

	supabase := s.services.GetSupabaseClient()
	environments, err := supabase.ListEnvironments()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch environments from Supabase",
			"details": err.Error(),
		})
		return
	}

	// Convert to EnvironmentResponse for UI
	var responses []EnvironmentResponse
	for _, e := range environments {
		envType := "development"
		if e.Name == "staging" {
			envType = "staging"
		} else if e.Name == "production" {
			envType = "production"
		}

		responses = append(responses, EnvironmentResponse{
			ID:     e.ID,
			Name:   e.Name,
			Type:   envType,
			Region: "default",
			Status: "active",
		})
	}

	c.JSON(http.StatusOK, responses)
}

// handleSupabaseQuery handles generic queries to Supabase tables
// This allows the UI to fetch any data from Supabase
func (s *Server) handleSupabaseQuery(c *gin.Context) {
	if !s.services.IsSupabaseEnabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Supabase is not enabled",
		})
		return
	}

	table := c.Param("table")
	if table == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Table name is required",
		})
		return
	}

	supabase := s.services.GetSupabaseClient()
	data, err := supabase.QueryTable(table, c.Request.URL.Query())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to query Supabase",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, data)
}
