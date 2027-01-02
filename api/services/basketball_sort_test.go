package services

import (
	"sort"
	"testing"
	"time"

	"predictball_api/models"
)

func TestBasketballSchedule_SameStartTimeSortedByID(t *testing.T) {
	now := time.Now().UTC()
	matches := []models.Match{
		{ID: 300, StartTime: now, Sport: models.SportBasketball},
		{ID: 100, StartTime: now, Sport: models.SportBasketball},
		{ID: 200, StartTime: now, Sport: models.SportBasketball},
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].StartTime.Equal(matches[j].StartTime) {
			return matches[i].ID < matches[j].ID
		}
		return matches[i].StartTime.Before(matches[j].StartTime)
	})

	if matches[0].ID != 100 || matches[1].ID != 200 || matches[2].ID != 300 {
		t.Errorf("expected IDs [100, 200, 300], got [%d, %d, %d]",
			matches[0].ID, matches[1].ID, matches[2].ID)
	}
}

func TestBasketballSchedule_DifferentStartTimesSortedChronologically(t *testing.T) {
	now := time.Now().UTC()
	matches := []models.Match{
		{ID: 300, StartTime: now.Add(2 * time.Hour), Sport: models.SportBasketball},
		{ID: 100, StartTime: now.Add(1 * time.Hour), Sport: models.SportBasketball},
		{ID: 200, StartTime: now.Add(1 * time.Hour), Sport: models.SportBasketball},
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].StartTime.Equal(matches[j].StartTime) {
			return matches[i].ID < matches[j].ID
		}
		return matches[i].StartTime.Before(matches[j].StartTime)
	})

	// First: ID=100 (1h, lowest ID), then ID=200 (1h), then ID=300 (2h)
	if matches[0].ID != 100 || matches[1].ID != 200 || matches[2].ID != 300 {
		t.Errorf("expected IDs [100, 200, 300], got [%d, %d, %d]",
			matches[0].ID, matches[1].ID, matches[2].ID)
	}
}
