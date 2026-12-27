package main

import (
	"testing"
)

func TestLoadServerStartupConfig_RefusesTestDataAPIInProduction(t *testing.T) {
	cases := []struct {
		name           string
		appEnv         string
		allowedOrigins string
		testToken      string
		adminToken     string
	}{
		{
			name:      "missing APP_ENV",
			appEnv:    "",
			testToken: "secret",
		},
		{
			name:      "APP_ENV=production",
			appEnv:    "production",
			testToken: "secret",
		},
		{
			name:      "APP_ENV=prod",
			appEnv:    "prod",
			testToken: "secret",
		},
		{
			name:           "production origin in ALLOWED_ORIGINS",
			appEnv:         "test",
			allowedOrigins: "https://predict-ball.eu,http://localhost:4200",
			testToken:      "secret",
		},
		{
			name:           "www production origin in ALLOWED_ORIGINS",
			appEnv:         "local",
			allowedOrigins: "https://www.predict-ball.eu",
			testToken:      "secret",
		},
		{
			name:       "missing TEST_DATA_TOKEN and ADMIN_TOKEN",
			appEnv:     "test",
			testToken:  "",
			adminToken: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("OFFLINE_MOCK_MODE", "true")
			t.Setenv("ENABLE_TEST_DATA_API", "true")
			t.Setenv("APP_ENV", tc.appEnv)
			t.Setenv("ALLOWED_ORIGINS", tc.allowedOrigins)
			t.Setenv("TEST_DATA_TOKEN", tc.testToken)
			t.Setenv("ADMIN_TOKEN", tc.adminToken)

			if _, err := loadServerStartupConfig(); err == nil {
				t.Fatalf("expected startup config error for case %q, got nil", tc.name)
			}
		})
	}
}

func TestLoadServerStartupConfig_ValidModes(t *testing.T) {
	t.Run("default production config disables test data API", func(t *testing.T) {
		t.Setenv("OFFLINE_MOCK_MODE", "false")
		t.Setenv("football_data_token", "prod-api-key")
		t.Setenv("ENABLE_TEST_DATA_API", "")
		t.Setenv("APP_ENV", "production")
		t.Setenv("ALLOWED_ORIGINS", "https://predict-ball.eu")

		cfg, err := loadServerStartupConfig()
		if err != nil {
			t.Fatalf("expected valid prod config, got error: %v", err)
		}
		if cfg.TestDataConfig.Enabled {
			t.Fatalf("expected TestDataConfig.Enabled=false in production")
		}
	})

	t.Run("explicit test opt-in with token and non-prod origins succeeds", func(t *testing.T) {
		t.Setenv("OFFLINE_MOCK_MODE", "true")
		t.Setenv("ENABLE_TEST_DATA_API", "true")
		t.Setenv("APP_ENV", "test")
		t.Setenv("ALLOWED_ORIGINS", "https://test.predict-ball.eu,http://localhost:4200")
		t.Setenv("TEST_DATA_TOKEN", "e2e-secret")
		t.Setenv("ADMIN_TOKEN", "")

		cfg, err := loadServerStartupConfig()
		if err != nil {
			t.Fatalf("expected valid test config, got error: %v", err)
		}
		if !cfg.TestDataConfig.Enabled || cfg.TestDataConfig.Token != "e2e-secret" {
			t.Fatalf("unexpected test config: %+v", cfg.TestDataConfig)
		}
	})

	t.Run("local opt-in falls back to ADMIN_TOKEN when TEST_DATA_TOKEN is unset", func(t *testing.T) {
		t.Setenv("OFFLINE_MOCK_MODE", "true")
		t.Setenv("ENABLE_TEST_DATA_API", "true")
		t.Setenv("APP_ENV", "local")
		t.Setenv("ALLOWED_ORIGINS", "http://localhost:4200")
		t.Setenv("TEST_DATA_TOKEN", "")
		t.Setenv("ADMIN_TOKEN", "fallback-admin-secret")

		cfg, err := loadServerStartupConfig()
		if err != nil {
			t.Fatalf("expected valid local config, got error: %v", err)
		}
		if !cfg.TestDataConfig.Enabled || cfg.TestDataConfig.Token != "fallback-admin-secret" {
			t.Fatalf("unexpected test config: %+v", cfg.TestDataConfig)
		}
	})
}
