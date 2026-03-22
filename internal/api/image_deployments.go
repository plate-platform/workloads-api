package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/plate-platform/workloads-api/internal/models"
	"github.com/plate-platform/workloads-api/internal/services"
)

// ImageDeploymentsAPI handles image deployment endpoints
type ImageDeploymentsAPI struct {
	helmService *services.HelmService
	db          interface{} // Replace with your database instance type
}

// NewImageDeploymentsAPI creates a new ImageDeploymentsAPI
func NewImageDeploymentsAPI(helmService *services.HelmService, db interface{}) *ImageDeploymentsAPI {
	return &ImageDeploymentsAPI{
		helmService: helmService,
		db:          db,
	}
}

// CreateImageDeploymentRequest represents the request body for creating an image deployment
type CreateImageDeploymentRequest struct {
	Name        string            `json:"name" binding:"required"`
	Namespace   string            `json:"namespace" binding:"required"`
	Image       string            `json:"image" binding:"required"`
	ImageTag    string            `json:"image_tag"`
	Port        int               `json:"port" binding:"required"`
	Replicas    int               `json:"replicas"`
	HelmChart   string            `json:"helm_chart"`
	IngressHost string            `json:"ingress_host"`
	EnvVars     map[string]string `json:"env_vars"`
	Resources   map[string]string `json:"resources"`
}

// HandleCreateImageDeployment creates a new image deployment
func (api *ImageDeploymentsAPI) HandleCreateImageDeployment(c *gin.Context) {
	var req CreateImageDeploymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set defaults
	if req.Replicas == 0 {
		req.Replicas = 1
	}
	if req.ImageTag == "" {
		req.ImageTag = "latest"
	}
	if req.HelmChart == "" {
		req.HelmChart = "https://github.com/plate-platform/plate-app-charts/raw/main/charts/plate-app"
	}

	// Build full image reference
	fullImage := req.Image
	if req.ImageTag != "" {
		fullImage = req.Image + ":" + req.ImageTag
	}

	// Create deployment record
	deployment := &models.ImageDeployment{
		Name:        req.Name,
		Namespace:   req.Namespace,
		Image:       req.Image,
		ImageTag:    req.ImageTag,
		Port:        req.Port,
		Replicas:    req.Replicas,
		HelmChart:   req.HelmChart,
		HelmRelease: req.Name, // Use deployment name as release name
		Status:      "deploying",
		IngressHost: req.IngressHost,
	}

	// Convert maps to JSON strings
	if len(req.EnvVars) > 0 {
		if envVarsJSON, err := json.Marshal(req.EnvVars); err == nil {
			deployment.EnvVars = string(envVarsJSON)
		}
	}
	if len(req.Resources) > 0 {
		if resourcesJSON, err := json.Marshal(req.Resources); err == nil {
			deployment.Resources = string(resourcesJSON)
		}
	}

	// Deploy using Helm
	deployReq := &services.DeployImageRequest{
		Name:        req.Name,
		Namespace:   req.Namespace,
		Image:       fullImage,
		Port:        req.Port,
		Replicas:    req.Replicas,
		IngressHost: req.IngressHost,
		ChartPath:   req.HelmChart,
	}

	if err := api.helmService.InstallPlateApp(c.Request.Context(), deployReq); err != nil {
		deployment.Status = "failed"
		// TODO: Update database
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	deployment.Status = "deployed"
	// TODO: Update database

	c.JSON(http.StatusCreated, gin.H{
		"message":    "Image deployment created successfully",
		"deployment": deployment,
	})
}

// HandleListImageDeployments lists all image deployments
func (api *ImageDeploymentsAPI) HandleListImageDeployments(c *gin.Context) {
	var deployments []models.ImageDeployment
	
	// TODO: Query from database
	// if err := api.db.Find(&deployments).Error; err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	// 	return
	// }

	c.JSON(http.StatusOK, gin.H{
		"deployments": deployments,
		"total":       len(deployments),
	})
}

// HandleGetImageDeployment gets a specific image deployment
func (api *ImageDeploymentsAPI) HandleGetImageDeployment(c *gin.Context) {
	id := c.Param("id")
	deploymentID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid deployment ID"})
		return
	}

	var deployment models.ImageDeployment
	// TODO: Query from database
	// if err := api.db.First(&deployment, deploymentID).Error; err != nil {
	// 	c.JSON(http.StatusNotFound, gin.H{"error": "Deployment not found"})
	// 	return
	// }

	// Get Helm release status
	release, err := api.helmService.GetReleaseStatus(c.Request.Context(), deployment.HelmRelease, deployment.Namespace)
	if err == nil {
		deployment.Status = release.Status
		// TODO: Update database
	}

	_ = deploymentID // Suppress unused variable warning
	c.JSON(http.StatusOK, gin.H{"deployment": deployment})
}

// HandleUpdateImageDeployment updates an existing image deployment
func (api *ImageDeploymentsAPI) HandleUpdateImageDeployment(c *gin.Context) {
	id := c.Param("id")
	deploymentID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid deployment ID"})
		return
	}

	var req CreateImageDeploymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var deployment models.ImageDeployment
	// TODO: Query from database
	// if err := api.db.First(&deployment, deploymentID).Error; err != nil {
	// 	c.JSON(http.StatusNotFound, gin.H{"error": "Deployment not found"})
	// 	return
	// }

	// Update fields
	deployment.Image = req.Image
	deployment.ImageTag = req.ImageTag
	deployment.Port = req.Port
	deployment.Replicas = req.Replicas
	deployment.IngressHost = req.IngressHost
	deployment.Status = "updating"

	// Convert maps to JSON strings
	if len(req.EnvVars) > 0 {
		if envVarsJSON, err := json.Marshal(req.EnvVars); err == nil {
			deployment.EnvVars = string(envVarsJSON)
		}
	}
	if len(req.Resources) > 0 {
		if resourcesJSON, err := json.Marshal(req.Resources); err == nil {
			deployment.Resources = string(resourcesJSON)
		}
	}

	// TODO: Update database
	// if err := api.db.Save(&deployment).Error; err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	// 	return
	// }

	// Upgrade using Helm
	fullImage := req.Image
	if req.ImageTag != "" {
		fullImage = req.Image + ":" + req.ImageTag
	}

	deployReq := &services.DeployImageRequest{
		Name:        deployment.Name,
		Namespace:   deployment.Namespace,
		Image:       fullImage,
		Port:        req.Port,
		Replicas:    req.Replicas,
		IngressHost: req.IngressHost,
		ChartPath:   deployment.HelmChart,
	}

	if err := api.helmService.UpgradePlateApp(c.Request.Context(), deployReq); err != nil {
		deployment.Status = "failed"
		// TODO: Update database
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	deployment.Status = "deployed"
	// TODO: Update database

	_ = deploymentID // Suppress unused variable warning
	c.JSON(http.StatusOK, gin.H{
		"message":    "Image deployment updated successfully",
		"deployment": deployment,
	})
}

// HandleDeleteImageDeployment deletes an image deployment
func (api *ImageDeploymentsAPI) HandleDeleteImageDeployment(c *gin.Context) {
	id := c.Param("id")
	deploymentID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid deployment ID"})
		return
	}

	var deployment models.ImageDeployment
	// TODO: Query from database
	// if err := api.db.First(&deployment, deploymentID).Error; err != nil {
	// 	c.JSON(http.StatusNotFound, gin.H{"error": "Deployment not found"})
	// 	return
	// }

	// Uninstall Helm release
	if err := api.helmService.UninstallPlateApp(c.Request.Context(), deployment.HelmRelease, deployment.Namespace); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// TODO: Delete from database
	// if err := api.db.Delete(&deployment).Error; err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	// 	return
	// }

	_ = deploymentID // Suppress unused variable warning
	c.JSON(http.StatusOK, gin.H{"message": "Image deployment deleted successfully"})
}
