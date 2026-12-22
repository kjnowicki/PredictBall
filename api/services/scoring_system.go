package services

import (
	"context"
	"encoding/json"
	"os"
	"predictball_api/models"
)

// scoringSystemFile mirrors data/scoringSystem.json. Pointer fields keep an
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

func (s *PredictballAPIService) GetScoringSystem(ctx context.Context) (*models.ScoringSystem, error) {
	file, err := os.ReadFile("data/scoringSystem.json")
	if err != nil {
		return nil, err
	}
	var data scoringSystemFile
	if err := json.Unmarshal(file, &data); err != nil {
		return nil, err
	}
	// winnerPoints is optional; fall back to the football result value only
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