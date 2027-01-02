package services

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"predictball_api/models"
)

func writeSportScoringFile(t *testing.T, sport string, content string) {
	t.Helper()
	dir := filepath.Join("data", "scoring")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, sport+".json"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func chdirTempForScoring(t *testing.T) {
	t.Helper()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })
}

func TestGetScoringSystemForSport(t *testing.T) {
	chdirTempForScoring(t)
	svc := NewFootballAPIService("dummy_token")
	ctx := context.Background()

	t.Run("reads per-sport config", func(t *testing.T) {
		writeSportScoringFile(t, models.SportBasketball, `{"winnerPoints": 5, "result": 2}`)
		scoring, err := svc.GetScoringSystemForSport(ctx, models.SportBasketball)
		if err != nil {
			t.Fatal(err)
		}
		if scoring.WinnerPoints != 5 {
			t.Errorf("WinnerPoints = %d, want 5", scoring.WinnerPoints)
		}
		if scoring.Result != 2 {
			t.Errorf("Result = %d, want 2", scoring.Result)
		}
	})

	t.Run("missing winnerPoints falls back to result", func(t *testing.T) {
		writeSportScoringFile(t, models.SportBasketball, `{"result": 4}`)
		scoring, err := svc.GetScoringSystemForSport(ctx, models.SportBasketball)
		if err != nil {
			t.Fatal(err)
		}
		if scoring.WinnerPoints != 4 {
			t.Errorf("WinnerPoints = %d, want fallback to result (4)", scoring.WinnerPoints)
		}
	})

	t.Run("missing sport file is an error", func(t *testing.T) {
		if _, err := svc.GetScoringSystemForSport(ctx, "tennis"); err == nil {
			t.Error("expected error when data/scoring/tennis.json is absent")
		}
	})

	t.Run("football config does not leak to other sports", func(t *testing.T) {
		if err := os.Remove(filepath.Join("data", "scoring", models.SportBasketball+".json")); err != nil {
			t.Fatal(err)
		}
		writeSportScoringFile(t, models.SportFootball, `{"result": 3, "exactScore": 5}`)
		if _, err := svc.GetScoringSystemForSport(ctx, models.SportBasketball); err == nil {
			t.Error("expected error: basketball config must not be served by the football file")
		}
	})
}

func TestGetScoringSystem_DelegatesToFootballConfig(t *testing.T) {
	chdirTempForScoring(t)
	svc := NewFootballAPIService("dummy_token")
	ctx := context.Background()

	writeSportScoringFile(t, models.SportFootball, `{"result": 3, "winnerPoints": 6, "exactScore": 5}`)

	scoring, err := svc.GetScoringSystem(ctx)
	if err != nil {
		t.Fatalf("legacy GetScoringSystem must read data/scoring/football.json: %v", err)
	}
	if scoring.WinnerPoints != 6 {
		t.Errorf("WinnerPoints = %d, want 6", scoring.WinnerPoints)
	}
}
