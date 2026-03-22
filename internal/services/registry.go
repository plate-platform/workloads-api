package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/plate-platform/workloads-api/internal/models"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// RegistryService handles Docker registry operations
type RegistryService struct {
	kubernetesService *KubernetesService
}

// NewRegistryService creates a new RegistryService
func NewRegistryService(kubernetesService *KubernetesService) *RegistryService {
	return &RegistryService{
		kubernetesService: kubernetesService,
	}
}

// DockerConfigJSON represents the structure of .dockerconfigjson
type DockerConfigJSON struct {
	Auths map[string]DockerAuth `json:"auths"`
}

// DockerAuth represents authentication for a single registry
type DockerAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email,omitempty"`
	Auth     string `json:"auth"` // base64(username:password)
}

// CreateOrUpdateSecret creates or updates a Kubernetes secret for the registry
func (s *RegistryService) CreateOrUpdateSecret(ctx context.Context, registry *models.ImageRegistry) error {
	// Generate secret name if not provided
	if registry.SecretName == "" {
		registry.SecretName = fmt.Sprintf("%s-registry-secret", registry.Name)
	}

	// Use plate-system namespace for all registry secrets
	if registry.Namespace == "" {
		registry.Namespace = s.kubernetesService.GetSystemNamespace()
	}

	// Determine registry server URL
	registryURL := registry.Registry
	if registryURL == "" {
		// Default based on type
		switch registry.Type {
		case "docker-hub":
			registryURL = "https://index.docker.io/v1/"
		case "gcr":
			registryURL = "gcr.io"
		case "ecr":
			// ECR URL should be provided in registry field
			registryURL = registry.Registry
		default:
			registryURL = registry.Registry
		}
	}

	// Create auth string: base64(username:password)
	auth := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", registry.Username, registry.Password)))

	// Create dockerconfigjson
	dockerConfig := DockerConfigJSON{
		Auths: map[string]DockerAuth{
			registryURL: {
				Username: registry.Username,
				Password: registry.Password,
				Email:    registry.Email,
				Auth:     auth,
			},
		},
	}

	dockerConfigJSON, err := json.Marshal(dockerConfig)
	if err != nil {
		return fmt.Errorf("failed to marshal docker config: %w", err)
	}

	// Create Kubernetes secret with all metadata in annotations
	isDefault := "false"
	if registry.IsDefault {
		isDefault = "true"
	}

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      registry.SecretName,
			Namespace: registry.Namespace,
			Labels: map[string]string{
				"plate.io/managed":       "true",
				"plate.io/registry-name": registry.Name,
				"plate.io/registry-type": registry.Type,
				"plate.io/is-default":    isDefault,
			},
			Annotations: map[string]string{
				"plate.io/registry-name":        registry.Name,
				"plate.io/registry-type":        registry.Type,
				"plate.io/registry-url":         registryURL,
				"plate.io/registry-username":    registry.Username,
				"plate.io/registry-email":       registry.Email,
				"plate.io/registry-description": registry.Description,
				"plate.io/is-default":           isDefault,
			},
		},
		Type: corev1.SecretTypeDockerConfigJson,
		Data: map[string][]byte{
			corev1.DockerConfigJsonKey: dockerConfigJSON,
		},
	}

	// Get clientset from KubernetesService
	clientset := s.kubernetesService.GetClientset()
	if clientset == nil {
		return fmt.Errorf("kubernetes client not initialized")
	}

	// Try to get existing secret
	existingSecret, err := clientset.CoreV1().Secrets(registry.Namespace).Get(ctx, registry.SecretName, metav1.GetOptions{})
	if err != nil {
		// Secret doesn't exist, create it
		_, err = clientset.CoreV1().Secrets(registry.Namespace).Create(ctx, secret, metav1.CreateOptions{})
		if err != nil {
			return fmt.Errorf("failed to create secret: %w", err)
		}
		return nil
	}

	// Secret exists, update it
	existingSecret.Data = secret.Data
	existingSecret.Labels = secret.Labels
	existingSecret.Annotations = secret.Annotations
	_, err = clientset.CoreV1().Secrets(registry.Namespace).Update(ctx, existingSecret, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update secret: %w", err)
	}

	return nil
}

// DeleteSecret deletes the Kubernetes secret for the registry
func (s *RegistryService) DeleteSecret(ctx context.Context, secretName, namespace string) error {
	clientset := s.kubernetesService.GetClientset()
	if clientset == nil {
		return fmt.Errorf("kubernetes client not initialized")
	}

	err := clientset.CoreV1().Secrets(namespace).Delete(ctx, secretName, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete secret: %w", err)
	}
	return nil
}

// GetImagePullSecretName returns the secret name for a registry
func (s *RegistryService) GetImagePullSecretName(registryName string) string {
	return fmt.Sprintf("%s-registry-secret", registryName)
}

// ListRegistries lists all registry secrets from Kubernetes
func (s *RegistryService) ListRegistries(ctx context.Context, namespace string) ([]*models.ImageRegistry, error) {
	clientset := s.kubernetesService.GetClientset()
	if clientset == nil {
		return nil, fmt.Errorf("kubernetes client not initialized")
	}

	// List all secrets with plate.io/managed=true label
	secrets, err := clientset.CoreV1().Secrets(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: "plate.io/managed=true,plate.io/registry-name",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list secrets: %w", err)
	}

	var registries []*models.ImageRegistry
	for _, secret := range secrets.Items {
		registry := secretToRegistry(&secret)
		if registry != nil {
			registries = append(registries, registry)
		}
	}

	return registries, nil
}

// GetRegistry gets a specific registry by name from Kubernetes
func (s *RegistryService) GetRegistry(ctx context.Context, name, namespace string) (*models.ImageRegistry, error) {
	clientset := s.kubernetesService.GetClientset()
	if clientset == nil {
		return nil, fmt.Errorf("kubernetes client not initialized")
	}

	secretName := fmt.Sprintf("%s-registry-secret", name)
	secret, err := clientset.CoreV1().Secrets(namespace).Get(ctx, secretName, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get secret: %w", err)
	}

	return secretToRegistry(secret), nil
}

// secretToRegistry converts a Kubernetes secret to ImageRegistry model
func secretToRegistry(secret *corev1.Secret) *models.ImageRegistry {
	if secret.Annotations == nil {
		return nil
	}

	isDefault := secret.Annotations["plate.io/is-default"] == "true"

	return &models.ImageRegistry{
		Name:        secret.Annotations["plate.io/registry-name"],
		Type:        secret.Annotations["plate.io/registry-type"],
		Registry:    secret.Annotations["plate.io/registry-url"],
		Username:    secret.Annotations["plate.io/registry-username"],
		Email:       secret.Annotations["plate.io/registry-email"],
		Description: secret.Annotations["plate.io/registry-description"],
		SecretName:  secret.Name,
		Namespace:   secret.Namespace,
		IsDefault:   isDefault,
		CreatedAt:   secret.CreationTimestamp.Time,
	}
}
