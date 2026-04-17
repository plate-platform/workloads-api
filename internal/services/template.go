package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"text/template"
)

// TemplateService manages Helm chart templates
type TemplateService struct {
	templatesDir string
}

// NewTemplateService creates a new template service
func NewTemplateService(templatesDir string) *TemplateService {
	if templatesDir == "" {
		templatesDir = "templates"
	}
	return &TemplateService{
		templatesDir: templatesDir,
	}
}

// Template represents a Helm chart template
type Template struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	Description     string           `json:"description"`
	Runtime         string           `json:"runtime"`
	Framework       string           `json:"framework"`
	Version         string           `json:"version"`
	Defaults        TemplateDefaults `json:"defaults"`
	RequiredEnvVars []string         `json:"requiredEnvVars"`
	OptionalEnvVars []string         `json:"optionalEnvVars"`
}

// TemplateDefaults contains default values for a template
type TemplateDefaults struct {
	Replicas           int    `json:"replicas"`
	ServicePort        int    `json:"servicePort"`
	CPULimit           string `json:"cpuLimit"`
	CPURequest         string `json:"cpuRequest"`
	MemoryLimit        string `json:"memoryLimit"`
	MemoryRequest      string `json:"memoryRequest"`
	AutoscalingEnabled bool   `json:"autoscalingEnabled"`
	MinReplicas        int    `json:"minReplicas"`
	MaxReplicas        int    `json:"maxReplicas"`
	IngressEnabled     bool   `json:"ingressEnabled"`
}

// TemplateConfig contains configuration for generating a Helm chart
type TemplateConfig struct {
	AppName            string
	AppVersion         string
	Namespace          string
	ImageRepository    string
	ImageTag           string
	Replicas           int
	ServicePort        int
	CpuLimit           string
	CpuRequest         string
	MemoryLimit        string
	MemoryRequest      string
	AutoscalingEnabled bool
	MinReplicas        int
	MaxReplicas        int
	IngressEnabled     bool
	IngressHost        string
	EnvVars            []EnvVar
}

// EnvVar represents an environment variable
type EnvVar struct {
	Name  string
	Value string
}

// ListTemplates returns all available templates
func (t *TemplateService) ListTemplates() ([]Template, error) {
	metadataFile := filepath.Join(t.templatesDir, "templates.json")

	data, err := ioutil.ReadFile(metadataFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read templates metadata: %w", err)
	}

	var metadata struct {
		Templates []Template `json:"templates"`
	}

	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("failed to parse templates metadata: %w", err)
	}

	return metadata.Templates, nil
}

// GetTemplate returns a specific template by ID
func (t *TemplateService) GetTemplate(id string) (*Template, error) {
	templates, err := t.ListTemplates()
	if err != nil {
		return nil, err
	}

	for _, tmpl := range templates {
		if tmpl.ID == id {
			return &tmpl, nil
		}
	}

	return nil, fmt.Errorf("template not found: %s", id)
}

// GenerateChart generates a Helm chart from a template
func (t *TemplateService) GenerateChart(templateID string, config TemplateConfig, outputDir string) error {
	// Get template
	tmpl, err := t.GetTemplate(templateID)
	if err != nil {
		return err
	}

	// Apply defaults if values not provided
	if config.Replicas == 0 {
		config.Replicas = tmpl.Defaults.Replicas
	}
	if config.ServicePort == 0 {
		config.ServicePort = tmpl.Defaults.ServicePort
	}
	if config.CpuLimit == "" {
		config.CpuLimit = tmpl.Defaults.CPULimit
	}
	if config.CpuRequest == "" {
		config.CpuRequest = tmpl.Defaults.CPURequest
	}
	if config.MemoryLimit == "" {
		config.MemoryLimit = tmpl.Defaults.MemoryLimit
	}
	if config.MemoryRequest == "" {
		config.MemoryRequest = tmpl.Defaults.MemoryRequest
	}
	if config.MinReplicas == 0 {
		config.MinReplicas = tmpl.Defaults.MinReplicas
	}
	if config.MaxReplicas == 0 {
		config.MaxReplicas = tmpl.Defaults.MaxReplicas
	}

	// Create output directory
	chartDir := filepath.Join(outputDir, config.AppName)
	if err := os.MkdirAll(chartDir, 0755); err != nil {
		return fmt.Errorf("failed to create chart directory: %w", err)
	}

	// Get template directory
	templateDir := filepath.Join(t.templatesDir, "helm-charts", templateID)

	// Process template files
	if err := t.processTemplateDir(templateDir, chartDir, config); err != nil {
		return fmt.Errorf("failed to process template: %w", err)
	}

	return nil
}

// processTemplateDir recursively processes template directory
func (t *TemplateService) processTemplateDir(srcDir, dstDir string, config TemplateConfig) error {
	entries, err := ioutil.ReadDir(srcDir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(srcDir, entry.Name())
		dstPath := filepath.Join(dstDir, entry.Name())

		if entry.IsDir() {
			// Create directory
			if err := os.MkdirAll(dstPath, 0755); err != nil {
				return err
			}
			// Recursively process subdirectory
			if err := t.processTemplateDir(srcPath, dstPath, config); err != nil {
				return err
			}
		} else {
			// Process template file
			if err := t.processTemplateFile(srcPath, dstPath, config); err != nil {
				return err
			}
		}
	}

	return nil
}

// processTemplateFile processes a single template file
func (t *TemplateService) processTemplateFile(srcPath, dstPath string, config TemplateConfig) error {
	// Read template file
	content, err := ioutil.ReadFile(srcPath)
	if err != nil {
		return err
	}

	// Parse and execute template
	tmpl, err := template.New(filepath.Base(srcPath)).Parse(string(content))
	if err != nil {
		// If not a valid template, just copy the file
		return ioutil.WriteFile(dstPath, content, 0644)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, config); err != nil {
		// If execution fails, just copy the file
		return ioutil.WriteFile(dstPath, content, 0644)
	}

	// Write processed content
	return ioutil.WriteFile(dstPath, buf.Bytes(), 0644)
}

// GetTemplateDefaults returns default values for a template
func (t *TemplateService) GetTemplateDefaults(templateID string) (*TemplateDefaults, error) {
	tmpl, err := t.GetTemplate(templateID)
	if err != nil {
		return nil, err
	}

	return &tmpl.Defaults, nil
}
