package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	footballdata "predictball_api/models/football-data"
	"testing"
)

func TestOfflineMode_UsesExpiredCacheWithoutCallingExternalAPI(t *testing.T) {
	tmpDir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get cwd: %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(origWD)
	})

	externalCalled := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		externalCalled = true
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	// Seed an expired cache file (expUnix = 1 -> 1970) for competitions
	cacheDir := filepath.Join("cache", "competitions")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		t.Fatalf("failed to create cache dir: %v", err)
	}
	cached := CompetitionsResponse{
		Count: 1,
		Competitions: []footballdata.Competition{
			{ID: 2021, Name: "Cached Premier League", Code: "PL"},
		},
	}
	b, _ := json.Marshal(cached)
	// Empty query params FNV-32a hash is 811c9dc5
	if err := os.WriteFile(filepath.Join(cacheDir, "811c9dc5_1.json"), b, 0644); err != nil {
		t.Fatalf("failed to write expired cache file: %v", err)
	}

	svc := NewOfflineFootballAPIService()
	svc.BaseURL = server.URL

	comps, err := svc.GetAllAvailableCompetitions(context.Background())
	if err != nil {
		t.Fatalf("expected cached competitions without error, got: %v", err)
	}
	if externalCalled {
		t.Fatalf("expected zero calls to external API in offline mock mode")
	}
	if len(comps) != 1 || comps[0].Name != "Cached Premier League" {
		t.Fatalf("expected cached competition, got: %+v", comps)
	}
}

func TestOfflineMode_FallsBackToMocksOnCacheMiss(t *testing.T) {
	tmpDir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get cwd: %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(origWD)
	})

	externalCalled := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		externalCalled = true
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	svc := NewOfflineFootballAPIService()
	svc.BaseURL = server.URL

	comps, err := svc.GetAllAvailableCompetitions(context.Background())
	if err != nil {
		t.Fatalf("expected mock fallback competitions, got error: %v", err)
	}
	if len(comps) == 0 {
		t.Fatalf("expected at least one mock competition on cache miss")
	}

	matches, err := svc.FootballDataService.GetMatches(context.Background(), "PL", map[string]string{"season": "2026"})
	if err != nil {
		t.Fatalf("expected mock fallback matches, got error: %v", err)
	}
	if len(matches.Matches) == 0 {
		t.Fatalf("expected mock matches on cache miss")
	}

	team, err := svc.GetTeamDetails(context.Background(), 10, nil)
	if err != nil || team == nil || team.ID != 10 {
		t.Fatalf("expected mock team fallback, got team=%+v err=%v", team, err)
	}

	if externalCalled {
		t.Fatalf("expected zero calls to external API in offline mock mode")
	}
}
