package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"predictball_api/handlers"
	"predictball_api/services"
	"strings"
	_ "time/tzdata"

	"github.com/joho/godotenv"
)

func isTruthyEnv(key string) bool {
	val := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	return val == "true" || val == "1" || val == "yes"
}

type serverStartupConfig struct {
	OfflineMockMode bool
	APIKey          string
	TestDataConfig  handlers.TestDataAPIConfig
}

func loadServerStartupConfig() (serverStartupConfig, error) {
	testCfg, err := handlers.LoadTestDataAPIConfigFromEnv()
	if err != nil {
		return serverStartupConfig{}, err
	}

	offlineMockMode := isTruthyEnv("OFFLINE_MOCK_MODE")
	apiKey := os.Getenv("football_data_token")
	if !offlineMockMode && apiKey == "" {
		return serverStartupConfig{}, fmt.Errorf("football_data_token environment variable is not set (or set OFFLINE_MOCK_MODE=true)")
	}

	return serverStartupConfig{
		OfflineMockMode: offlineMockMode,
		APIKey:          apiKey,
		TestDataConfig:  testCfg,
	}, nil
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: No .env file found")
	}

	cfg, err := loadServerStartupConfig()
	if err != nil {
		log.Fatal(err)
	}

	var svc *services.PredictballAPIService
	if cfg.OfflineMockMode {
		log.Println("Running in OFFLINE_MOCK_MODE: external football-data API disabled; serving cached data with mock fallbacks")
		svc = services.NewOfflineFootballAPIService()
	} else {
		svc = services.NewFootballAPIService(cfg.APIKey)
	}

	if cfg.TestDataConfig.Enabled {
		log.Printf("WARNING: Test Data API ENABLED (APP_ENV=%s). Registering /api/test/* and /test/* endpoints.", cfg.TestDataConfig.AppEnv)
		svc.EnableTestDataStore()
	}

	mockSvc := services.NewTemplateService()

	svc.StartPointsUpdater(context.Background())

	handler, err := handlers.NewAPIHandlerWithConfig(svc, cfg.TestDataConfig)
	if err != nil {
		log.Fatalf("Invalid API handler configuration: %v", err)
	}
	mockHandler := handlers.NewAPIHandler(mockSvc)

	mux := http.NewServeMux()
	mockMux := http.NewServeMux()

	wrapperHandler := handlers.RegisterRoutes(mux, handler)
	mockWrapperHandler := handlers.RegisterRoutes(mockMux, mockHandler)

	port := ":8080"
	mockPort := ":8081"

	go func() {
		log.Printf("Starting server on port %s", port)
		if err := http.ListenAndServe(port, wrapperHandler); err != nil {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	log.Printf("Starting server on port %s", mockPort)
	if err := http.ListenAndServe(mockPort, mockWrapperHandler); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
