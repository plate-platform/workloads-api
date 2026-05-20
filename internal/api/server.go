package api

import (
	"os"
	"path/filepath"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"github.com/plate-platform/plate-auth-common/auth"
	"github.com/plate-platform/plate-auth-common/permissions"
	"github.com/plate-platform/workloads-api/internal/config"
	"github.com/plate-platform/workloads-api/internal/services"
)

type Server struct {
	config   *config.Config
	services *services.Manager
	router   *gin.Engine
	api      huma.API
}

func NewServer(cfg *config.Config, serviceManager *services.Manager) *Server {
	router := gin.Default()

	// CORS middleware - must be before auth middleware
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, Accept, X-Requested-With")
		c.Header("Access-Control-Expose-Headers", "Content-Length, Content-Type")
		c.Header("Access-Control-Max-Age", "86400") // 24 hours

		// Handle preflight requests
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Create Huma API with OpenAPI configuration
	humaConfig := huma.DefaultConfig("Plate Workloads API", "1.0.0")
	humaConfig.Info.Description = `
## Workloads Management API

Manage applications, deployments, and environments on the Plate platform.

### Authentication

This API uses Bearer token authentication via Authentik OAuth2/OIDC.

**How to get a token:**

1. **Via Browser (Recommended for testing):**
   - Visit the Plate Shell: http://localhost:3000
   - Login via Authentik
   - Open browser DevTools (F12) console
   - Run: ` + "`" + `console.log(window.__PLATE_AUTH_TOKEN__)` + "`" + `
   - Copy the token

2. **Via Command Line:**

   **Bash/Linux/macOS:**
   ` + "```bash" + `
   # Get token using OAuth2 password grant
   TOKEN=$(curl -s -X POST http://localhost:9000/application/o/token/ \
     -H "Content-Type: application/x-www-form-urlencoded" \
     -d "grant_type=password" \
     -d "client_id=YOUR_CLIENT_ID" \
     -d "username=YOUR_USERNAME" \
     -d "password=YOUR_PASSWORD" \
     -d "scope=openid profile email" | jq -r '.access_token')
   
   echo $TOKEN
   ` + "```" + `

   **PowerShell/Windows:**
   ` + "```powershell" + `
   # Get token using OAuth2 password grant
   $body = @{
       grant_type = "password"
       client_id = "YOUR_CLIENT_ID"
       username = "YOUR_USERNAME"
       password = "YOUR_PASSWORD"
       scope = "openid profile email"
   }
   $response = Invoke-RestMethod -Uri "http://localhost:9000/application/o/token/" -Method Post -Body $body
   $token = $response.access_token
   Write-Host $token
   ` + "```" + `

3. **Use the token:**
   - Click "Authorize" button below
   - Enter: ` + "`" + `Bearer <your-token>` + "`" + `
   - Or use in requests: ` + "`" + `Authorization: Bearer <token>` + "`" + `

**Token expires in 1 hour.** Get a fresh token if you receive 401 errors.
`
	humaConfig.Info.Contact = &huma.Contact{
		Name:  "Plate Team",
		Email: "support@plate.dev",
	}
	humaConfig.Servers = []*huma.Server{
		{URL: "http://localhost:8088", Description: "Local development server"},
	}
	humaConfig.DocsPath = "/docs"
	humaConfig.OpenAPIPath = "/openapi.json"

	// Add security scheme for Bearer token authentication
	humaConfig.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"BearerAuth": {
			Type:         "http",
			Scheme:       "bearer",
			BearerFormat: "JWT",
			Description:  "Enter your JWT token obtained from Authentik OAuth2 login",
		},
	}

	// --- Authentication Start ---
	// Apply auth middleware BEFORE creating Huma API so docs routes are registered after
	if cfg.Auth.Enabled {
		authConfig := auth.Config{
			Enabled:    cfg.Auth.Enabled,
			Provider:   auth.ProviderType(cfg.Auth.Provider),
			JWKSURL:    cfg.Auth.JWKSURL,
			Issuer:     cfg.Auth.Issuer,
			Audience:   cfg.Auth.Audience,
			HMACSecret: cfg.Auth.HMACSecret,
			SkipVerify: cfg.Auth.SkipVerify,
			SkipPaths: []string{
				"/health",
				"/metrics",
				"/api/v1/features",
				"/docs",
				"/schemas/",
				"/openapi.json",
				"/openapi.json.json",
				"/openapi.json.yaml",
				"/openapi.json-3.0.json",
				"/openapi.json-3.0.yaml",
			},
		}
		authMiddleware, err := auth.NewMiddleware(authConfig)
		if err != nil {
			panic("Failed to initialize auth middleware: " + err.Error())
		}
		router.Use(authMiddleware)

		// Initialize permissions system
		var permManager *permissions.PermissionManager
		var permErr error

		permManager, permErr = permissions.LoadFromEnv()
		if permErr != nil {
			// Try loading from file
			permFile := os.Getenv("PERMISSIONS_CONFIG_FILE")
			if permFile == "" {
				possiblePaths := []string{
					"permissions.yaml",
					"/etc/plate/permissions.yaml",
					filepath.Join(os.Getenv("HOME"), ".plate", "permissions.yaml"),
				}
				for _, p := range possiblePaths {
					if _, err := os.Stat(p); err == nil {
						permFile = p
						break
					}
				}
			}
			if permFile != "" {
				permManager, permErr = permissions.LoadFromFile(permFile)
				if permErr != nil {
					gin.DefaultWriter.Write([]byte("Warning: Failed to load permissions config: " + permErr.Error() + "\n"))
					permManager = permissions.GetDefault()
				}
			} else {
				permManager = permissions.GetDefault()
			}
		}

		// Add permission middleware
		router.Use(permissions.PermissionMiddleware(permManager))
	}
	// --- Authentication End ---

	// Create Huma API with Gin adapter (after auth middleware)
	api := humagin.New(router, humaConfig)

	server := &Server{
		config:   cfg,
		services: serviceManager,
		router:   router,
		api:      api,
	}

	server.setupRoutes()
	return server
}

func (s *Server) Router() *gin.Engine {
	return s.router
}

func (s *Server) API() huma.API {
	return s.api
}

func (s *Server) setupRoutes() {
	// Security requirement for Bearer token authentication
	bearerAuth := []map[string][]string{{"BearerAuth": {}}}

	// Permissions endpoints
	s.router.GET("/api/v1/permissions", permissions.PermissionsHandler())
	s.router.GET("/api/v1/permissions/can", permissions.CanHandler())

	huma.Register(s.api, huma.Operation{
		OperationID: "get-features",
		Method:      "GET",
		Path:        "/api/v1/features",
		Summary:     "Get Features",
		Description: "Returns feature flags and tier information for this service",
		Tags:        []string{"Features"},
	}, s.HumaGetFeatures)

	// Health check
	huma.Register(s.api, huma.Operation{
		OperationID: "health-check",
		Method:      "GET",
		Path:        "/health",
		Summary:     "Health Check",
		Description: "Check if the service is healthy",
		Tags:        []string{"Health"},
	}, s.HumaHealthCheck)

	// === Projects ===
	huma.Register(s.api, huma.Operation{
		OperationID: "list-projects",
		Method:      "GET",
		Path:        "/api/v1/projects",
		Summary:     "List Projects",
		Description: "Get all applications/projects from Kubernetes",
		Tags:        []string{"Projects"},
		Security:    bearerAuth,
	}, s.HumaListProjects)

	huma.Register(s.api, huma.Operation{
		OperationID: "create-project",
		Method:      "POST",
		Path:        "/api/v1/projects",
		Summary:     "Create Project",
		Description: "Create a new project/application",
		Tags:        []string{"Projects"},
		Security:    bearerAuth,
	}, s.HumaCreateProject)

	huma.Register(s.api, huma.Operation{
		OperationID: "get-project",
		Method:      "GET",
		Path:        "/api/v1/projects/{id}",
		Summary:     "Get Project",
		Description: "Get a specific project by ID",
		Tags:        []string{"Projects"},
		Security:    bearerAuth,
	}, s.HumaGetProject)

	huma.Register(s.api, huma.Operation{
		OperationID: "update-project",
		Method:      "PUT",
		Path:        "/api/v1/projects/{id}",
		Summary:     "Update Project",
		Description: "Update a project",
		Tags:        []string{"Projects"},
		Security:    bearerAuth,
	}, s.HumaUpdateProject)

	huma.Register(s.api, huma.Operation{
		OperationID: "delete-project",
		Method:      "DELETE",
		Path:        "/api/v1/projects/{id}",
		Summary:     "Delete Project",
		Description: "Delete a project",
		Tags:        []string{"Projects"},
		Security:    bearerAuth,
	}, s.HumaDeleteProject)

	// === Applications ===
	huma.Register(s.api, huma.Operation{
		OperationID: "list-applications",
		Method:      "GET",
		Path:        "/api/v1/applications",
		Summary:     "List Applications",
		Description: "List applications in an environment (namespace)",
		Tags:        []string{"Applications"},
		Security:    bearerAuth,
	}, s.HumaListApplications)

	// === Deployments ===
	huma.Register(s.api, huma.Operation{
		OperationID: "list-deployments",
		Method:      "GET",
		Path:        "/api/v1/deployments",
		Summary:     "List Deployments",
		Description: "Get all deployments from Kubernetes",
		Tags:        []string{"Deployments"},
		Security:    bearerAuth,
	}, s.HumaListDeployments)

	huma.Register(s.api, huma.Operation{
		OperationID: "create-deployment",
		Method:      "POST",
		Path:        "/api/v1/deployments",
		Summary:     "Create Deployment",
		Description: "Create a new deployment record",
		Tags:        []string{"Deployments"},
		Security:    bearerAuth,
	}, s.HumaCreateDeployment)

	huma.Register(s.api, huma.Operation{
		OperationID: "get-deployment",
		Method:      "GET",
		Path:        "/api/v1/deployments/{id}",
		Summary:     "Get Deployment",
		Description: "Get a specific deployment by ID",
		Tags:        []string{"Deployments"},
		Security:    bearerAuth,
	}, s.HumaGetDeployment)

	huma.Register(s.api, huma.Operation{
		OperationID: "delete-deployment",
		Method:      "DELETE",
		Path:        "/api/v1/deployments/{id}",
		Summary:     "Delete Deployment",
		Description: "Delete a deployment",
		Tags:        []string{"Deployments"},
		Security:    bearerAuth,
	}, s.HumaDeleteDeployment)

	huma.Register(s.api, huma.Operation{
		OperationID: "get-deployment-logs",
		Method:      "GET",
		Path:        "/api/v1/deployments/{id}/logs",
		Summary:     "Get Deployment Logs",
		Description: "Get logs for a specific deployment",
		Tags:        []string{"Deployments"},
		Security:    bearerAuth,
	}, s.HumaGetDeploymentLogs)

	// === Environments ===
	huma.Register(s.api, huma.Operation{
		OperationID: "list-environments",
		Method:      "GET",
		Path:        "/api/v1/environments",
		Summary:     "List Environments",
		Description: "Get all environments/namespaces",
		Tags:        []string{"Environments"},
		Security:    bearerAuth,
	}, s.HumaListEnvironments)

	huma.Register(s.api, huma.Operation{
		OperationID: "create-environment",
		Method:      "POST",
		Path:        "/api/v1/environments",
		Summary:     "Create Environment",
		Description: "Create a new environment",
		Tags:        []string{"Environments"},
		Security:    bearerAuth,
	}, s.HumaCreateEnvironment)

	huma.Register(s.api, huma.Operation{
		OperationID: "get-environment",
		Method:      "GET",
		Path:        "/api/v1/environments/{id}",
		Summary:     "Get Environment",
		Description: "Get a specific environment by ID",
		Tags:        []string{"Environments"},
		Security:    bearerAuth,
	}, s.HumaGetEnvironment)

	huma.Register(s.api, huma.Operation{
		OperationID: "update-environment",
		Method:      "PUT",
		Path:        "/api/v1/environments/{id}",
		Summary:     "Update Environment",
		Description: "Update an environment",
		Tags:        []string{"Environments"},
		Security:    bearerAuth,
	}, s.HumaUpdateEnvironment)

	// === Platform Queries ===
	huma.Register(s.api, huma.Operation{
		OperationID: "list-projects-by-platform",
		Method:      "GET",
		Path:        "/api/v1/platforms/{platformId}/projects",
		Summary:     "List Projects by Platform",
		Description: "Get all projects linked to a specific infrastructure platform",
		Tags:        []string{"Platform Queries"},
		Security:    bearerAuth,
	}, s.HumaListProjectsByPlatform)

	huma.Register(s.api, huma.Operation{
		OperationID: "list-deployments-by-platform",
		Method:      "GET",
		Path:        "/api/v1/platforms/{platformId}/deployments",
		Summary:     "List Deployments by Platform",
		Description: "Get all deployments running on a specific platform",
		Tags:        []string{"Platform Queries"},
		Security:    bearerAuth,
	}, s.HumaListDeploymentsByPlatform)

	huma.Register(s.api, huma.Operation{
		OperationID: "list-environments-by-platform",
		Method:      "GET",
		Path:        "/api/v1/platforms/{platformId}/environments",
		Summary:     "List Environments by Platform",
		Description: "Get all environments on a specific platform",
		Tags:        []string{"Platform Queries"},
		Security:    bearerAuth,
	}, s.HumaListEnvironmentsByPlatform)

	huma.Register(s.api, huma.Operation{
		OperationID: "get-platform-summary",
		Method:      "GET",
		Path:        "/api/v1/platforms/{platformId}/summary",
		Summary:     "Get Platform Summary",
		Description: "Get summary of all resources linked to a platform",
		Tags:        []string{"Platform Queries"},
		Security:    bearerAuth,
	}, s.HumaGetPlatformSummary)

	// === Namespace Queries ===
	huma.Register(s.api, huma.Operation{
		OperationID: "list-projects-by-namespace",
		Method:      "GET",
		Path:        "/api/v1/namespaces/{namespace}/projects",
		Summary:     "List Projects by Namespace",
		Description: "Get all projects/applications in a specific Kubernetes namespace (environment)",
		Tags:        []string{"Namespace Queries"},
		Security:    bearerAuth,
	}, s.HumaListProjectsByNamespace)

	// === Deploy Action ===
	huma.Register(s.api, huma.Operation{
		OperationID: "deploy",
		Method:      "POST",
		Path:        "/api/v1/deploy",
		Summary:     "Deploy",
		Description: "Trigger a deployment of a project to an environment",
		Tags:        []string{"Deployments"},
		Security:    bearerAuth,
	}, s.HumaDeploy)

	// === Dashboard ===
	huma.Register(s.api, huma.Operation{
		OperationID: "get-dashboard-stats",
		Method:      "GET",
		Path:        "/api/v1/dashboard/stats",
		Summary:     "Get Dashboard Stats",
		Description: "Get aggregated statistics for the dashboard",
		Tags:        []string{"Dashboard"},
		Security:    bearerAuth,
	}, s.HumaGetDashboardStats)

	huma.Register(s.api, huma.Operation{
		OperationID: "get-system-health",
		Method:      "GET",
		Path:        "/api/v1/dashboard/health",
		Summary:     "Get System Health",
		Description: "Get system health status",
		Tags:        []string{"Dashboard"},
		Security:    bearerAuth,
	}, s.HumaGetSystemHealth)

	// === App Management ===
	huma.Register(s.api, huma.Operation{
		OperationID: "get-app-status",
		Method:      "GET",
		Path:        "/api/v1/apps/{name}/status",
		Summary:     "Get App Status",
		Description: "Get status of an application across all environments",
		Tags:        []string{"App Management"},
		Security:    bearerAuth,
	}, s.HumaGetAppStatus)

	huma.Register(s.api, huma.Operation{
		OperationID: "scale-app",
		Method:      "POST",
		Path:        "/api/v1/apps/{name}/scale",
		Summary:     "Scale App",
		Description: "Scale an application in a specific environment",
		Tags:        []string{"App Management"},
		Security:    bearerAuth,
	}, s.HumaScaleApp)

	huma.Register(s.api, huma.Operation{
		OperationID: "start-app",
		Method:      "POST",
		Path:        "/api/v1/apps/{name}/start",
		Summary:     "Start App",
		Description: "Start an application in a specific environment",
		Tags:        []string{"App Management"},
		Security:    bearerAuth,
	}, s.HumaStartApp)

	huma.Register(s.api, huma.Operation{
		OperationID: "stop-app",
		Method:      "POST",
		Path:        "/api/v1/apps/{name}/stop",
		Summary:     "Stop App",
		Description: "Stop an application in a specific environment",
		Tags:        []string{"App Management"},
		Security:    bearerAuth,
	}, s.HumaStopApp)

	huma.Register(s.api, huma.Operation{
		OperationID: "restart-app",
		Method:      "POST",
		Path:        "/api/v1/apps/{name}/restart",
		Summary:     "Restart App",
		Description: "Restart an application in a specific environment",
		Tags:        []string{"App Management"},
		Security:    bearerAuth,
	}, s.HumaRestartApp)

	// === Low-level Deployment Management ===
	huma.Register(s.api, huma.Operation{
		OperationID: "get-deployment-status",
		Method:      "GET",
		Path:        "/api/v1/manage/{namespace}/{name}/status",
		Summary:     "Get Deployment Status",
		Description: "Get status of a specific Kubernetes deployment",
		Tags:        []string{"Deployment Management"},
		Security:    bearerAuth,
	}, s.HumaGetDeploymentStatus)

	huma.Register(s.api, huma.Operation{
		OperationID: "scale-deployment",
		Method:      "POST",
		Path:        "/api/v1/manage/{namespace}/{name}/scale",
		Summary:     "Scale Deployment",
		Description: "Scale a Kubernetes deployment",
		Tags:        []string{"Deployment Management"},
		Security:    bearerAuth,
	}, s.HumaScaleDeployment)

	huma.Register(s.api, huma.Operation{
		OperationID: "start-deployment",
		Method:      "POST",
		Path:        "/api/v1/manage/{namespace}/{name}/start",
		Summary:     "Start Deployment",
		Description: "Start a Kubernetes deployment",
		Tags:        []string{"Deployment Management"},
		Security:    bearerAuth,
	}, s.HumaStartDeployment)

	huma.Register(s.api, huma.Operation{
		OperationID: "stop-deployment",
		Method:      "POST",
		Path:        "/api/v1/manage/{namespace}/{name}/stop",
		Summary:     "Stop Deployment",
		Description: "Stop a Kubernetes deployment (scale to 0)",
		Tags:        []string{"Deployment Management"},
		Security:    bearerAuth,
	}, s.HumaStopDeployment)

	huma.Register(s.api, huma.Operation{
		OperationID: "restart-deployment",
		Method:      "POST",
		Path:        "/api/v1/manage/{namespace}/{name}/restart",
		Summary:     "Restart Deployment",
		Description: "Restart a Kubernetes deployment",
		Tags:        []string{"Deployment Management"},
		Security:    bearerAuth,
	}, s.HumaRestartDeployment)

	// ===== Templates =====

	huma.Register(s.api, huma.Operation{
		OperationID: "list-templates",
		Method:      "GET",
		Path:        "/api/v1/templates",
		Summary:     "List Templates",
		Description: "List all available Helm chart templates (Spring Boot, Flask, Node.js, etc.)",
		Tags:        []string{"Templates"},
		Security:    bearerAuth,
	}, s.HumaListTemplates)

	huma.Register(s.api, huma.Operation{
		OperationID: "get-template",
		Method:      "GET",
		Path:        "/api/v1/templates/{id}",
		Summary:     "Get Template",
		Description: "Get details of a specific template",
		Tags:        []string{"Templates"},
		Security:    bearerAuth,
	}, s.HumaGetTemplate)

	// ===== GitHub Integration =====

	huma.Register(s.api, huma.Operation{
		OperationID: "import-repository",
		Method:      "POST",
		Path:        "/api/v1/import/github",
		Summary:     "Import GitHub Repository",
		Description: "Import and analyze a GitHub repository, auto-detect framework",
		Tags:        []string{"Import"},
		Security:    bearerAuth,
	}, s.HumaImportRepository)

	// ===== Project Onboarding =====

	huma.Register(s.api, huma.Operation{
		OperationID: "onboard-project",
		Method:      "POST",
		Path:        "/api/v1/onboard",
		Summary:     "Onboard Project",
		Description: "Onboard a project from GitHub - auto-detect framework, generate Helm chart, and deploy",
		Tags:        []string{"Onboarding"},
		Security:    bearerAuth,
	}, s.HumaOnboardProject)

	// ===== AI Agent Integration =====

	huma.Register(s.api, huma.Operation{
		OperationID: "ai-agent-onboard",
		Method:      "POST",
		Path:        "/api/v1/onboard/ai",
		Summary:     "AI Agent Onboarding",
		Description: "Queue an AI agent-assisted onboarding job via MCP server",
		Tags:        []string{"Onboarding", "AI"},
		Security:    bearerAuth,
	}, s.HumaAIAgentOnboard)

	// ===== Onboarded Projects Query =====

	huma.Register(s.api, huma.Operation{
		OperationID: "list-onboarded-projects",
		Method:      "GET",
		Path:        "/api/v1/onboarded",
		Summary:     "List Onboarded Projects",
		Description: "List all onboarded projects from Kubernetes ConfigMaps",
		Tags:        []string{"Onboarding"},
		Security:    bearerAuth,
	}, s.HumaListOnboardedProjects)

	huma.Register(s.api, huma.Operation{
		OperationID: "get-onboarded-project",
		Method:      "GET",
		Path:        "/api/v1/onboarded/{namespace}/{name}",
		Summary:     "Get Onboarded Project Details",
		Description: "Get details of a specific onboarded project from Kubernetes ConfigMap",
		Tags:        []string{"Onboarding"},
		Security:    bearerAuth,
	}, s.HumaGetOnboardedProject)
}
