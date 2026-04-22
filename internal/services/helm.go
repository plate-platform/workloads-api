package services

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/plate-platform/workloads-api/internal/config"
	"github.com/plate-platform/workloads-api/internal/models"
)

type HelmService struct {
	config            *config.Config
	installationToken string
	tokenExpiry       time.Time
	tokenMutex        sync.RWMutex
}

func NewHelmService(cfg *config.Config) *HelmService {
	return &HelmService{
		config: cfg,
	}
}

func (s *HelmService) Initialize() error {
	// TODO: Initialize Helm client
	// This would typically involve:
	// 1. Setting up Helm configuration
	// 2. Adding chart repositories
	// 3. Updating repository cache
	
	fmt.Printf("Initializing Helm client\n")
	fmt.Printf("  Chart path: %s\n", s.config.Helm.ChartPath)
	
	// Create chart directory if it doesn't exist
	if err := os.MkdirAll(s.config.Helm.ChartPath, 0755); err != nil {
		return fmt.Errorf("failed to create chart directory: %w", err)
	}
	
	return nil
}

func (s *HelmService) GenerateChart(project *models.Project, environment *models.Environment) (string, error) {
	chartName := fmt.Sprintf("%s-%s", project.Name, environment.Name)
	chartDir := filepath.Join(s.config.Helm.ChartPath, chartName)
	
	// Create chart directory structure
	dirs := []string{
		chartDir,
		filepath.Join(chartDir, "templates"),
	}
	
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return "", fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}
	
	// Generate Chart.yaml
	if err := s.generateChartYaml(chartDir, project); err != nil {
		return "", err
	}
	
	// Generate values.yaml
	if err := s.generateValues(chartDir, project, environment); err != nil {
		return "", err
	}
	
	// Generate deployment template
	if err := s.generateDeploymentTemplate(chartDir, project); err != nil {
		return "", err
	}
	
	// Generate service template
	if err := s.generateServiceTemplate(chartDir, project); err != nil {
		return "", err
	}
	
	// Generate ingress template if needed
	if environment.Domain != "" {
		if err := s.generateIngressTemplate(chartDir, project, environment); err != nil {
			return "", err
		}
	}
	
	return chartDir, nil
}

// InstallOrUpgrade installs or upgrades a Helm release using the Helm CLI.
func (s *HelmService) InstallOrUpgrade(ctx context.Context, releaseName, chartPath, namespace string, values map[string]interface{}) error {
	checkCmd := exec.CommandContext(ctx, "helm", "list", "-n", namespace, "-q")
	output, _ := checkCmd.Output()

	var cmd *exec.Cmd
	if strings.Contains(string(output), releaseName) {
		cmd = exec.CommandContext(ctx, "helm", "upgrade", releaseName, chartPath,
			"-n", namespace, "--wait", "--timeout", "5m")
	} else {
		cmd = exec.CommandContext(ctx, "helm", "install", releaseName, chartPath,
			"-n", namespace, "--create-namespace", "--wait", "--timeout", "5m")
	}

	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("helm command failed: %s - %w", string(out), err)
	}
	return nil
}

func (s *HelmService) InstallRelease(name, chartPath, namespace string) error {
	// TODO: Implement Helm release installation
	fmt.Printf("Installing Helm release: %s\n", name)
	fmt.Printf("  Chart: %s\n", chartPath)
	fmt.Printf("  Namespace: %s\n", namespace)
	
	// Placeholder implementation
	return nil
}

func (s *HelmService) UninstallRelease(name string) error {
	// TODO: Implement Helm release uninstallation
	fmt.Printf("Uninstalling Helm release: %s\n", name)
	return nil
}

func (s *HelmService) GetRelease(name string) (*HelmRelease, error) {
	// TODO: Implement Helm release retrieval
	return &HelmRelease{
		Name:      name,
		Status:    "deployed",
		Revision:  1,
		Namespace: "default",
	}, nil
}

func (s *HelmService) generateChartYaml(chartDir string, project *models.Project) error {
	chartYaml := `apiVersion: v2
name: {{.Name}}
description: {{.Description}}
type: application
version: 0.1.0
appVersion: "1.0.0"
`
	
	tmpl, err := template.New("chart").Parse(chartYaml)
	if err != nil {
		return err
	}
	
	file, err := os.Create(filepath.Join(chartDir, "Chart.yaml"))
	if err != nil {
		return err
	}
	defer file.Close()
	
	return tmpl.Execute(file, project)
}

func (s *HelmService) generateValues(chartDir string, project *models.Project, environment *models.Environment) error {
	valuesYaml := `replicaCount: 1

image:
  repository: {{.Name}}
  pullPolicy: IfNotPresent
  tag: "latest"

service:
  type: ClusterIP
  port: {{.Port}}

ingress:
  enabled: {{.IngressEnabled}}
  className: "nginx"
  annotations: {}
  hosts:
    - host: {{.Host}}
      paths:
        - path: /
          pathType: Prefix
  tls: []

resources:
  limits:
    cpu: 500m
    memory: 512Mi
  requests:
    cpu: 250m
    memory: 256Mi

env: {{.EnvVars}}
`
	
	data := struct {
		*models.Project
		IngressEnabled bool
		Host          string
		EnvVars       string
	}{
		Project:        project,
		IngressEnabled: environment.Domain != "",
		Host:          fmt.Sprintf("%s.%s", project.Name, environment.Domain),
		EnvVars:       project.EnvVars,
	}
	
	tmpl, err := template.New("values").Parse(valuesYaml)
	if err != nil {
		return err
	}
	
	file, err := os.Create(filepath.Join(chartDir, "values.yaml"))
	if err != nil {
		return err
	}
	defer file.Close()
	
	return tmpl.Execute(file, data)
}

func (s *HelmService) generateDeploymentTemplate(chartDir string, project *models.Project) error {
	deploymentTemplate := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "chart.fullname" . }}
  labels:
    {{- include "chart.labels" . | nindent 4 }}
spec:
  replicas: {{ .Values.replicaCount }}
  selector:
    matchLabels:
      {{- include "chart.selectorLabels" . | nindent 6 }}
  template:
    metadata:
      labels:
        {{- include "chart.selectorLabels" . | nindent 8 }}
    spec:
      containers:
        - name: {{ .Chart.Name }}
          image: "{{ .Values.image.repository }}:{{ .Values.image.tag | default .Chart.AppVersion }}"
          imagePullPolicy: {{ .Values.image.pullPolicy }}
          ports:
            - name: http
              containerPort: {{ .Values.service.port }}
              protocol: TCP
          livenessProbe:
            httpGet:
              path: /
              port: http
          readinessProbe:
            httpGet:
              path: /
              port: http
          resources:
            {{- toYaml .Values.resources | nindent 12 }}
`
	
	return os.WriteFile(filepath.Join(chartDir, "templates", "deployment.yaml"), []byte(deploymentTemplate), 0644)
}

func (s *HelmService) generateServiceTemplate(chartDir string, project *models.Project) error {
	serviceTemplate := `apiVersion: v1
kind: Service
metadata:
  name: {{ include "chart.fullname" . }}
  labels:
    {{- include "chart.labels" . | nindent 4 }}
spec:
  type: {{ .Values.service.type }}
  ports:
    - port: {{ .Values.service.port }}
      targetPort: http
      protocol: TCP
      name: http
  selector:
    {{- include "chart.selectorLabels" . | nindent 4 }}
`
	
	return os.WriteFile(filepath.Join(chartDir, "templates", "service.yaml"), []byte(serviceTemplate), 0644)
}

func (s *HelmService) generateIngressTemplate(chartDir string, project *models.Project, environment *models.Environment) error {
	ingressTemplate := `{{- if .Values.ingress.enabled -}}
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: {{ include "chart.fullname" . }}
  labels:
    {{- include "chart.labels" . | nindent 4 }}
  {{- with .Values.ingress.annotations }}
  annotations:
    {{- toYaml . | nindent 4 }}
  {{- end }}
spec:
  {{- if .Values.ingress.className }}
  ingressClassName: {{ .Values.ingress.className }}
  {{- end }}
  {{- if .Values.ingress.tls }}
  tls:
    {{- range .Values.ingress.tls }}
    - hosts:
        {{- range .hosts }}
        - {{ . | quote }}
        {{- end }}
      secretName: {{ .secretName }}
    {{- end }}
  {{- end }}
  rules:
    {{- range .Values.ingress.hosts }}
    - host: {{ .host | quote }}
      http:
        paths:
          {{- range .paths }}
          - path: {{ .path }}
            {{- if .pathType }}
            pathType: {{ .pathType }}
            {{- end }}
            backend:
              service:
                name: {{ include "chart.fullname" $ }}
                port:
                  number: {{ $.Values.service.port }}
          {{- end }}
    {{- end }}
{{- end }}
`
	
	return os.WriteFile(filepath.Join(chartDir, "templates", "ingress.yaml"), []byte(ingressTemplate), 0644)
}

// HelmRelease represents a Helm release
type HelmRelease struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	Revision  int    `json:"revision"`
	Namespace string `json:"namespace"`
	Chart     string `json:"chart"`
}

// PlateAppValues represents values for the plate-app Helm chart
type PlateAppValues struct {
	ReplicaCount int    `json:"replicaCount"`
	Image        struct {
		Repository string `json:"repository"`
		Tag        string `json:"tag"`
		PullPolicy string `json:"pullPolicy"`
	} `json:"image"`
	Service struct {
		Type       string `json:"type"`
		Port       int    `json:"port"`
		TargetPort int    `json:"targetPort"`
	} `json:"service"`
	Ingress struct {
		Enabled   bool   `json:"enabled"`
		ClassName string `json:"className"`
		Hosts     []struct {
			Host  string `json:"host"`
			Paths []struct {
				Path     string `json:"path"`
				PathType string `json:"pathType"`
			} `json:"paths"`
		} `json:"hosts"`
		TLS []struct {
			SecretName string   `json:"secretName"`
			Hosts      []string `json:"hosts"`
		} `json:"tls"`
	} `json:"ingress"`
	Resources struct {
		Limits struct {
			CPU    string `json:"cpu"`
			Memory string `json:"memory"`
		} `json:"limits"`
		Requests struct {
			CPU    string `json:"cpu"`
			Memory string `json:"memory"`
		} `json:"requests"`
	} `json:"resources"`
	Env []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"env"`
}

// DeployImageRequest represents a request to deploy a container image
type DeployImageRequest struct {
	Name              string `json:"name"`
	Namespace         string `json:"namespace"`
	Image             string `json:"image"`
	Port              int    `json:"port"`
	Replicas          int    `json:"replicas"`
	IngressHost       string `json:"ingress_host"`
	ChartPath         string `json:"chart_path"`          // Path to plate-app chart or chart URL
	ImagePullSecrets  []string `json:"image_pull_secrets,omitempty"` // Kubernetes secret names for private registries
}

// InstallPlateApp installs the plate-app Helm chart with the given image
func (s *HelmService) InstallPlateApp(ctx context.Context, req *DeployImageRequest) error {
	// Parse image into repository and tag
	imageParts := strings.Split(req.Image, ":")
	repository := imageParts[0]
	tag := "latest"
	if len(imageParts) > 1 {
		tag = imageParts[1]
	}

	// Get chart path - either download from GitHub or use local/URL
	chartPath := req.ChartPath
	if strings.Contains(chartPath, "github.com") && strings.Contains(chartPath, "plate-app-charts") {
		// Download chart from GitHub using authentication
		token, err := s.getGitHubAuth(ctx)
		if err != nil {
			fmt.Printf("Warning: GitHub auth failed, trying without auth: %v\n", err)
		} else {
			// Use git to clone the repo with auth, then reference local path
			downloadedPath, err := s.downloadChartFromGitHub(ctx, chartPath, token)
			if err == nil {
				chartPath = downloadedPath
			} else {
				fmt.Printf("Warning: Failed to download chart from GitHub: %v, using URL directly\n", err)
			}
		}
	}

	// Build Helm install command with values
	args := []string{
		"install", req.Name,
		chartPath,
		"--namespace", req.Namespace,
		"--create-namespace",
		"--set", fmt.Sprintf("image.repository=%s", repository),
		"--set", fmt.Sprintf("image.tag=%s", tag),
		"--set", fmt.Sprintf("replicaCount=%d", req.Replicas),
		"--set", fmt.Sprintf("service.targetPort=%d", req.Port),
	}

	// Add ingress configuration if host is provided
	if req.IngressHost != "" {
		args = append(args,
			"--set", "ingress.enabled=true",
			"--set", "ingress.className=nginx",
			"--set", fmt.Sprintf("ingress.hosts[0].host=%s", req.IngressHost),
			"--set", "ingress.hosts[0].paths[0].path=/",
			"--set", "ingress.hosts[0].paths[0].pathType=Prefix",
			"--set", fmt.Sprintf("ingress.tls[0].secretName=%s-tls", req.Name),
			"--set", fmt.Sprintf("ingress.tls[0].hosts[0]=%s", req.IngressHost),
		)
	}

	// Add imagePullSecrets for private registries
	if len(req.ImagePullSecrets) > 0 {
		for i, secretName := range req.ImagePullSecrets {
			args = append(args, "--set", fmt.Sprintf("imagePullSecrets[%d].name=%s", i, secretName))
		}
	}

	// Execute Helm install
	cmd := exec.CommandContext(ctx, "helm", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	fmt.Printf("Executing: helm %s\n", strings.Join(args, " "))

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("helm install failed: %w\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}

	fmt.Printf("Helm install output: %s\n", stdout.String())
	return nil
}

// UpgradePlateApp upgrades an existing plate-app Helm release
func (s *HelmService) UpgradePlateApp(ctx context.Context, req *DeployImageRequest) error {
	// Parse image into repository and tag
	imageParts := strings.Split(req.Image, ":")
	repository := imageParts[0]
	tag := "latest"
	if len(imageParts) > 1 {
		tag = imageParts[1]
	}

	// Get chart path - either download from GitHub or use local/URL
	chartPath := req.ChartPath
	if strings.Contains(chartPath, "github.com") && strings.Contains(chartPath, "plate-app-charts") {
		// Download chart from GitHub using authentication
		token, err := s.getGitHubAuth(ctx)
		if err != nil {
			fmt.Printf("Warning: GitHub auth failed, trying without auth: %v\n", err)
		} else {
			downloadedPath, err := s.downloadChartFromGitHub(ctx, chartPath, token)
			if err == nil {
				chartPath = downloadedPath
			} else {
				fmt.Printf("Warning: Failed to download chart from GitHub: %v, using URL directly\n", err)
			}
		}
	}

	args := []string{
		"upgrade", req.Name,
		chartPath,
		"--namespace", req.Namespace,
		"--install", // Install if not exists
		"--set", fmt.Sprintf("image.repository=%s", repository),
		"--set", fmt.Sprintf("image.tag=%s", tag),
		"--set", fmt.Sprintf("replicaCount=%d", req.Replicas),
		"--set", fmt.Sprintf("service.targetPort=%d", req.Port),
	}

	if req.IngressHost != "" {
		args = append(args,
			"--set", "ingress.enabled=true",
			"--set", "ingress.className=nginx",
			"--set", fmt.Sprintf("ingress.hosts[0].host=%s", req.IngressHost),
			"--set", "ingress.hosts[0].paths[0].path=/",
			"--set", "ingress.hosts[0].paths[0].pathType=Prefix",
			"--set", fmt.Sprintf("ingress.tls[0].secretName=%s-tls", req.Name),
			"--set", fmt.Sprintf("ingress.tls[0].hosts[0]=%s", req.IngressHost),
		)
	}

	// Add imagePullSecrets for private registries
	if len(req.ImagePullSecrets) > 0 {
		for i, secretName := range req.ImagePullSecrets {
			args = append(args, "--set", fmt.Sprintf("imagePullSecrets[%d].name=%s", i, secretName))
		}
	}

	cmd := exec.CommandContext(ctx, "helm", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	fmt.Printf("Executing: helm %s\n", strings.Join(args, " "))

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("helm upgrade failed: %w\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}

	fmt.Printf("Helm upgrade output: %s\n", stdout.String())
	return nil
}

// UninstallPlateApp uninstalls a plate-app Helm release
func (s *HelmService) UninstallPlateApp(ctx context.Context, name, namespace string) error {
	cmd := exec.CommandContext(ctx, "helm", "uninstall", name, "--namespace", namespace)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("helm uninstall failed: %w\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}

	fmt.Printf("Helm uninstall output: %s\n", stdout.String())
	return nil
}

// GetReleaseStatus gets the status of a Helm release
func (s *HelmService) GetReleaseStatus(ctx context.Context, name, namespace string) (*HelmRelease, error) {
	cmd := exec.CommandContext(ctx, "helm", "status", name, "--namespace", namespace, "--output", "json")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("helm status failed: %w\nstderr: %s", err, stderr.String())
	}

	// Parse the JSON output (simplified - you might want to use encoding/json for production)
	return &HelmRelease{
		Name:      name,
		Namespace: namespace,
		Status:    "deployed", // Parse from JSON in production
	}, nil
}

// getGitHubAuth returns GitHub authentication token (App or PAT)
func (s *HelmService) getGitHubAuth(ctx context.Context) (string, error) {
	if s.config.UseGitHubApp() {
		return s.getInstallationToken()
	}

	// Fallback to personal access token
	if s.config.GitHub.Token != "" {
		return s.config.GitHub.Token, nil
	}

	return "", fmt.Errorf("no GitHub authentication configured")
}

// getInstallationToken gets or refreshes the GitHub App installation access token
func (s *HelmService) getInstallationToken() (string, error) {
	s.tokenMutex.RLock()
	if s.installationToken != "" && time.Now().Before(s.tokenExpiry.Add(-5*time.Minute)) {
		token := s.installationToken
		s.tokenMutex.RUnlock()
		return token, nil
	}
	s.tokenMutex.RUnlock()

	s.tokenMutex.Lock()
	defer s.tokenMutex.Unlock()

	// Double-check after acquiring write lock
	if s.installationToken != "" && time.Now().Before(s.tokenExpiry.Add(-5*time.Minute)) {
		return s.installationToken, nil
	}

	// Generate JWT for GitHub App
	jwtToken, err := s.generateAppJWT()
	if err != nil {
		return "", fmt.Errorf("failed to generate app JWT: %w", err)
	}

	// Exchange JWT for installation access token
	token, expiry, err := s.exchangeJWTForInstallationToken(jwtToken)
	if err != nil {
		return "", fmt.Errorf("failed to get installation token: %w", err)
	}

	s.installationToken = token
	s.tokenExpiry = expiry

	return token, nil
}

// generateAppJWT generates a JWT signed with the GitHub App private key
func (s *HelmService) generateAppJWT() (string, error) {
	// Read private key
	keyData, err := os.ReadFile(s.config.GitHub.PrivateKeyPath)
	if err != nil {
		return "", fmt.Errorf("failed to read private key: %w", err)
	}

	// Parse PEM block
	block, _ := pem.Decode(keyData)
	if block == nil {
		return "", fmt.Errorf("failed to decode PEM block")
	}

	// Parse private key
	var privateKey *rsa.PrivateKey
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		// Try PKCS8
		pkcs8Key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return "", fmt.Errorf("failed to parse private key: %w", err)
		}
		var ok bool
		privateKey, ok = pkcs8Key.(*rsa.PrivateKey)
		if !ok {
			return "", fmt.Errorf("private key is not RSA")
		}
	} else {
		privateKey = key
	}

	// Create JWT claims
	now := time.Now()
	claims := jwt.MapClaims{
		"iat": now.Add(-60 * time.Second).Unix(), // Issued 60 seconds ago to handle clock skew
		"exp": now.Add(10 * time.Minute).Unix(),  // Expires in 10 minutes (max allowed)
		"iss": s.config.GitHub.AppID,
	}

	// Create and sign token
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signedToken, err := token.SignedString(privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT: %w", err)
	}

	return signedToken, nil
}

// exchangeJWTForInstallationToken exchanges the App JWT for an installation access token
func (s *HelmService) exchangeJWTForInstallationToken(jwtToken string) (string, time.Time, error) {
	url := fmt.Sprintf("https://api.github.com/app/installations/%s/access_tokens", s.config.GitHub.InstallationID)

	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return "", time.Time{}, err
	}

	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to request installation token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != 201 {
		return "", time.Time{}, fmt.Errorf("failed to get installation token: %s (status %d)", string(body), resp.StatusCode)
	}

	var tokenResponse struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}

	if err := json.Unmarshal(body, &tokenResponse); err != nil {
		return "", time.Time{}, fmt.Errorf("failed to parse response: %w", err)
	}

	return tokenResponse.Token, tokenResponse.ExpiresAt, nil
}

// downloadChartFromGitHub downloads the Helm chart from GitHub using git clone with authentication
func (s *HelmService) downloadChartFromGitHub(ctx context.Context, chartURL, token string) (string, error) {
	// Parse the GitHub URL to get repo details
	// Example: https://github.com/plate-platform/plate-app-charts/raw/main/charts/plate-app
	// We need to clone: https://github.com/plate-platform/plate-app-charts.git
	
	var repoURL string
	if strings.Contains(chartURL, "/raw/") {
		// Extract repo URL from raw URL
		parts := strings.Split(chartURL, "/raw/")
		repoURL = parts[0] + ".git"
	} else if strings.HasSuffix(chartURL, ".git") {
		repoURL = chartURL
	} else {
		repoURL = chartURL + ".git"
	}

	// Create a temporary directory for the chart
	tmpDir := filepath.Join(os.TempDir(), "plate-helm-charts")
	os.MkdirAll(tmpDir, 0755)

	repoName := filepath.Base(strings.TrimSuffix(repoURL, ".git"))
	localPath := filepath.Join(tmpDir, repoName)

	// Remove existing directory if it exists
	os.RemoveAll(localPath)

	// Clone the repository using git with authentication
	cloneURL := strings.Replace(repoURL, "https://", fmt.Sprintf("https://x-access-token:%s@", token), 1)
	
	cmd := exec.CommandContext(ctx, "git", "clone", "--depth", "1", cloneURL, localPath)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git clone failed: %w\nstderr: %s", err, stderr.String())
	}

	// Return the path to the chart directory
	chartPath := filepath.Join(localPath, "charts", "plate-app")
	if _, err := os.Stat(chartPath); os.IsNotExist(err) {
		return "", fmt.Errorf("chart not found at %s", chartPath)
	}

	return chartPath, nil
}