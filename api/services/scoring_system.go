package services

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"predictball_api/models"
)

// scoringSystemFile mirrors data/scoring/{sport}.json. Pointer fields keep an
// explicit 0 distinguishable from a missing key, so winnerPoints can be
// configured as 0 instead of silently falling back to result.
type scoringSystemFile struct {
	GoalDif      *int `json:"goalDif"`
	ExactScore   *int `json:"exactScore"`
	TeamGoals    *int `json:"teamGoals"`
	Scorer       *int `json:"scorer"`
	BothScorers  *int `json:"bothScorers"`
	Result       *int `json:"result"`
	WinnerPoints *int `json:"winnerPoints"`
}

func intValue(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

// GetScoringSystemForSport loads the scoring configuration for a sport from
// data/scoring/{sport}.json. There is no fallback to the legacy global
// scoringSystem.json: a missing sport config is an error.
func (s *PredictballAPIService) GetScoringSystemForSport(ctx context.Context, sport string) (*models.ScoringSystem, error) {
	file, err := os.ReadFile(filepath.Join("data", "scoring", sport+".json"))
	if err != nil {
		return nil, err
	}
	var data scoringSystemFile
	if err := json.Unmarshal(file, &data); err != nil {
		return nil, err
	}
	// winnerPoints is optional; fall back to the result value only
	// when the key is absent. An explicit 0 is honoured as configured.
	winnerPoints := 0
	if data.WinnerPoints != nil {
		winnerPoints = *data.WinnerPoints
	} else if data.Result != nil {
		winnerPoints = *data.Result
	}
	return &models.ScoringSystem{
		ScoreDif:       intValue(data.GoalDif),
		ScoreExact:     intValue(data.ExactScore),
		ScoreHomeExact: intValue(data.TeamGoals),
		ScoreAwayExact: intValue(data.TeamGoals),
		Scorer:         intValue(data.Scorer),
		BothScorers:    intValue(data.BothScorers),
		Result:         intValue(data.Result),
		WinnerPoints:   winnerPoints,
	}, nil
}

// GetScoringSystem is the legacy football scoring entry point (GET
// /scoring-system); it delegates to the per-sport football config.
func (s *PredictballAPIService) GetScoringSystem(ctx context.Context) (*models.ScoringSystem, error) {
	return s.GetScoringSystemForSport(ctx, models.SportFootball)
}
