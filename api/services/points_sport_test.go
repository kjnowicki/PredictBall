package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"predictball_api/models"
)

// failingTransport makes every outbound HTTP request fail immediately so
// settlement tests run offline against pre-seeded cache files.
type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, fmt.Errorf("network disabled in test")
}

func offlineSettlementService() *PredictballAPIService {
	svc := &PredictballAPIService{
		BaseURL:    "http://127.0.0.1:1",
		HTTPClient: &http.Client{Transport: failingTransport{}},
	}
	svc.FootballDataService.apiClient = svc
	return svc
}

// chdirTempSettlement moves to a temp dir and seeds the competition catalog.
func chdirTempSettlement(t *testing.T, entries []models.CompetitionEntry) {
	t.Helper()
	chdirTempForScoring(t)

	catalog, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll("data", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("data", "competitions.json"), catalog, 0644); err != nil {
		t.Fatal(err)
	}
}

func nbaSettlementEntry() models.CompetitionEntry {
	return models.CompetitionEntry{
		ID:    "NBA",
		Name:  "National Basketball Association",
		Sport: models.SportBasketball,
		Source: models.CompetitionSource{Type: "espn", Slug: "nba"},
	}
}

const basketballScoringWinner9 = `{"goalDif":0,"exactScore":0,"teamGoals":0,"scorer":0,"bothScorers":0,"result":0,"winnerPoints":9}`
const footballScoringWinner2 = `{"goalDif":1,"exactScore":2,"teamGoals":1,"scorer":1,"bothScorers":1,"result":1,"winnerPoints":2}`

func seedGlobalLeague(t *testing.T, compID string, fileName string, points int) {
	t.Helper()
	league := models.GlobalLeague{
		PredictionLeague: models.PredictionLeague{ID: 0, Name: "Global League", Public: true},
		Users:            []models.LeagueUser{{UserID: 1, Name: "Tester", Points: points}},
	}
	b, err := json.MarshalIndent(league, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join("data", "competitions", compID, "leagues", fileName)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0644); err != nil {
		t.Fatal(err)
	}
}

func leaguePoints(t *testing.T, compID string, fileName string) int {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("data", "competitions", compID, "leagues", fileName))
	if err != nil {
		t.Fatal(err)
	}
	var league models.GlobalLeague
	if err := json.Unmarshal(data, &league); err != nil {
		t.Fatal(err)
	}
	if len(league.Users) == 0 {
		t.Fatal("league has no users")
	}
	return league.Users[0].Points
}

// seedFinishedBasketballSchedule writes the cumulative schedule cache the
// basketball settlement path falls back to when the ESPN fetch fails.
func seedFinishedBasketballSchedule(t *testing.T, compID string) {
	t.Helper()
	match := models.Match{
		ID:         401,
		Sport:      models.SportBasketball,
		HomeTeamID: 14,
		AwayTeamID: 13,
		StartTime:  time.Date(2026, 12, 10, 23, 0, 0, 0, time.UTC),
		Status:     models.StatusFinished,
	}
	match.MatchDetails.HomeScore = 110
	match.MatchDetails.AwayScore = 102
	b, err := json.Marshal([]models.Match{match})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("cache", "schedules")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("%s_%d.json", filepath.Join(dir, compID+"_basketball"), time.Now().Add(24*time.Hour).Unix())
	if err := os.WriteFile(name, b, 0644); err != nil {
		t.Fatal(err)
	}
}

func seedWinnerPrediction(t *testing.T, userID, compID string) {
	t.Helper()
	preds := []models.Prediction{{ID: 1, UserID: 1, MatchID: 401, Winner: 14}}
	b, err := json.Marshal(preds)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join("data", "users", userID, "competition", compID, "predictions.json")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0644); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateGlobalLeaguePoints_SettlesBasketballWithBasketballScoring(t *testing.T) {
	chdirTempSettlement(t, []models.CompetitionEntry{nbaSettlementEntry()})
	writeSportScoringFile(t, models.SportFootball, footballScoringWinner2)
	writeSportScoringFile(t, models.SportBasketball, basketballScoringWinner9)
	seedGlobalLeague(t, "NBA", "0.json", 0)
	seedFinishedBasketballSchedule(t, "NBA")
	seedWinnerPrediction(t, "1", "NBA")

	s := offlineSettlementService()
	s.updateGlobalLeaguePoints(context.Background())

	if got := leaguePoints(t, "NBA", "0.json"); got != 9 {
		t.Errorf("points = %d, want 9 (basketball winnerPoints, not football's 2)", got)
	}
}

func TestUpdateGlobalLeaguePoints_SkipsCompetitionWithoutSportScoringConfig(t *testing.T) {
	chdirTempSettlement(t, []models.CompetitionEntry{nbaSettlementEntry()})
	writeSportScoringFile(t, models.SportFootball, footballScoringWinner2)
	// no basketball.json on purpose
	seedGlobalLeague(t, "NBA", "0.json", 0)
	seedFinishedBasketballSchedule(t, "NBA")
	seedWinnerPrediction(t, "1", "NBA")

	s := offlineSettlementService()
	s.updateGlobalLeaguePoints(context.Background())

	if got := leaguePoints(t, "NBA", "0.json"); got != 0 {
		t.Errorf("points = %d, want 0 (competition skipped: basketball scoring config missing)", got)
	}
}

func TestUpdateGlobalLeaguePoints_FootballConfigMissingDoesNotBlockBasketball(t *testing.T) {
	chdirTempSettlement(t, []models.CompetitionEntry{nbaSettlementEntry()})
	writeSportScoringFile(t, models.SportBasketball, basketballScoringWinner9)
	// no football.json on purpose
	seedGlobalLeague(t, "NBA", "0.json", 0)
	seedFinishedBasketballSchedule(t, "NBA")
	seedWinnerPrediction(t, "1", "NBA")

	s := offlineSettlementService()
	s.updateGlobalLeaguePoints(context.Background())

	if got := leaguePoints(t, "NBA", "0.json"); got != 9 {
		t.Errorf("points = %d, want 9 (basketball settles even without football config)", got)
	}
}

func TestUpdateGlobalCasualLeaguePoints_SettlesBasketballWithBasketballScoring(t *testing.T) {
	chdirTempSettlement(t, []models.CompetitionEntry{nbaSettlementEntry()})
	writeSportScoringFile(t, models.SportFootball, footballScoringWinner2)
	writeSportScoringFile(t, models.SportBasketball, basketballScoringWinner9)
	seedGlobalLeague(t, "NBA", "C.json", 0)
	seedFinishedBasketballSchedule(t, "NBA")
	seedWinnerPrediction(t, "1", "NBA")

	casual := map[string]any{"casualMatchIds": []int{401}}
	b, err := json.Marshal(casual)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("data", "competitions", "NBA", "casual_matches.json"), b, 0644); err != nil {
		t.Fatal(err)
	}

	s := offlineSettlementService()
	s.updateGlobalCasualLeaguePoints(context.Background())

	if got := leaguePoints(t, "NBA", "C.json"); got != 9 {
		t.Errorf("points = %d, want 9 (basketball winnerPoints)", got)
	}
}
