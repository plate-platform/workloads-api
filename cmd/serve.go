package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/plate-platform/workloads-api/internal/api"
	"github.com/plate-platform/workloads-api/internal/config"
	"github.com/plate-platform/workloads-api/internal/services"
	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the Plate API server",
	Long:  `Start the Plate API server to handle deployment requests.`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.Load()

		serviceManager := services.NewManager(cfg)

		if err := serviceManager.Initialize(); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to initialize services: %v\n", err)
			os.Exit(1)
		}

		server := api.NewServer(cfg, serviceManager)

		srv := &http.Server{
			Addr:    ":" + cfg.Port,
			Handler: server.Router(),
		}

		go func() {
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				fmt.Fprintf(os.Stderr, "Failed to start server: %v\n", err)
				os.Exit(1)
			}
		}()

		fmt.Printf("Plate service started on port %s\n", cfg.Port)

		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit

		fmt.Println("Shutting down server...")

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "Server forced to shutdown: %v\n", err)
		}

		fmt.Println("Server exited")
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}
