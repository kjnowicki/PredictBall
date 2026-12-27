package services

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"predictball_api/models"
)

const scoringSystemPath = "data/scoringSystem.json"

//go:embed default_scoring_system.json
var defaultScoringSystemJSON []byte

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
	file, err := os.ReadFile(scoringSystemPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		file = s.seedDefaultScoringSystem()
	}
	return parseScoringSystem(file)
}

func (s *PredictballAPIService) seedDefaultScoringSystem() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()

	if existing, err := os.ReadFile(scoringSystemPath); err == nil {
		return existing
	}

	if err := os.MkdirAll(filepath.Dir(scoringSystemPath), 0755); err != nil {
		log.Printf("Warning: failed to create directory for %s, using embedded default: %v", scoringSystemPath, err)
		return defaultScoringSystemJSON
	}

	f, err := os.OpenFile(scoringSystemPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			if existing, readErr := os.ReadFile(scoringSystemPath); readErr == nil {
				return existing
			}
		}
		log.Printf("Warning: failed to create default %s, using embedded default: %v", scoringSystemPath, err)
		return defaultScoringSystemJSON
	}

	if _, err := f.Write(defaultScoringSystemJSON); err != nil {
		_ = f.Close()
		_ = os.Remove(scoringSystemPath)
		log.Printf("Warning: failed to write default %s, using embedded default: %v", scoringSystemPath, err)
		return defaultScoringSystemJSON
	}

	if err := f.Close(); err != nil {
		log.Printf("Warning: failed to close default %s: %v", scoringSystemPath, err)
	}

	log.Printf("Initialized missing %s with default scoring system", scoringSystemPath)
	return defaultScoringSystemJSON
}

func parseScoringSystem(raw []byte) (*models.ScoringSystem, error) {
	var data scoringSystemFile
	if err := json.Unmarshal(raw, &data); err != nil {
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