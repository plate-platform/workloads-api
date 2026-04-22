package services

import (
	"fmt"

	"github.com/plate-platform/workloads-api/internal/config"
)

type Manager struct {
	config *config.Config

	// Active services (K8s-native)
	Kubernetes *KubernetesService
	ArgoCD     *ArgoCDService
	Helm       *HelmService
	Gitea      *GiteaService
	GitHub     *GitHubService
	Template   *TemplateService
	Onboarding *OnboardingService
	Registry   *RegistryService
}

func NewManager(cfg *config.Config) *Manager {
	manager := &Manager{config: cfg}

	manager.Kubernetes = NewKubernetesService(cfg.Kubernetes)
	manager.ArgoCD = NewArgoCDService(cfg.ArgoCD)
	manager.Helm = NewHelmService(cfg)
	manager.Gitea = NewGiteaService(cfg.Gitea)
	manager.GitHub = NewGitHubService(cfg.GitHub)
	manager.Template = NewTemplateService("templates")
	manager.Onboarding = NewOnboardingService(manager.GitHub, manager.Template, manager.Helm, manager.Kubernetes, cfg.ChartRepo, "")
	manager.Registry = NewRegistryService(manager.Kubernetes)

	return manager
}

func (m *Manager) Initialize() error {
	fmt.Println("Initializing Plate service manager...")

	if m.Kubernetes != nil {
		fmt.Println("Initializing Kubernetes service...")
		if err := m.Kubernetes.Initialize(); err != nil {
			fmt.Printf("Warning: Failed to initialize Kubernetes service: %v\n", err)
			fmt.Println("Continuing without Kubernetes integration...")
		} else {
			fmt.Println("Kubernetes service initialized successfully")
		}
	}

	return nil
}
