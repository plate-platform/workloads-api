package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/plate-platform/workloads-api/internal/config"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// OnboardingService handles project onboarding and deployment
type OnboardingService struct {
	github     *GitHubService
	template   *TemplateService
	helm       *HelmService
	kubernetes *KubernetesService
	chartRepo  config.ChartRepo
	workDir    string
}

// NewOnboardingService creates a new onboarding service
func NewOnboardingService(github *GitHubService, template *TemplateService, helm *HelmService, k8s *KubernetesService, chartRepo config.ChartRepo, workDir string) *OnboardingService {
	if workDir == "" {
		workDir = "/tmp/plate-onboarding"
	}
	os.MkdirAll(workDir, 0755)

	return &OnboardingService{
		github:     github,
		template:   template,
		helm:       helm,
		kubernetes: k8s,
		chartRepo:  chartRepo,
		workDir:    workDir,
	}
}

// OnboardingRequest represents a project onboarding request
type OnboardingRequest struct {
	RepositoryURL   string            `json:"repository_url"`
	AppName         string            `json:"app_name"`
	Namespace       string            `json:"namespace"`
	TemplateID      string            `json:"template_id"` // If empty, auto-detect
	ImageRepository string            `json:"image_repository"`
	ImageTag        string            `json:"image_tag"`
	EnvVars         map[string]string `json:"env_vars"`
	IngressHost     string            `json:"ingress_host"`
	AutoDetect      bool              `json:"auto_detect"` // Auto-detect framework if true
}

// OnboardingResult represents the result of an onboarding operation
type OnboardingResult struct {
	AppName     string `json:"app_name"`
	Namespace   string `json:"namespace"`
	Framework   string `json:"framework"`
	ChartPath   string `json:"chart_path"`
	ReleaseName string `json:"release_name"`
	Status      string `json:"status"`
	Message     string `json:"message"`
}

// OnboardProject onboards a new project from GitHub
func (o *OnboardingService) OnboardProject(ctx context.Context, req OnboardingRequest) (*OnboardingResult, error) {
	// Parse repository URL
	owner, repo, err := ParseRepositoryURL(req.RepositoryURL)
	if err != nil {
		return nil, fmt.Errorf("invalid repository URL: %w", err)
	}

	// Get repository info
	repoInfo, err := o.github.GetRepository(ctx, owner, repo)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch repository: %w", err)
	}

	// Auto-detect framework if needed
	templateID := req.TemplateID
	if templateID == "" || req.AutoDetect {
		detected, err := o.github.DetectFramework(ctx, owner, repo)
		if err != nil {
			return nil, fmt.Errorf("failed to detect framework: %w", err)
		}
		templateID = detected
	}

	// Use repository name as app name if not provided
	appName := req.AppName
	if appName == "" {
		appName = repoInfo.Name
	}

	// Use default namespace if not provided
	namespace := req.Namespace
	if namespace == "" {
		namespace = "dev"
	}

	// Prepare template config
	envVars := []EnvVar{}
	for k, v := range req.EnvVars {
		envVars = append(envVars, EnvVar{Name: k, Value: v})
	}

	config := TemplateConfig{
		AppName:         appName,
		AppVersion:      "1.0.0",
		Namespace:       namespace,
		ImageRepository: req.ImageRepository,
		ImageTag:        req.ImageTag,
		IngressEnabled:  req.IngressHost != "",
		IngressHost:     req.IngressHost,
		EnvVars:         envVars,
	}

	// Determine chart source - use chart repository or fallback to template generation
	var chartSource string
	chartVersion := "1.0.0"

	if o.chartRepo.Enabled {
		// Deploy from chart repository (prerequisite: charts must be pre-published)
		// Add Helm repository if not already added
		if err := o.addHelmRepo(ctx); err != nil {
			fmt.Printf("Warning: Failed to add Helm repository: %v\n", err)
		}

		// Use chart from repository (e.g., "plate-charts/spring-boot")
		chartSource = fmt.Sprintf("%s/%s", o.chartRepo.RepoName, templateID)
		fmt.Printf("Deploying from chart repository: %s\n", chartSource)
	} else {
		// Fallback: Generate chart from template locally
		chartOutputDir := filepath.Join(o.workDir, "charts")
		if err := o.template.GenerateChart(templateID, config, chartOutputDir); err != nil {
			return nil, fmt.Errorf("failed to generate Helm chart: %w", err)
		}
		chartSource = filepath.Join(chartOutputDir, appName)
		fmt.Printf("Using locally generated chart: %s\n", chartSource)
	}

	// Deploy using Helm
	releaseName := appName
	if err := o.helm.InstallOrUpgrade(ctx, releaseName, chartSource, namespace, nil); err != nil {
		return &OnboardingResult{
			AppName:     appName,
			Namespace:   namespace,
			Framework:   templateID,
			ChartPath:   chartSource,
			ReleaseName: releaseName,
			Status:      "failed",
			Message:     fmt.Sprintf("Deployment failed: %v", err),
		}, err
	}

	// Store onboarding metadata as Kubernetes objects (Annotations + ConfigMap)
	if err := o.storeOnboardingMetadata(ctx, appName, namespace, req, repoInfo.HTMLURL, templateID, chartVersion); err != nil {
		// Log warning but don't fail the deployment
		fmt.Printf("Warning: Failed to store onboarding metadata: %v\n", err)
	}

	return &OnboardingResult{
		AppName:     appName,
		Namespace:   namespace,
		Framework:   templateID,
		ChartPath:   chartSource,
		ReleaseName: releaseName,
		Status:      "success",
		Message:     fmt.Sprintf("Successfully deployed %s to %s namespace", appName, namespace),
	}, nil
}

// storeOnboardingMetadata stores onboarding information as K8s annotations and ConfigMap
func (o *OnboardingService) storeOnboardingMetadata(ctx context.Context, appName, namespace string, req OnboardingRequest, repoURL, templateID, chartVersion string) error {
	if o.kubernetes == nil || o.kubernetes.GetClientset() == nil {
		return fmt.Errorf("kubernetes client not initialized")
	}

	clientset := o.kubernetes.GetClientset()

	// Determine chart repository URL
	chartRepository := "local"
	if o.chartRepo.Enabled {
		chartRepository = o.chartRepo.URL
	}

	// 1. Add annotations to the Deployment
	deploymentName := appName
	deployment, err := clientset.AppsV1().Deployments(namespace).Get(ctx, deploymentName, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	// Add onboarding annotations
	if deployment.Annotations == nil {
		deployment.Annotations = make(map[string]string)
	}
	deployment.Annotations["plate.io/onboarded"] = "true"
	deployment.Annotations["plate.io/onboarding-time"] = time.Now().UTC().Format(time.RFC3339)
	deployment.Annotations["plate.io/repository-url"] = repoURL
	deployment.Annotations["plate.io/template-id"] = templateID
	deployment.Annotations["plate.io/image-repository"] = req.ImageRepository
	deployment.Annotations["plate.io/image-tag"] = req.ImageTag
	deployment.Annotations["plate.io/chart-version"] = chartVersion
	deployment.Annotations["plate.io/chart-repository"] = chartRepository

	_, err = clientset.AppsV1().Deployments(namespace).Update(ctx, deployment, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update deployment annotations: %w", err)
	}

	// 2. Create ConfigMap with detailed onboarding information
	onboardingData := map[string]interface{}{
		"app_name":         appName,
		"namespace":        namespace,
		"repository_url":   repoURL,
		"template_id":      templateID,
		"image_repository": req.ImageRepository,
		"image_tag":        req.ImageTag,
		"ingress_host":     req.IngressHost,
		"env_vars":         req.EnvVars,
		"chart_version":    chartVersion,
		"chart_repository": chartRepository,
		"onboarded_at":     time.Now().UTC().Format(time.RFC3339),
	}

	dataJSON, err := json.MarshalIndent(onboardingData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal onboarding data: %w", err)
	}

	configMapName := fmt.Sprintf("%s-onboarding", appName)
	configMap := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      configMapName,
			Namespace: namespace,
			Labels: map[string]string{
				"app.kubernetes.io/name":       appName,
				"app.kubernetes.io/managed-by": "plate-workloads",
				"plate.io/onboarding":          "true",
			},
		},
		Data: map[string]string{
			"onboarding.json": string(dataJSON),
		},
	}

	_, err = clientset.CoreV1().ConfigMaps(namespace).Create(ctx, configMap, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create onboarding ConfigMap: %w", err)
	}

	return nil
}

// OnboardedProjectInfo represents information about an onboarded project
type OnboardedProjectInfo struct {
	AppName         string
	Namespace       string
	RepositoryURL   string
	TemplateID      string
	ImageRepository string
	ImageTag        string
	IngressHost     string
	OnboardedAt     string
	EnvVars         map[string]string
}

// ListOnboardedProjects returns all onboarded projects across managed namespaces
func (o *OnboardingService) ListOnboardedProjects(ctx context.Context, namespaceFilter string) ([]OnboardedProjectInfo, error) {
	if o.kubernetes == nil || o.kubernetes.GetClientset() == nil {
		return nil, fmt.Errorf("kubernetes client not initialized")
	}

	clientset := o.kubernetes.GetClientset()
	var projects []OnboardedProjectInfo

	// Get managed namespaces
	namespaces := []string{"dev", "qa", "uat", "prod"}
	if namespaceFilter != "" {
		namespaces = []string{namespaceFilter}
	}

	for _, namespace := range namespaces {
		// List ConfigMaps with onboarding label
		configMaps, err := clientset.CoreV1().ConfigMaps(namespace).List(ctx, metav1.ListOptions{
			LabelSelector: "plate.io/onboarding=true",
		})
		if err != nil {
			// Skip namespaces that don't exist or aren't accessible
			continue
		}

		for _, cm := range configMaps.Items {
			if dataJSON, ok := cm.Data["onboarding.json"]; ok {
				var data map[string]interface{}
				if err := json.Unmarshal([]byte(dataJSON), &data); err != nil {
					continue
				}

				// Extract environment variables
				envVars := make(map[string]string)
				if envVarsData, ok := data["env_vars"].(map[string]interface{}); ok {
					for k, v := range envVarsData {
						if strVal, ok := v.(string); ok {
							envVars[k] = strVal
						}
					}
				}

				project := OnboardedProjectInfo{
					AppName:         getStringField(data, "app_name"),
					Namespace:       getStringField(data, "namespace"),
					RepositoryURL:   getStringField(data, "repository_url"),
					TemplateID:      getStringField(data, "template_id"),
					ImageRepository: getStringField(data, "image_repository"),
					ImageTag:        getStringField(data, "image_tag"),
					IngressHost:     getStringField(data, "ingress_host"),
					OnboardedAt:     getStringField(data, "onboarded_at"),
					EnvVars:         envVars,
				}
				projects = append(projects, project)
			}
		}
	}

	return projects, nil
}

// GetOnboardedProject returns information about a specific onboarded project
func (o *OnboardingService) GetOnboardedProject(ctx context.Context, namespace, appName string) (*OnboardedProjectInfo, error) {
	if o.kubernetes == nil || o.kubernetes.GetClientset() == nil {
		return nil, fmt.Errorf("kubernetes client not initialized")
	}

	clientset := o.kubernetes.GetClientset()
	configMapName := fmt.Sprintf("%s-onboarding", appName)

	configMap, err := clientset.CoreV1().ConfigMaps(namespace).Get(ctx, configMapName, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("onboarding information not found: %w", err)
	}

	dataJSON, ok := configMap.Data["onboarding.json"]
	if !ok {
		return nil, fmt.Errorf("onboarding data not found in ConfigMap")
	}

	var data map[string]interface{}
	if err := json.Unmarshal([]byte(dataJSON), &data); err != nil {
		return nil, fmt.Errorf("failed to parse onboarding data: %w", err)
	}

	// Extract environment variables
	envVars := make(map[string]string)
	if envVarsData, ok := data["env_vars"].(map[string]interface{}); ok {
		for k, v := range envVarsData {
			if strVal, ok := v.(string); ok {
				envVars[k] = strVal
			}
		}
	}

	project := &OnboardedProjectInfo{
		AppName:         getStringField(data, "app_name"),
		Namespace:       getStringField(data, "namespace"),
		RepositoryURL:   getStringField(data, "repository_url"),
		TemplateID:      getStringField(data, "template_id"),
		ImageRepository: getStringField(data, "image_repository"),
		ImageTag:        getStringField(data, "image_tag"),
		IngressHost:     getStringField(data, "ingress_host"),
		OnboardedAt:     getStringField(data, "onboarded_at"),
		EnvVars:         envVars,
	}

	return project, nil
}

// addHelmRepo adds the chart repository to Helm if not already added
func (o *OnboardingService) addHelmRepo(ctx context.Context) error {
	if !o.chartRepo.Enabled {
		return nil
	}

	// Check if repo already exists
	checkCmd := exec.CommandContext(ctx, "helm", "repo", "list", "-o", "json")
	output, _ := checkCmd.Output()
	if bytes.Contains(output, []byte(o.chartRepo.RepoName)) {
		// Repo exists, update it
		updateCmd := exec.CommandContext(ctx, "helm", "repo", "update", o.chartRepo.RepoName)
		if err := updateCmd.Run(); err != nil {
			return fmt.Errorf("failed to update Helm repo: %w", err)
		}
		return nil
	}

	// Add the repository
	cmd := exec.CommandContext(ctx, "helm", "repo", "add", o.chartRepo.RepoName, o.chartRepo.URL)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to add Helm repository: %s - %w", string(output), err)
	}

	// Update repo cache
	updateCmd := exec.CommandContext(ctx, "helm", "repo", "update", o.chartRepo.RepoName)
	if err := updateCmd.Run(); err != nil {
		return fmt.Errorf("failed to update Helm repo: %w", err)
	}

	return nil
}

// getStringField safely extracts a string field from a map
func getStringField(data map[string]interface{}, key string) string {
	if val, ok := data[key].(string); ok {
		return val
	}
	return ""
}

