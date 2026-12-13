package services

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"predictball_api/models"
	"strings"
	"testing"
	"time"
)

func TestPutPrediction_BasketballWinnerValidation(t *testing.T) {
	// One scheduled game: Celtics (14) at... vs Lakers (13), starting in 3h.
	handler := func(req *http.Request) *http.Response {
		date := time.Now().Add(3 * time.Hour).Format(time.RFC3339)
		return jsonBodyResponse(http.StatusOK, espnScoreboardBody(
			espnFixtureEvent("pre", "500", date, "14", "13", "0", "0"),
		))
	}
	svc, _ := newBasketballTestService(t, handler)
	registerNBATestLeague(t, svc)
	ctx := context.Background()

	t.Run("winner outside the matchup is rejected", func(t *testing.T) {
		pred := models.Prediction{MatchID: 500, Winner: 99}
		_, err := svc.PutPrediction(ctx, "1", "NBA", pred)
		if err == nil {
			t.Fatal("expected rejection of winner that is not playing")
		}
		if !strings.Contains(err.Error(), "winner must be one of the two teams") {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("valid winner is accepted and persisted", func(t *testing.T) {
		pred := models.Prediction{MatchID: 500, Winner: 14}
		saved, err := svc.PutPrediction(ctx, "1", "NBA", pred)
		if err != nil {
			t.Fatal(err)
		}
		if saved.Winner != 14 {
			t.Errorf("saved winner = %d, want 14", saved.Winner)
		}

		preds, err := loadPredictions("1", "NBA")
		if err != nil {
			t.Fatal(err)
		}
		stored, ok := preds[500]
		if !ok {
			t.Fatal("prediction not persisted")
		}
		if stored.Winner != 14 {
			t.Errorf("stored winner = %d, want 14", stored.Winner)
		}

		// Prediction file lives under the basketball competition directory.
		if _, err := os.Stat(filepath.Join("data", "users", "1", "competition", "NBA", "predictions.json")); err != nil {
			t.Errorf("expected predictions.json under data/users/1/competition/NBA: %v", err)
		}
	})

	t.Run("winner zero stays a plain prediction", func(t *testing.T) {
		pred := models.Prediction{MatchID: 500, Winner: 0}
		if _, err := svc.PutPrediction(ctx, "1", "NBA", pred); err != nil {
			t.Fatalf("winner=0 must not trigger the matchup check: %v", err)
		}
	})
}

