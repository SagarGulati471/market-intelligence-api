package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	routes "github.com/SagarGulati471/market-intelligence-api/internal/routes"
	"github.com/SagarGulati471/market-intelligence-api/internal/utils"
)

// Entry point for the server application

// Loads the environment configuration
// Initializes the server
// Registers the routes
// Set DB connection
// Starts listening for incoming requests.

type System struct {
	ctx       context.Context
	logger    *slog.Logger
	envConfig utils.EnvConfig
}

func main() {

	// Load the environment configuration
	envConfig := utils.LoadEnvConfig()

	// Initializibg the Logger
	logger := utils.InitializeLogger(envConfig)

	system := System{
		ctx:       context.Background(),
		logger:    logger,
		envConfig: envConfig,
	}

	system.logger.Info("System initialized", "system", system)
	// Initialize the server
	// Server should be placed in
	server := &http.Server{
		Addr: "0.0.0.0:9000",
		// Good practice to set timeouts to avoid Slowloris attacks.
		WriteTimeout: time.Second * 15,
		ReadTimeout:  time.Second * 15,
		IdleTimeout:  time.Second * 60,
		Handler:      routes.InitRoutes(logger), // Pass our instance of gorilla/mux in.
	}

	// Start the server
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		system.logger.Error("Server failed to start", "error", err)
	}
	system.logger.Info("Server stopped")

	// Load the routes
	// utils.loadRoutes(server)

	// Start listening for incoming requests
	// server.Listen()

}
