package services

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func writeScoringFile(t *testing.T, content string) {
	t.Helper()
	if err := os.MkdirAll("data", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("data", "scoringSystem.json"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestGetScoringSystem_WinnerPointsFallback(t *testing.T) {
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(origWd)
	})

	svc := NewFootballAPIService("dummy_token")
	ctx := context.Background()

	t.Run("explicit winnerPoints is used", func(t *testing.T) {
		writeScoringFile(t, `{"result": 3, "winnerPoints": 5, "exactScore": 5}`)
		scoring, err := svc.GetScoringSystem(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if scoring.WinnerPoints != 5 {
			t.Errorf("WinnerPoints = %d, want 5", scoring.WinnerPoints)
		}
	})

	t.Run("missing winnerPoints falls back to result", func(t *testing.T) {
		writeScoringFile(t, `{"result": 3, "exactScore": 5}`)
		scoring, err := svc.GetScoringSystem(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if scoring.WinnerPoints != 3 {
			t.Errorf("WinnerPoints = %d, want fallback to result (3)", scoring.WinnerPoints)
		}
	})

	t.Run("explicit winnerPoints of 0 is honoured", func(t *testing.T) {
		writeScoringFile(t, `{"result": 3, "winnerPoints": 0}`)
		scoring, err := svc.GetScoringSystem(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if scoring.WinnerPoints != 0 {
			t.Errorf("WinnerPoints = %d, want explicit 0 (no fallback to result)", scoring.WinnerPoints)
		}
	})
}

func TestGetScoringSystem_SeedsDefaultWhenMissing(t *testing.T) {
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

	svc := NewOfflineFootballAPIService()
	scoring, err := svc.GetScoringSystem(context.Background())
	if err != nil {
		t.Fatalf("expected default scoring system without error, got: %v", err)
	}

	if scoring.Scorer != 10 ||
		scoring.ScoreDif != 2 ||
		scoring.ScoreHomeExact != 2 ||
		scoring.ScoreAwayExact != 2 ||
		scoring.ScoreExact != 5 ||
		scoring.Result != 3 ||
		scoring.BothScorers != 5 ||
		scoring.WinnerPoints != 3 {
		t.Fatalf("unexpected default scoring system: %+v", scoring)
	}

	if _, err := os.Stat(filepath.Join("data", "scoringSystem.json")); err != nil {
		t.Fatalf("expected data/scoringSystem.json to be seeded on disk, got: %v", err)
	}
}

func TestGetScoringSystem_PreservesExistingFile(t *testing.T) {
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

	if err := os.MkdirAll("data", 0755); err != nil {
		t.Fatalf("failed to create data dir: %v", err)
	}
	customJSON := `{"scorer": 99, "goalDif": 4, "teamGoals": 3, "exactScore": 8, "result": 6, "bothScorers": 7}`
	if err := os.WriteFile(filepath.Join("data", "scoringSystem.json"), []byte(customJSON), 0644); err != nil {
		t.Fatalf("failed to write custom scoring system: %v", err)
	}

	svc := NewOfflineFootballAPIService()
	scoring, err := svc.GetScoringSystem(context.Background())
	if err != nil {
		t.Fatalf("expected custom scoring system without error, got: %v", err)
	}

	if scoring.Scorer != 99 ||
		scoring.ScoreDif != 4 ||
		scoring.ScoreHomeExact != 3 ||
		scoring.ScoreAwayExact != 3 ||
		scoring.ScoreExact != 8 ||
		scoring.Result != 6 ||
		scoring.BothScorers != 7 ||
		scoring.WinnerPoints != 6 {
		t.Fatalf("unexpected custom scoring system: %+v", scoring)
	}
}

func TestGetScoringSystem_ReturnsErrorOnInvalidExistingJSON(t *testing.T) {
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

	if err := os.MkdirAll("data", 0755); err != nil {
		t.Fatalf("failed to create data dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join("data", "scoringSystem.json"), []byte("{invalid"), 0644); err != nil {
		t.Fatalf("failed to write invalid scoring system: %v", err)
	}

	svc := NewOfflineFootballAPIService()
	if _, err := svc.GetScoringSystem(context.Background()); err == nil {
		t.Fatalf("expected error for malformed scoringSystem.json, got nil")
	}
}
