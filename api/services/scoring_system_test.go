package services

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func writeScoringFile(t *testing.T, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join("data", "scoring"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("data", "scoring", "football.json"), []byte(content), 0644); err != nil {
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
	defer os.Chdir(origWd)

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

	t.Run("missing file is an error", func(t *testing.T) {
		if err := os.Remove(filepath.Join("data", "scoring", "football.json")); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.GetScoringSystem(ctx); err == nil {
			t.Error("expected error when scoring file is absent")
		}
	})
}
