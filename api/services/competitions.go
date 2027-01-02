package services

import (
	"context"
	"strings"

	"predictball_api/models"
)

// GetCompetitionsForSport lists the registered competitions of a sport from
// the unified catalog (data/competitions.json). Sport matching is
// case-insensitive. An empty list — not an error — is returned when the
// sport has no registered competitions or the catalog file is absent.
func (s *PredictballAPIService) GetCompetitionsForSport(ctx context.Context, sport string) ([]models.CompetitionEntry, error) {
	out := []models.CompetitionEntry{}
	for _, entry := range readCompetitionCatalog() {
		if strings.EqualFold(entry.Sport, sport) {
			out = append(out, entry)
		}
	}
	return out, nil
}
