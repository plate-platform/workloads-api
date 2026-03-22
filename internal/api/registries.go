package api

import (
	"context"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/plate-platform/workloads-api/internal/models"
	"github.com/plate-platform/workloads-api/internal/registry"
)

// ===== Image Registries =====

type CreateRegistryRequest struct {
	Body struct {
		Name        string `json:"name" doc:"Registry name" minLength:"1" maxLength:"50" example:"my-docker-hub"`
		Type        string `json:"type" doc:"Registry type" enum:"docker-hub,ecr,gcr,harbor,private" example:"docker-hub"`
		Registry    string `json:"registry,omitempty" doc:"Registry URL (optional for docker-hub)" example:"docker.io"`
		Username    string `json:"username" doc:"Registry username" example:"myuser"`
		Password    string `json:"password" doc:"Registry password or token" example:"dckr_pat_xxxxx"`
		Email       string `json:"email,omitempty" doc:"Email address" example:"user@example.com"`
		IsDefault   bool   `json:"is_default,omitempty" doc:"Set as default registry"`
		Description string `json:"description,omitempty" doc:"Registry description" example:"Production Docker Hub registry"`
	}
}

type UpdateRegistryRequest struct {
	Name string `path:"name" doc:"Registry name"`
	Body struct {
		Name        string `json:"name,omitempty" doc:"Registry name" minLength:"1" maxLength:"50"`
		Type        string `json:"type,omitempty" doc:"Registry type" enum:"docker-hub,ecr,gcr,harbor,private"`
		Registry    string `json:"registry,omitempty" doc:"Registry URL"`
		Username    string `json:"username,omitempty" doc:"Registry username"`
		Password    string `json:"password,omitempty" doc:"Registry password or token"`
		Email       string `json:"email,omitempty" doc:"Email address"`
		IsDefault   bool   `json:"is_default,omitempty" doc:"Set as default registry"`
		Description string `json:"description,omitempty" doc:"Registry description"`
	}
}

type GetRegistryRequest struct {
	Name string `path:"name" doc:"Registry name"`
}

type DeleteRegistryRequest struct {
	Name string `path:"name" doc:"Registry name"`
}

type RegistryResponse struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Registry    string `json:"registry"`
	Username    string `json:"username"`
	Email       string `json:"email,omitempty"`
	SecretName  string `json:"secret_name"`
	Namespace   string `json:"namespace"`
	IsDefault   bool   `json:"is_default"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}

type ListRegistriesResponse struct {
	Body struct {
		Registries []RegistryResponse `json:"registries" doc:"List of image registries"`
		Total      int                `json:"total" doc:"Total number of registries"`
	}
}

type RegistryResponseWrapper struct {
	Body struct {
		Registry RegistryResponse `json:"registry" doc:"Image registry details"`
	}
}

func (s *Server) HumaCreateRegistry(ctx context.Context, input *CreateRegistryRequest) (*RegistryResponseWrapper, error) {
	// Check if registry with this name already exists
	namespace := s.services.Kubernetes.GetSystemNamespace()
	existingRegistry, _ := s.services.Registry.GetRegistry(ctx, input.Body.Name, namespace)
	if existingRegistry != nil {
		return nil, huma.Error409Conflict("A registry with this name already exists. Please choose a different name.")
	}

	registry := &models.ImageRegistry{
		Name:        input.Body.Name,
		Type:        input.Body.Type,
		Registry:    input.Body.Registry,
		Username:    input.Body.Username,
		Password:    input.Body.Password,
		Email:       input.Body.Email,
		Namespace:   namespace,
		IsDefault:   input.Body.IsDefault,
		Description: input.Body.Description,
	}

	// If setting as default, unset other defaults
	if registry.IsDefault {
		// TODO: Implement database update to set other registries' IsDefault to false
	}

	// Create Kubernetes secret
	if err := s.services.Registry.CreateOrUpdateSecret(ctx, registry); err != nil {
		return nil, huma.Error500InternalServerError("Failed to create Kubernetes secret", err)
	}

	// TODO: Save to database when available
	// db := s.services.GetDB()
	// if db != nil {
	// 	if err := db.Create(registry).Error; err != nil {
	// 		return nil, huma.Error500InternalServerError("Failed to save registry", err)
	// 	}
	// }

	return &RegistryResponseWrapper{
		Body: struct {
			Registry RegistryResponse `json:"registry" doc:"Image registry details"`
		}{
			Registry: RegistryResponse{
				Name:        registry.Name,
				Type:        registry.Type,
				Registry:    registry.Registry,
				Username:    registry.Username,
				Email:       registry.Email,
				SecretName:  registry.SecretName,
				Namespace:   registry.Namespace,
				IsDefault:   registry.IsDefault,
				Description: registry.Description,
				CreatedAt:   registry.CreatedAt.Format("2006-01-02 15:04:05"),
			},
		},
	}, nil
}

func (s *Server) HumaListRegistries(ctx context.Context, input *struct{}) (*ListRegistriesResponse, error) {
	// List registries from Kubernetes secrets in system namespace
	namespace := s.services.Kubernetes.GetSystemNamespace()
	registryModels, err := s.services.Registry.ListRegistries(ctx, namespace)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to list registries", err)
	}

	// Convert to response format
	registries := make([]RegistryResponse, 0, len(registryModels))
	for _, reg := range registryModels {
		registries = append(registries, RegistryResponse{
			Name:        reg.Name,
			Type:        reg.Type,
			Registry:    reg.Registry,
			Username:    reg.Username,
			Email:       reg.Email,
			SecretName:  reg.SecretName,
			Namespace:   reg.Namespace,
			IsDefault:   reg.IsDefault,
			Description: reg.Description,
			CreatedAt:   reg.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &ListRegistriesResponse{
		Body: struct {
			Registries []RegistryResponse `json:"registries" doc:"List of image registries"`
			Total      int                `json:"total" doc:"Total number of registries"`
		}{
			Registries: registries,
			Total:      len(registries),
		},
	}, nil
}

func (s *Server) HumaGetRegistry(ctx context.Context, input *GetRegistryRequest) (*RegistryResponseWrapper, error) {
	// Use system namespace for registry secrets
	namespace := s.services.Kubernetes.GetSystemNamespace()
	
	registry, err := s.services.Registry.GetRegistry(ctx, input.Name, namespace)
	if err != nil {
		return nil, huma.Error404NotFound("Registry not found")
	}

	return &RegistryResponseWrapper{
		Body: struct {
			Registry RegistryResponse `json:"registry" doc:"Image registry details"`
		}{
			Registry: RegistryResponse{
				Name:        registry.Name,
				Type:        registry.Type,
				Registry:    registry.Registry,
				Username:    registry.Username,
				Email:       registry.Email,
				SecretName:  registry.SecretName,
				Namespace:   registry.Namespace,
				IsDefault:   registry.IsDefault,
				Description: registry.Description,
				CreatedAt:   registry.CreatedAt.Format("2006-01-02 15:04:05"),
			},
		},
	}, nil
}

func (s *Server) HumaUpdateRegistry(ctx context.Context, input *UpdateRegistryRequest) (*RegistryResponseWrapper, error) {
	namespace := s.services.Kubernetes.GetSystemNamespace()
	
	// Get existing registry
	existing, err := s.services.Registry.GetRegistry(ctx, input.Name, namespace)
	if err != nil {
		return nil, huma.Error404NotFound("Registry not found")
	}

	// Update fields if provided
	if input.Body.Type != "" {
		existing.Type = input.Body.Type
	}
	if input.Body.Registry != "" {
		existing.Registry = input.Body.Registry
	}
	if input.Body.Username != "" {
		existing.Username = input.Body.Username
	}
	if input.Body.Password != "" {
		existing.Password = input.Body.Password
	}
	if input.Body.Email != "" {
		existing.Email = input.Body.Email
	}
	if input.Body.Description != "" {
		existing.Description = input.Body.Description
	}
	existing.IsDefault = input.Body.IsDefault

	// Update Kubernetes secret
	if err := s.services.Registry.CreateOrUpdateSecret(ctx, existing); err != nil {
		return nil, huma.Error500InternalServerError("Failed to update registry", err)
	}

	return &RegistryResponseWrapper{
		Body: struct {
			Registry RegistryResponse `json:"registry" doc:"Image registry details"`
		}{
			Registry: RegistryResponse{
				Name:        existing.Name,
				Type:        existing.Type,
				Registry:    existing.Registry,
				Username:    existing.Username,
				Email:       existing.Email,
				SecretName:  existing.SecretName,
				Namespace:   existing.Namespace,
				IsDefault:   existing.IsDefault,
				Description: existing.Description,
				CreatedAt:   existing.CreatedAt.Format("2006-01-02 15:04:05"),
			},
		},
	}, nil
}

func (s *Server) HumaDeleteRegistry(ctx context.Context, input *DeleteRegistryRequest) (*MessageResponse, error) {
	namespace := s.services.Kubernetes.GetSystemNamespace()
	
	// Get registry to find secret name
	registry, err := s.services.Registry.GetRegistry(ctx, input.Name, namespace)
	if err != nil {
		return nil, huma.Error404NotFound("Registry not found")
	}

	// Delete Kubernetes secret
	if err := s.services.Registry.DeleteSecret(ctx, registry.SecretName, registry.Namespace); err != nil {
		return nil, huma.Error500InternalServerError("Failed to delete registry secret", err)
	}

	return &MessageResponse{
		Body: struct {
			Message string `json:"message" example:"Operation completed successfully" doc:"Human-readable message"`
		}{Message: "Registry deleted successfully"},
	}, nil
}

// ===== Search Registry Images =====

type SearchRegistryImagesRequest struct {
	Name  string `path:"name" doc:"Registry name"`
	Query string `query:"q" doc:"Search query for image names" example:"nginx"`
}

type SearchRegistryImagesResponse struct {
	Body struct {
		Images []string `json:"images" doc:"List of matching image names"`
		Total  int      `json:"total" doc:"Total number of images found"`
	}
}

func (s *Server) HumaSearchRegistryImages(ctx context.Context, input *SearchRegistryImagesRequest) (*SearchRegistryImagesResponse, error) {
	namespace := s.services.Kubernetes.GetSystemNamespace()
	
	// Get registry details
	registryModel, err := s.services.Registry.GetRegistry(ctx, input.Name, namespace)
	if err != nil {
		return nil, huma.Error404NotFound("Registry not found")
	}

	// Create registry client with configuration
	client, err := registry.NewClient(registryModel, s.config)
	if err != nil {
		// If registry type is not supported, return helpful error
		if strings.Contains(err.Error(), "is not yet") || strings.Contains(err.Error(), "is disabled") {
			return &SearchRegistryImagesResponse{
				Body: struct {
					Images []string `json:"images" doc:"List of matching image names"`
					Total  int      `json:"total" doc:"Total number of images found"`
				}{
					Images: []string{},
					Total:  0,
				},
			}, nil
		}
		return nil, huma.Error500InternalServerError("Failed to create registry client", err)
	}

	// Search for images
	images, err := client.SearchImages(ctx, input.Query)
	if err != nil {
		// Log error but don't fail - return empty results
		// This allows the UI to gracefully handle registry API failures
		return &SearchRegistryImagesResponse{
			Body: struct {
				Images []string `json:"images" doc:"List of matching image names"`
				Total  int      `json:"total" doc:"Total number of images found"`
			}{
				Images: []string{},
				Total:  0,
			},
		}, nil
	}

	return &SearchRegistryImagesResponse{
		Body: struct {
			Images []string `json:"images" doc:"List of matching image names"`
			Total  int      `json:"total" doc:"Total number of images found"`
		}{
			Images: images,
			Total:  len(images),
		},
	}, nil
}
