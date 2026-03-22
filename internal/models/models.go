package models

import (
	"time"

	"gorm.io/gorm"
)

// Project represents an application that can be deployed to various platforms/environments
type Project struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"uniqueIndex;not null"`
	Description string    `json:"description"`
	Repository  string    `json:"repository"`
	Runtime     string    `json:"runtime"`
	BuildCmd    string    `json:"build_cmd"`
	StartCmd    string    `json:"start_cmd"`
	Port        int       `json:"port"`
	EnvVars     string    `json:"env_vars" gorm:"type:text"` // JSON string
	
	// Platform association - links app to infrastructure platform
	PlatformID   string    `json:"platform_id,omitempty"`    // References Platform from origin
	PlatformName string    `json:"platform_name,omitempty"`  // Denormalized for quick access
	
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	
	Deployments []Deployment `json:"deployments,omitempty" gorm:"foreignKey:ProjectID"`
}

// Environment represents a deployment target (dev, staging, production)
// Environments are now linked to Platforms from origin
type Environment struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"uniqueIndex;not null"`
	Namespace string    `json:"namespace"`
	Domain    string    `json:"domain"`
	
	// Platform association - links environment to infrastructure platform
	PlatformID   string `json:"platform_id,omitempty"`   // References Platform from origin
	PlatformName string `json:"platform_name,omitempty"` // Denormalized for quick access
	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	
	Deployments []Deployment `json:"deployments,omitempty" gorm:"foreignKey:EnvironmentID"`
}

// Deployment represents a deployment of a Project to an Environment
// This is the bridge between Applications and Infrastructure
type Deployment struct {
	ID            uint        `json:"id" gorm:"primaryKey"`
	ProjectID     uint        `json:"project_id"`
	EnvironmentID uint        `json:"environment_id"`
	Version       string      `json:"version"`
	Status        string      `json:"status"` // pending, running, success, failed
	URL           string      `json:"url"`
	LogURL        string      `json:"log_url"`
	ArgoAppName   string      `json:"argo_app_name"`
	HelmRelease   string      `json:"helm_release"`
	
	// Platform association - denormalized for efficient queries
	PlatformID   string `json:"platform_id,omitempty"`   // References Platform from origin
	PlatformName string `json:"platform_name,omitempty"` // Denormalized for quick access
	
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
	
	Project     Project     `json:"project,omitempty" gorm:"foreignKey:ProjectID"`
	Environment Environment `json:"environment,omitempty" gorm:"foreignKey:EnvironmentID"`
}

type DeploymentLog struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	DeploymentID uint      `json:"deployment_id"`
	Level        string    `json:"level"` // info, warning, error
	Message      string    `json:"message" gorm:"type:text"`
	Timestamp    time.Time `json:"timestamp"`
	
	Deployment Deployment `json:"deployment,omitempty" gorm:"foreignKey:DeploymentID"`
}

type Repository struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	ProjectID   uint      `json:"project_id"`
	Name        string    `json:"name"`
	URL         string    `json:"url"`
	CloneURL    string    `json:"clone_url"`
	Branch      string    `json:"branch"`
	GiteaRepoID int       `json:"gitea_repo_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	
	Project Project `json:"project,omitempty" gorm:"foreignKey:ProjectID"`
}

// ImageDeployment represents a deployment from a pre-built container image
type ImageDeployment struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	Name         string         `json:"name" gorm:"uniqueIndex;not null"`
	Namespace    string         `json:"namespace"`
	Image        string         `json:"image" gorm:"not null"` // Full image reference (registry/repo:tag)
	ImageTag     string         `json:"image_tag"`
	Port         int            `json:"port"`
	Replicas     int            `json:"replicas" gorm:"default:1"`
	HelmChart    string         `json:"helm_chart" gorm:"default:plate-app"`
	HelmRelease  string         `json:"helm_release"`
	Status       string         `json:"status"` // pending, deploying, running, failed, stopped
	IngressHost  string         `json:"ingress_host"`
	EnvVars      string         `json:"env_vars" gorm:"type:text"` // JSON string
	Resources    string         `json:"resources" gorm:"type:text"` // JSON string for CPU/memory limits
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

// ImageRegistry represents a Docker registry configuration
type ImageRegistry struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"uniqueIndex;not null"`
	Type        string         `json:"type" gorm:"not null"` // docker-hub, ecr, gcr, harbor, private
	Registry    string         `json:"registry"`             // Registry URL (e.g., docker.io, 123456.dkr.ecr.us-east-1.amazonaws.com)
	Username    string         `json:"username,omitempty"`
	Password    string         `json:"-"`                                      // Never expose in JSON
	Email       string         `json:"email,omitempty"`
	SecretName  string         `json:"secret_name"`                            // Kubernetes secret name
	Namespace   string         `json:"namespace" gorm:"default:default"`       // Namespace where secret is created
	IsDefault   bool           `json:"is_default" gorm:"default:false"`
	Description string         `json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}