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
	var data map[string]int
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	return &models.ScoringSystem{
		ScoreDif:       data["goalDif"],
		ScoreExact:     data["exactScore"],
		ScoreHomeExact: data["teamGoals"],
		ScoreAwayExact: data["teamGoals"],
		Scorer:         data["scorer"],
		BothScorers:    data["bothScorers"],
		Result:         data["result"],
	}, nil
}
