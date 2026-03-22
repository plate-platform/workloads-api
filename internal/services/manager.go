package services

import (
	"fmt"

	"github.com/plate-platform/workloads-api/internal/config"
	"github.com/plate-platform/workloads-api/internal/database"
	"gorm.io/gorm"
)

type Manager struct {
	config         *config.Config
	db             *gorm.DB
	supabaseClient *database.SupabaseClient
	Project        *ProjectService
	Deployment     *DeploymentService
	Environment    *EnvironmentService
	Kubernetes     *KubernetesService
	ArgoCD         *ArgoCDService
	Helm           *HelmService
	Gitea          *GiteaService
	Registry       *RegistryService
}

// NewManager creates a new service manager with GORM database
func NewManager(cfg *config.Config, db *gorm.DB) *Manager {
	manager := &Manager{
		config: cfg,
		db:     db,
	}

	// Initialize services (skip database-dependent services for development)
	if db != nil {
		manager.Project = NewProjectService(db)
		manager.Environment = NewEnvironmentService(db)
		manager.Deployment = NewDeploymentService(db, nil, nil, nil, nil)
	}

	manager.Kubernetes = NewKubernetesService(cfg.Kubernetes)
	manager.ArgoCD = NewArgoCDService(cfg.ArgoCD)
	manager.Helm = NewHelmService(cfg)
	manager.Gitea = NewGiteaService(cfg.Gitea)
	manager.Registry = NewRegistryService(manager.Kubernetes)

	return manager
}

// NewManagerWithSupabase creates a new service manager with Supabase client
func NewManagerWithSupabase(cfg *config.Config, supabaseClient *database.SupabaseClient) *Manager {
	manager := &Manager{
		config:         cfg,
		supabaseClient: supabaseClient,
	}

	manager.Kubernetes = NewKubernetesService(cfg.Kubernetes)
	manager.ArgoCD = NewArgoCDService(cfg.ArgoCD)
	manager.Helm = NewHelmService(cfg)
	manager.Gitea = NewGiteaService(cfg.Gitea)
	manager.Registry = NewRegistryService(manager.Kubernetes)

	return manager
}

// GetSupabaseClient returns the Supabase client (may be nil)
func (m *Manager) GetSupabaseClient() *database.SupabaseClient {
	return m.supabaseClient
}

// IsSupabaseEnabled returns true if Supabase is being used
func (m *Manager) IsSupabaseEnabled() bool {
	return m.supabaseClient != nil
}

// GetDB returns the GORM database (may be nil)
func (m *Manager) GetDB() *gorm.DB {
	return m.db
}

func (m *Manager) Initialize() error {
	fmt.Println("Initializing Plate service manager...")

	// Check Supabase connection if enabled
	if m.supabaseClient != nil {
		fmt.Println("Verifying Supabase connection...")
		if err := m.supabaseClient.Ping(); err != nil {
			fmt.Printf("Warning: Failed to connect to Supabase: %v\n", err)
			fmt.Println("Continuing without Supabase integration...")
		} else {
			fmt.Println("Supabase connection verified successfully")
		}
	}

	// Initialize Kubernetes service
	if m.Kubernetes != nil {
		fmt.Println("Initializing Kubernetes service...")
		if err := m.Kubernetes.Initialize(); err != nil {
			fmt.Printf("Warning: Failed to initialize Kubernetes service: %v\n", err)
			fmt.Println("Continuing without Kubernetes integration...")
		} else {
			fmt.Println("Kubernetes service initialized successfully")
		}
	}

	// For development, skip other service initializations
	// TODO: Enable ArgoCD, Helm, and Gitea when implementing real integrations

	return nil
}