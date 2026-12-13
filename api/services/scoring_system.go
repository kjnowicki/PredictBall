package services

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"predictball_api/models"
)

// GetScoringSystemForSport loads the scoring configuration for a sport from
// data/scoring/{sport}.json. There is no fallback to the legacy global
// scoringSystem.json: a missing sport config is an error.
func (s *PredictballAPIService) GetScoringSystemForSport(ctx context.Context, sport string) (*models.ScoringSystem, error) {
	file, err := os.ReadFile(filepath.Join("data", "scoring", sport+".json"))
	if err != nil {
		return nil, err
	}
	var data map[string]int
	if err := json.Unmarshal(file, &data); err != nil {
		return nil, err
	}
	// winnerPoints is optional; fall back to the result value.
	winnerPoints := data["winnerPoints"]
	if winnerPoints == 0 {
		winnerPoints = data["result"]
	}
	return &models.ScoringSystem{
		ScoreDif:       data["goalDif"],
		ScoreExact:     data["exactScore"],
		ScoreHomeExact: data["teamGoals"],
		ScoreAwayExact: data["teamGoals"],
		Scorer:         data["scorer"],
		BothScorers:    data["bothScorers"],
		Result:         data["result"],
		WinnerPoints:   winnerPoints,
	}, nil
}

// GetScoringSystem is the legacy football scoring entry point (GET
// /scoring-system); it delegates to the per-sport football config.
func (s *PredictballAPIService) GetScoringSystem(ctx context.Context) (*models.ScoringSystem, error) {
	return s.GetScoringSystemForSport(ctx, models.SportFootball)
}