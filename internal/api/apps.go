package api

import (
	"context"
	"os"

	"github.com/plate-platform/workloads-api/internal/services"
)

// ListAvailableAppsResponse represents the response for available apps
type ListAvailableAppsResponse struct {
	Body []services.AvailableApp
}

// HumaListAvailableApps handles listing available apps from Flows
func (s *Server) HumaListAvailableApps(ctx context.Context, input *struct{}) (*ListAvailableAppsResponse, error) {
	flowsBaseURL := os.Getenv("FLOWS_API_URL")
	if flowsBaseURL == "" {
		flowsBaseURL = "http://localhost:8086/api/v1"
	}
	
	flowsClient := services.NewFlowsClient(flowsBaseURL)
	apps, err := flowsClient.ListAvailableApps(ctx)
	if err != nil {
		// Return empty list instead of error - allows UI to show empty state
		apps = []services.AvailableApp{}
	}
	
	// Ensure Body is never nil
	if apps == nil {
		apps = []services.AvailableApp{}
	}
	
	return &ListAvailableAppsResponse{Body: apps}, nil
}
