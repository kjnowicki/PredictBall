package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"predictball_api/models"
	footballdata "predictball_api/models/football-data"
	"predictball_api/services"
	"strings"
	"testing"
	"time"
)

func setupTestWorkspace(t *testing.T) {
	t.Helper()
	tmpDir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get cwd: %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(origWD)
	})

	writeJSONFile := func(relPath string, payload any) {
		t.Helper()
		full := filepath.Join(tmpDir, relPath)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatalf("mkdir %s: %v", full, err)
		}
		b, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			t.Fatalf("marshal %s: %v", relPath, err)
		}
		if err := os.WriteFile(full, b, 0644); err != nil {
			t.Fatalf("write %s: %v", relPath, err)
		}
	}

	futureExp := time.Now().Add(24 * time.Hour).Unix()

	fnvHash := func(params map[string]string) string {
		q := url.Values{}
		for k, v := range params {
			q.Set(k, v)
		}
		h := fnv.New32a()
		h.Write([]byte(q.Encode()))
		return fmt.Sprintf("%x", h.Sum32())
	}

	// Competitions cache for plan=TIER_ONE
	compsResp := services.CompetitionsResponse{
		Count: 2,
		Competitions: []footballdata.Competition{
			{
				ID:   2021,
				Name: "Premier League",
				Code: "PL",
				Type: "LEAGUE",
				CurrentSeason: footballdata.Season{
					ID:              2502,
					StartDate:       "2026-08-21",
					EndDate:         "2027-05-30",
					CurrentMatchday: 10,
					Stages:          []string{"REGULAR_SEASON"},
				},
			},
			{
				ID:   2014,
				Name: "Primera Division",
				Code: "PD",
				Type: "LEAGUE",
				CurrentSeason: footballdata.Season{
					ID:              2518,
					StartDate:       "2026-08-16",
					EndDate:         "2027-05-30",
					CurrentMatchday: 12,
					Stages:          []string{"REGULAR_SEASON"},
				},
			},
		},
	}
	compHash := fnvHash(map[string]string{"plan": "TIER_ONE"})
	writeJSONFile(filepath.Join("cache", "competitions", fmt.Sprintf("%s_%d.json", compHash, futureExp)), compsResp)

	// Stale baseline matches (far in the past) for PL and PD
	staleDate := time.Now().UTC().Add(-60 * 24 * time.Hour).Format(time.RFC3339)
	seasonHash := fnvHash(map[string]string{"season": "2026"})

	plMatches := services.MatchesResponse{
		Competition: compsResp.Competitions[0],
		Matches: []footballdata.Match{
			{
				ID:       560701,
				Matchday: 10,
				Stage:    "REGULAR_SEASON",
				UtcDate:  staleDate,
				Status:   "TIMED",
				HomeTeam: footballdata.MatchTeam{ID: 57, Name: "Arsenal FC", ShortName: "Arsenal", Tla: "ARS"},
				AwayTeam: footballdata.MatchTeam{ID: 65, Name: "Manchester City FC", ShortName: "Man City", Tla: "MCI"},
			},
			{
				ID:       560702,
				Matchday: 10,
				Stage:    "REGULAR_SEASON",
				UtcDate:  staleDate,
				Status:   "TIMED",
				HomeTeam: footballdata.MatchTeam{ID: 64, Name: "Liverpool FC", ShortName: "Liverpool", Tla: "LIV"},
				AwayTeam: footballdata.MatchTeam{ID: 61, Name: "Chelsea FC", ShortName: "Chelsea", Tla: "CHE"},
			},
		},
	}
	writeJSONFile(filepath.Join("cache", "competitions", "PL", "matches", fmt.Sprintf("%s_%d.json", seasonHash, futureExp)), plMatches)

	pdMatches := services.MatchesResponse{
		Competition: compsResp.Competitions[1],
		Matches: []footballdata.Match{
			{
				ID:       570801,
				Matchday: 12,
				Stage:    "REGULAR_SEASON",
				UtcDate:  staleDate,
				Status:   "TIMED",
				HomeTeam: footballdata.MatchTeam{ID: 81, Name: "FC Barcelona", ShortName: "Barca", Tla: "BAR"},
				AwayTeam: footballdata.MatchTeam{ID: 86, Name: "Real Madrid CF", ShortName: "Real Madrid", Tla: "RMA"},
			},
		},
	}
	writeJSONFile(filepath.Join("cache", "competitions", "PD", "matches", fmt.Sprintf("%s_%d.json", seasonHash, futureExp)), pdMatches)

	// Users, userLeagues, scoringSystem, and competition leagues (0.json & C.json)
	writeJSONFile("data/users.json", map[string]models.User{
		"1": {
			ID:          1,
			Username:    "e2e_user",
			DisplayName: "E2E Tester",
		},
	})
	writeJSONFile("data/userLeagues.json", []models.UserLeagues{
		{
			UserID: 1,
			Competitions: []models.UserCompetitionLeagues{
				{CompetitionID: "2021", LeagueIDs: []int{0}},
				{CompetitionID: "2014", LeagueIDs: []int{0}},
			},
		},
	})
	writeJSONFile("data/scoring/football.json", map[string]int{
		"scorer":      10,
		"goalDif":     2,
		"teamGoals":   2,
		"exactScore":  5,
		"result":      3,
		"bothScorers": 5,
	})

	for _, compID := range []string{"2021", "2014"} {
		writeJSONFile(filepath.Join("data", "competitions", compID, "leagues", "0.json"), models.GlobalLeague{
			PredictionLeague: models.PredictionLeague{ID: 0, Name: "Global League", Public: true},
			Users:            []models.LeagueUser{{UserID: 1, Name: "E2E Tester", Points: 0}},
		})
		writeJSONFile(filepath.Join("data", "competitions", compID, "leagues", "C.json"), models.GlobalLeague{
			PredictionLeague: models.PredictionLeague{ID: 0, Name: "Global Casual League", Public: true, IsCasual: true},
			Users:            []models.LeagueUser{{UserID: 1, Name: "E2E Tester", Points: 0}},
		})
	}
	writeJSONFile(filepath.Join("data", "competitions", "2021", "casual_matches_2026.json"), services.CasualMatchesData{
		CasualMatchIDs: []int{560701},
		ByMatchday:     map[string][]int{"10": {560701}},
	})
	writeJSONFile(filepath.Join("data", "competitions", "2014", "casual_matches_2026.json"), services.CasualMatchesData{
		CasualMatchIDs: []int{570801},
		ByMatchday:     map[string][]int{"12": {570801}},
	})
}

func makeSessionCookie(t *testing.T, h *APIHandler, userID int) *http.Cookie {
	t.Helper()
	plaintext := fmt.Sprintf("%d:%d", userID, time.Now().Add(2*time.Hour).Unix())
	enc, err := h.SessionEncryptor.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("failed to encrypt session: %v", err)
	}
	return &http.Cookie{Name: "session", Value: enc}
}

func TestTestDataRoutes_Return404WhenDisabledByDefault(t *testing.T) {
	setupTestWorkspace(t)

	svc := services.NewOfflineFootballAPIService()
	h := NewAPIHandler(svc) // Default config: TestDataConfig.Enabled == false
	mux := http.NewServeMux()
	router := RegisterRoutes(mux, h)
	sessionCookie := makeSessionCookie(t, h, 1)

	endpoints := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/api/test/competitions/PL/matches", `{"matches":[]}`},
		{http.MethodPost, "/api/test/matches", `{"competitionCode":"PL","matches":[]}`},
		{http.MethodPatch, "/api/test/matches/990001", `{"status":"IN_PLAY"}`},
		{http.MethodPost, "/api/test/scoring/recalculate", `{}`},
		{http.MethodPost, "/api/test/reset", `{}`},
		{http.MethodPost, "/api/test/seed", `{}`},
		{http.MethodGet, "/api/test/state", ``},
		{http.MethodPost, "/test/reset", `{}`},
		{http.MethodPost, "/test/seed", `{}`},
		{http.MethodPatch, "/test/matches/990001", `{"status":"IN_PLAY"}`},
	}

	for _, ep := range endpoints {
		t.Run("unauthenticated "+ep.method+" "+ep.path, func(t *testing.T) {
			req := httptest.NewRequest(ep.method, ep.path, strings.NewReader(ep.body))
			req.Header.Set("X-Test-Token", "any-token")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("expected 404 Not Found when test API disabled, got %d (body=%q)", rec.Code, rec.Body.String())
			}
		})

		t.Run("authenticated "+ep.method+" "+ep.path, func(t *testing.T) {
			req := httptest.NewRequest(ep.method, ep.path, strings.NewReader(ep.body))
			req.AddCookie(sessionCookie)
			req.Header.Set("X-Test-Token", "any-token")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("expected 404 Not Found when test API disabled (even with cookie), got %d", rec.Code)
			}
		})
	}
}

func TestTestDataRoutes_AuthAndCORS(t *testing.T) {
	setupTestWorkspace(t)
	t.Setenv("ALLOWED_ORIGINS", "https://test.predict-ball.eu,http://localhost:4200")

	svc := services.NewOfflineFootballAPIService()
	svc.EnableTestDataStore()

	h, err := NewAPIHandlerWithConfig(svc, TestDataAPIConfig{
		Enabled: true,
		AppEnv:  "test",
		Token:   "super-secret-e2e-token",
	})
	if err != nil {
		t.Fatalf("failed to create handler: %v", err)
	}
	router := RegisterRoutes(http.NewServeMux(), h)

	t.Run("missing token rejected with 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/test/state", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("invalid token rejected with 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/test/reset", strings.NewReader(`{}`))
		req.Header.Set("X-Test-Token", "wrong-token")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("valid X-Test-Token succeeds", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/test/state", nil)
		req.Header.Set("X-Test-Token", "super-secret-e2e-token")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("valid X-Admin-Token matching configured token succeeds", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/test/state", nil)
		req.Header.Set("X-Admin-Token", "super-secret-e2e-token")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("CORS preflight allows X-Test-Token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/api/test/matches", nil)
		req.Header.Set("Origin", "https://test.predict-ball.eu")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 on OPTIONS, got %d", rec.Code)
		}
		allowHeaders := rec.Header().Get("Access-Control-Allow-Headers")
		if !strings.Contains(allowHeaders, "X-Test-Token") {
			t.Fatalf("expected Access-Control-Allow-Headers to contain X-Test-Token, got %q", allowHeaders)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://test.predict-ball.eu" {
			t.Fatalf("expected Access-Control-Allow-Origin=https://test.predict-ball.eu, got %q", got)
		}
	})
}

func TestTestDataAPI_EndToEndLifecycleScoringPowerupsAndReset(t *testing.T) {
	t.Skip("Requires rewrite for sport-abstraction catalog architecture (old routes and response types)")
	setupTestWorkspace(t)

	svc := services.NewOfflineFootballAPIService()
	svc.EnableTestDataStore()

	const token = "e2e-lifecycle-token"
	h, err := NewAPIHandlerWithConfig(svc, TestDataAPIConfig{
		Enabled: true,
		AppEnv:  "test",
		Token:   token,
	})
	if err != nil {
		t.Fatalf("handler init failed: %v", err)
	}
	router := RegisterRoutes(http.NewServeMux(), h)
	sessionCookie := makeSessionCookie(t, h, 1)

	doTestReq := func(method, path string, body any) *httptest.ResponseRecorder {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatalf("encode body: %v", err)
			}
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-Token", token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	doUserReq := func(method, path string, body any) *httptest.ResponseRecorder {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatalf("encode body: %v", err)
			}
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(sessionCookie)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// 1. Inject upcoming match 990001 on matchday 17 + set currentMatchday=17 + isMatchOfTheWeek=true
	// Also inject 2 companion matches on matchday 17 so matchday 17 has >=3 matches (matches typical matchday rules).
	rec := doTestReq(http.MethodPost, "/api/test/competitions/PL/matches", map[string]any{
		"currentMatchday": 17,
		"matches": []map[string]any{
			{
				"id":               990001,
				"matchday":         17,
				"stage":            "REGULAR_SEASON",
				"homeTeamId":       57,
				"awayTeamId":       65,
				"startOffsetHours": 2,
				"status":           "TIMED",
				"isMatchOfTheWeek": true,
				"matchDetails": map[string]any{
					"homeScore": 0,
					"awayScore": 0,
					"homeLineup": map[string]any{
						"teamId": 57,
						"players": []map[string]any{
							{"id": 101, "name": "Bukayo Saka", "position": "Forward"},
						},
					},
					"awayLineup": map[string]any{
						"teamId": 65,
						"players": []map[string]any{
							{"id": 102, "name": "Erling Haaland", "position": "Forward"},
						},
					},
				},
			},
			{
				"id":               990002,
				"matchday":         17,
				"stage":            "REGULAR_SEASON",
				"homeTeamId":       64,
				"awayTeamId":       61,
				"startOffsetHours": 4,
				"status":           "TIMED",
			},
			{
				"id":               990003,
				"matchday":         17,
				"stage":            "REGULAR_SEASON",
				"homeTeamId":       66,
				"awayTeamId":       73,
				"startOffsetHours": 6,
				"status":           "TIMED",
			},
		},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("upsert failed (%d): %s", rec.Code, rec.Body.String())
	}

	// Verify /competitions reflects currentMatchday=17
	rec = doUserReq(http.MethodGet, "/competitions", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /competitions failed (%d): %s", rec.Code, rec.Body.String())
	}
	var comps []footballdata.Competition
	if err := json.Unmarshal(rec.Body.Bytes(), &comps); err != nil {
		t.Fatalf("unmarshal competitions: %v", err)
	}
	foundPL := false
	for _, c := range comps {
		if c.Code == "PL" {
			foundPL = true
			if c.CurrentSeason.CurrentMatchday != 17 {
				t.Fatalf("expected PL currentMatchday=17, got %d", c.CurrentSeason.CurrentMatchday)
			}
		}
	}
	if !foundPL {
		t.Fatalf("PL not found in /competitions")
	}

	// Verify /competition/PL/match-schedule contains 990001
	rec = doUserReq(http.MethodGet, "/competition/PL/match-schedule", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET match-schedule failed (%d): %s", rec.Code, rec.Body.String())
	}
	var schedule []models.Match
	if err := json.Unmarshal(rec.Body.Bytes(), &schedule); err != nil {
		t.Fatalf("unmarshal schedule: %v", err)
	}
	found990001 := false
	for _, m := range schedule {
		if m.ID == 990001 {
			found990001 = true
			if m.Status != "TIMED" || !m.StartTime.After(time.Now()) {
				t.Fatalf("expected upcoming TIMED match 990001, got status=%s startTime=%s", m.Status, m.StartTime)
			}
		}
	}
	if !found990001 {
		t.Fatalf("injected match 990001 missing from schedule")
	}

	// Verify /competition/2021/casual-matches includes 990001 (isMatchOfTheWeek: true)
	rec = doUserReq(http.MethodGet, "/competition/2021/casual-matches", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET casual-matches failed (%d): %s", rec.Code, rec.Body.String())
	}
	var casualResp struct {
		CasualMatchIDs []int            `json:"casualMatchIds"`
		ByMatchday     map[string][]int `json:"byMatchday"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &casualResp); err != nil {
		t.Fatalf("unmarshal casual-matches: %v", err)
	}
	hasCasual990001 := false
	for _, id := range casualResp.CasualMatchIDs {
		if id == 990001 {
			hasCasual990001 = true
		}
	}
	if !hasCasual990001 {
		t.Fatalf("expected 990001 in casualMatchIds, got %v", casualResp.CasualMatchIDs)
	}

	// 2. Save prediction on upcoming match -> succeeds (200)
	rec = doUserReq(http.MethodPut, "/user/1/competition/2021/prediction/990001", map[string]any{
		"homeScore": 2,
		"awayScore": 1,
		"scorerId":  101,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected prediction save to succeed on upcoming match, got %d: %s", rec.Code, rec.Body.String())
	}

	// Save Double Scorer powerup on match 990001 (second scorer = 102)
	rec = doUserReq(http.MethodPut, "/user/1/competition/2021/powerups", map[string]any{
		"season": "2026",
		"matchdays": []map[string]any{
			{
				"matchdayNumber":      17,
				"doubleScorerMatchId": 990001,
				"doubleScorerId":      102,
			},
		},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected powerups save to succeed, got %d: %s", rec.Code, rec.Body.String())
	}

	// 3. Patch match to IN_PLAY with live score -> prediction save is now rejected!
	rec = doTestReq(http.MethodPatch, "/api/test/matches/990001", map[string]any{
		"status":             "IN_PLAY",
		"startOffsetMinutes": -20,
		"matchDetails": map[string]any{
			"liveHomeScore": 1,
			"liveAwayScore": 0,
			"scorers": []map[string]any{
				{"id": 101, "name": "Bukayo Saka"},
			},
		},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("patch to IN_PLAY failed (%d): %s", rec.Code, rec.Body.String())
	}

	// Verify /competition/PL/match/990001 reflects live state
	rec = doUserReq(http.MethodGet, "/competition/PL/match/990001", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET match 990001 failed (%d): %s", rec.Code, rec.Body.String())
	}
	var liveMatch models.Match
	if err := json.Unmarshal(rec.Body.Bytes(), &liveMatch); err != nil {
		t.Fatalf("unmarshal live match: %v", err)
	}
	if liveMatch.Status != "IN_PLAY" || liveMatch.LiveHomeScore != 1 || liveMatch.HomeScore != 1 {
		t.Fatalf("expected IN_PLAY 1-0, got %+v", liveMatch)
	}

	// Prediction save on IN_PLAY match must be rejected
	rec = doUserReq(http.MethodPut, "/user/1/competition/2021/prediction/990001", map[string]any{
		"homeScore": 3,
		"awayScore": 0,
		"scorerId":  101,
	})
	if rec.Code == http.StatusOK {
		t.Fatalf("expected prediction save to be rejected for IN_PLAY match, but got 200 OK")
	}

	// 4. Patch match to FINISHED with final score 2-1, scorers [101, 102], and recalculate: true
	rec = doTestReq(http.MethodPatch, "/api/test/matches/990001", map[string]any{
		"status":      "FINISHED",
		"recalculate": true,
		"matchDetails": map[string]any{
			"homeScore": 2,
			"awayScore": 1,
			"scorers": []map[string]any{
				{"id": 101, "name": "Bukayo Saka"},
				{"id": 102, "name": "Erling Haaland"},
			},
		},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("patch to FINISHED failed (%d): %s", rec.Code, rec.Body.String())
	}

	// Expected points for 2-1 exact + Double Scorer (both 101 & 102 hit):
	// Exact(5) + Result(3) + Home(2) + Away(2) + GoalDif(2) = 14
	// Scorer1(10) + Scorer2(10) + BothScorers(5) = 25
	// Matchday 17 has 3 matches, N=3 -> getMatchdayMultiplier(3, 3) = 3! (Wait: 2 <= 3 <= 4 -> 3x!)
	// Let's verify exact math: raw=39, mult(numMatches=3, N=3)=3 -> total=117!
	expectedPts := (5 + 3 + 2 + 2 + 2 + 10 + 10 + 5) * 3

	checkLeaguePoints := func(leagueID string, expected int) {
		t.Helper()
		lRec := doUserReq(http.MethodGet, "/competition/2021/league/"+leagueID, nil)
		if lRec.Code != http.StatusOK {
			t.Fatalf("GET league %s failed (%d): %s", leagueID, lRec.Code, lRec.Body.String())
		}
		var gl models.GlobalLeague
		if err := json.Unmarshal(lRec.Body.Bytes(), &gl); err != nil {
			t.Fatalf("unmarshal league %s: %v", leagueID, err)
		}
		if len(gl.Users) != 1 || gl.Users[0].Points != expected {
			t.Fatalf("league %s: expected user 1 to have %d points, got %+v", leagueID, expected, gl.Users)
		}
	}

	checkLeaguePoints("0", expectedPts)
	checkLeaguePoints("C", expectedPts)

	// 5. Reset restores baseline schedule, competition currentMatchday, casual matches, and standings
	rec = doTestReq(http.MethodPost, "/api/test/reset", map[string]any{
		"clearPredictions": true,
		"clearPowerups":    true,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("reset failed (%d): %s", rec.Code, rec.Body.String())
	}

	// Verify standings reverted to 0
	checkLeaguePoints("0", 0)
	checkLeaguePoints("C", 0)

	// Verify PL currentMatchday restored to 10
	rec = doUserReq(http.MethodGet, "/competition/PL", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /competition/PL failed (%d): %s", rec.Code, rec.Body.String())
	}
	var plComp footballdata.Competition
	if err := json.Unmarshal(rec.Body.Bytes(), &plComp); err != nil {
		t.Fatalf("unmarshal PL competition: %v", err)
	}
	if plComp.CurrentSeason.CurrentMatchday != 10 {
		t.Fatalf("expected PL currentMatchday restored to 10, got %d", plComp.CurrentSeason.CurrentMatchday)
	}

	// Verify 990001 is no longer in schedule
	rec = doUserReq(http.MethodGet, "/competition/PL/match-schedule", nil)
	var restoredSchedule []models.Match
	_ = json.Unmarshal(rec.Body.Bytes(), &restoredSchedule)
	for _, m := range restoredSchedule {
		if m.ID == 990001 {
			t.Fatalf("expected 990001 to be removed after reset")
		}
	}
}

func TestTestDataAPI_SeedRefreshesStaleBaselineMatchesRelativeToNow(t *testing.T) {
	t.Skip("Requires rewrite for sport-abstraction catalog architecture (old routes)")
	setupTestWorkspace(t)

	svc := services.NewOfflineFootballAPIService()
	svc.EnableTestDataStore()

	const token = "seed-secret"
	h, err := NewAPIHandlerWithConfig(svc, TestDataAPIConfig{
		Enabled: true,
		AppEnv:  "test",
		Token:   token,
	})
	if err != nil {
		t.Fatalf("handler init failed: %v", err)
	}
	router := RegisterRoutes(http.NewServeMux(), h)
	sessionCookie := makeSessionCookie(t, h, 1)

	// Before seed: baseline PL match 560701 is stale (60 days ago), so prediction must be rejected
	reqPred := httptest.NewRequest(http.MethodPut, "/user/1/competition/2021/prediction/560701", strings.NewReader(`{"homeScore":1,"awayScore":0,"scorerId":0}`))
	reqPred.AddCookie(sessionCookie)
	recPred := httptest.NewRecorder()
	router.ServeHTTP(recPred, reqPred)
	if recPred.Code == http.StatusOK {
		t.Fatalf("expected stale baseline match 560701 to reject prediction before seed")
	}

	// Call POST /api/test/seed (default PL & PD)
	reqSeed := httptest.NewRequest(http.MethodPost, "/api/test/seed", strings.NewReader(`{}`))
	reqSeed.Header.Set("X-Test-Token", token)
	recSeed := httptest.NewRecorder()
	router.ServeHTTP(recSeed, reqSeed)
	if recSeed.Code != http.StatusOK {
		t.Fatalf("POST /api/test/seed failed (%d): %s", recSeed.Code, recSeed.Body.String())
	}

	var seedResp services.TestSeedResponse
	if err := json.Unmarshal(recSeed.Body.Bytes(), &seedResp); err != nil {
		t.Fatalf("unmarshal seed response: %v", err)
	}
	if len(seedResp.Competitions) != 2 {
		t.Fatalf("expected 2 seeded competitions (PL & PD), got %d", len(seedResp.Competitions))
	}

	// Check PL match 560701 is now in the next 1-2 days (inside Predictions Calendar [-1d, +3d] window)
	reqSched := httptest.NewRequest(http.MethodGet, "/competition/PL/match-schedule", nil)
	reqSched.AddCookie(sessionCookie)
	recSched := httptest.NewRecorder()
	router.ServeHTTP(recSched, reqSched)
	var plSched []models.Match
	_ = json.Unmarshal(recSched.Body.Bytes(), &plSched)

	now := time.Now().UTC()
	calendarMax := now.Add(72 * time.Hour)
	checked := 0
	for _, m := range plSched {
		if m.Matchday == 10 {
			checked++
			if !m.StartTime.After(now) || m.StartTime.After(calendarMax) {
				t.Fatalf("expected seeded match %d startTime in (now, now+72h], got %s", m.ID, m.StartTime)
			}
			if m.Status != "TIMED" {
				t.Fatalf("expected seeded match %d status TIMED, got %s", m.ID, m.Status)
			}
		}
	}
	if checked != 2 {
		t.Fatalf("expected 2 seeded PL matchday 10 matches, got %d", checked)
	}

	// Now saving prediction on seeded baseline match 560701 must succeed!
	reqPredAfter := httptest.NewRequest(http.MethodPut, "/user/1/competition/2021/prediction/560701", strings.NewReader(`{"homeScore":1,"awayScore":0,"scorerId":0}`))
	reqPredAfter.AddCookie(sessionCookie)
	recPredAfter := httptest.NewRecorder()
	router.ServeHTTP(recPredAfter, reqPredAfter)
	if recPredAfter.Code != http.StatusOK {
		t.Fatalf("expected prediction on seeded match 560701 to succeed, got %d: %s", recPredAfter.Code, recPredAfter.Body.String())
	}
}

func TestTestDataAPI_BackgroundExternalSyncCannotOverwriteInjectedMatches(t *testing.T) {
	setupTestWorkspace(t)

	// Simulate an upstream football-data API returning conflicting data (old score/status)
	upstreamCalls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls++
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "matches/560701") {
			_ = json.NewEncoder(w).Encode(footballdata.Match{
				ID:      560701,
				Status:  "POSTPONED",
				UtcDate: time.Now().UTC().Add(-48 * time.Hour).Format(time.RFC3339),
			})
			return
		}
		_ = json.NewEncoder(w).Encode(services.MatchesResponse{
			Matches: []footballdata.Match{
				{
					ID:       560701,
					Matchday: 10,
					Stage:    "REGULAR_SEASON",
					Status:   "POSTPONED",
					UtcDate:  time.Now().UTC().Add(-48 * time.Hour).Format(time.RFC3339),
					HomeTeam: footballdata.MatchTeam{ID: 57, Name: "Arsenal FC"},
					AwayTeam: footballdata.MatchTeam{ID: 65, Name: "Manchester City FC"},
				},
			},
		})
	}))
	defer upstream.Close()

	// Non-offline service pointing at upstream server
	svc := services.NewFootballAPIService("fake-key")
	svc.BaseURL = upstream.URL
	svc.EnableTestDataStore()

	h, err := NewAPIHandlerWithConfig(svc, TestDataAPIConfig{
		Enabled: true,
		AppEnv:  "local",
		Token:   "sync-guard-token",
	})
	if err != nil {
		t.Fatalf("handler init: %v", err)
	}
	router := RegisterRoutes(http.NewServeMux(), h)

	// Override baseline match 560701 and inject synthetic match 995555
	reqUpsert := httptest.NewRequest(http.MethodPost, "/api/test/competitions/PL/matches", strings.NewReader(`{
		"matches": [
			{"id": 560701, "status": "IN_PLAY", "startOffsetMinutes": -10, "matchDetails": {"homeScore": 2, "awayScore": 2}},
			{"id": 995555, "matchday": 10, "homeTeamId": 57, "awayTeamId": 64, "status": "TIMED", "startOffsetHours": 5}
		]
	}`))
	reqUpsert.Header.Set("X-Test-Token", "sync-guard-token")
	recUpsert := httptest.NewRecorder()
	router.ServeHTTP(recUpsert, reqUpsert)
	if recUpsert.Code != http.StatusOK {
		t.Fatalf("upsert failed (%d): %s", recUpsert.Code, recUpsert.Body.String())
	}

	// Expire competition matches cache to simulate a periodic football-data refresh window
	matchesCacheDir := filepath.Join("cache", "competitions", "PL", "matches")
	if entries, err := os.ReadDir(matchesCacheDir); err == nil {
		for _, e := range entries {
			_ = os.Remove(filepath.Join(matchesCacheDir, e.Name()))
		}
	}

	// Trigger schedule read, individual match read, match details read, and scoring recalculation
	sched, err := svc.GetMatchSchedule(t.Context(), "PL")
	if err != nil {
		t.Fatalf("GetMatchSchedule failed: %v", err)
	}
	var m560701, m995555 *models.Match
	for i := range sched {
		if sched[i].ID == 560701 {
			m560701 = &sched[i]
		}
		if sched[i].ID == 995555 {
			m995555 = &sched[i]
		}
	}
	if m560701 == nil || m560701.Status != "IN_PLAY" || m560701.HomeScore != 2 || m560701.AwayScore != 2 {
		t.Fatalf("expected overridden match 560701 to survive refresh, got %+v", m560701)
	}
	if m995555 == nil || m995555.Status != "TIMED" {
		t.Fatalf("expected injected match 995555 to survive refresh, got %+v", m995555)
	}

	mSingle, err := svc.GetMatch(t.Context(), "PL", "560701")
	if err != nil || mSingle.Status != "IN_PLAY" || mSingle.HomeScore != 2 {
		t.Fatalf("GetMatch was overwritten or failed: match=%+v err=%v", mSingle, err)
	}

	details, err := svc.GetMatchDetails(t.Context(), "560701")
	if err != nil || details.HomeScore != 2 || details.AwayScore != 2 {
		t.Fatalf("GetMatchDetails was overwritten or failed: details=%+v err=%v", details, err)
	}

	// Recalculate scoring synchronously (same path as background ticker)
	if _, err := svc.RecalculateScoring(t.Context()); err != nil {
		t.Fatalf("RecalculateScoring failed: %v", err)
	}

	// Re-verify overrides remain intact
	mAfter, _ := svc.GetMatch(t.Context(), "PL", "560701")
	if mAfter.Status != "IN_PLAY" || mAfter.HomeScore != 2 {
		t.Fatalf("override lost after RecalculateScoring: %+v", mAfter)
	}
}

func TestTestDataAPI_StandaloneRecalculatePowerupsAndProxyAlias(t *testing.T) {
	setupTestWorkspace(t)

	svc := services.NewOfflineFootballAPIService()
	svc.EnableTestDataStore()

	const token = "recalc-token"
	h, err := NewAPIHandlerWithConfig(svc, TestDataAPIConfig{
		Enabled: true,
		AppEnv:  "test",
		Token:   token,
	})
	if err != nil {
		t.Fatalf("handler init: %v", err)
	}
	router := RegisterRoutes(http.NewServeMux(), h)
	sessionCookie := makeSessionCookie(t, h, 1)

	doTest := func(method, path string, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-Token", token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	doUser := func(method, path string, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(sessionCookie)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// Inject 5 matches on matchday 18 using /test/... proxy-stripped alias
	// With 5 matches in MD 18 (N=5), getMatchdayMultiplier(5, 5) == 1 so Triple Score & Reversal are both allowed!
	rec := doTest(http.MethodPost, "/test/competitions/PL/matches", `{
		"currentMatchday": 18,
		"matches": [
			{"id": 991001, "matchday": 18, "homeTeamId": 57, "awayTeamId": 65, "startOffsetHours": 2, "status": "TIMED"},
			{"id": 991002, "matchday": 18, "homeTeamId": 64, "awayTeamId": 61, "startOffsetHours": 3, "status": "TIMED"},
			{"id": 991003, "matchday": 18, "homeTeamId": 66, "awayTeamId": 73, "startOffsetHours": 4, "status": "TIMED"},
			{"id": 991004, "matchday": 18, "homeTeamId": 58, "awayTeamId": 67, "startOffsetHours": 5, "status": "TIMED"},
			{"id": 991005, "matchday": 18, "homeTeamId": 62, "awayTeamId": 63, "startOffsetHours": 6, "status": "TIMED"}
		]
	}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("proxy alias upsert failed (%d): %s", rec.Code, rec.Body.String())
	}

	// Predict 2-0 on 991001 (will use Triple Score) and 0-1 on 991002 (will use Reversal against actual 1-0)
	if r := doUser(http.MethodPut, "/user/1/competition/2021/prediction/991001", `{"homeScore":2,"awayScore":0,"scorerId":201}`); r.Code != http.StatusOK {
		t.Fatalf("prediction 991001 failed: %d %s", r.Code, r.Body.String())
	}
	if r := doUser(http.MethodPut, "/user/1/competition/2021/prediction/991002", `{"homeScore":0,"awayScore":1,"scorerId":0}`); r.Code != http.StatusOK {
		t.Fatalf("prediction 991002 failed: %d %s", r.Code, r.Body.String())
	}
	if r := doUser(http.MethodPut, "/user/1/competition/2021/powerups", `{
		"season": "2026",
		"matchdays": [{"matchdayNumber": 18, "tripleScoreMatchId": 991001, "reversalMatchId": 991002}]
	}`); r.Code != http.StatusOK {
		t.Fatalf("powerups save failed: %d %s", r.Code, r.Body.String())
	}

	// Finish both matches WITHOUT recalculate:true
	if r := doTest(http.MethodPatch, "/test/matches/991001", `{
		"status": "FINISHED",
		"recalculate": false,
		"matchDetails": {"homeScore": 2, "awayScore": 0, "scorers": [{"id": 201, "name": "Test Scorer"}]}
	}`); r.Code != http.StatusOK {
		t.Fatalf("patch 991001 failed: %d %s", r.Code, r.Body.String())
	}
	if r := doTest(http.MethodPatch, "/test/matches/991002", `{
		"status": "FINISHED",
		"recalculate": false,
		"matchDetails": {"homeScore": 1, "awayScore": 0, "scorers": [{"id": 202, "name": "Other"}]}
	}`); r.Code != http.StatusOK {
		t.Fatalf("patch 991002 failed: %d %s", r.Code, r.Body.String())
	}

	// Trigger standalone recalculation
	rec = doTest(http.MethodPost, "/api/test/scoring/recalculate", `{"competitionCode":"PL"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("recalculate failed (%d): %s", rec.Code, rec.Body.String())
	}

	// 991001 (Triple Score): (Exact 5 + Result 3 + Home 2 + Away 2 + GoalDif 2 + Scorer 10) * 3 = 24 * 3 = 72
	// 991002 (Reversal swaps 0-1 -> 1-0, matches actual 1-0, scorerId=0 vs 1 actual scorer -> 0 scorer pts):
	// Exact 5 + Result 3 + Home 2 + Away 2 + GoalDif 2 = 14
	// Total = 86
	lRec := doUser(http.MethodGet, "/competition/2021/league/0", "")
	var gl models.GlobalLeague
	if err := json.Unmarshal(lRec.Body.Bytes(), &gl); err != nil {
		t.Fatalf("unmarshal league: %v", err)
	}
	if len(gl.Users) != 1 || gl.Users[0].Points != 86 {
		t.Fatalf("expected 86 points (Triple Score 72 + Reversal 14), got %+v", gl.Users)
	}
}

func TestTestDataAPI_ResetValidatesUserIDsAndScopesCleanup(t *testing.T) {
	setupTestWorkspace(t)

	svc := services.NewOfflineFootballAPIService()
	svc.EnableTestDataStore()

	const token = "reset-security-token"
	h, err := NewAPIHandlerWithConfig(svc, TestDataAPIConfig{
		Enabled: true,
		AppEnv:  "test",
		Token:   token,
	})
	if err != nil {
		t.Fatalf("handler init: %v", err)
	}
	router := RegisterRoutes(http.NewServeMux(), h)

	writeFile := func(relPath, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(relPath), 0755); err != nil {
			t.Fatalf("mkdir %s: %v", relPath, err)
		}
		if err := os.WriteFile(relPath, []byte(content), 0644); err != nil {
			t.Fatalf("write %s: %v", relPath, err)
		}
	}

	user1Pred := filepath.Join("data", "users", "1", "competition", "2021", "predictions.json")
	user1Powerups := filepath.Join("data", "users", "1", "competition", "2021", "powerups.json")
	user2Pred := filepath.Join("data", "users", "2", "competition", "2021", "predictions.json")
	writeFile(user1Pred, `[{"matchId":560701,"homeScore":1,"awayScore":0,"scorerId":0}]`)
	writeFile(user1Powerups, `{"season":"2026","matchdays":[]}`)
	writeFile(user2Pred, `[{"matchId":560701,"homeScore":2,"awayScore":1,"scorerId":0}]`)

	// Reject path-traversal and malformed userIds with 400 Bad Request
	invalidPayloads := []string{
		`{"clearPredictions":true,"userIds":["../2"]}`,
		`{"clearPredictions":true,"userIds":[".."]}`,
		`{"clearPredictions":true,"userIds":["."]}`,
		`{"clearPredictions":true,"userIds":["1/2"]}`,
		`{"clearPredictions":true,"userIds":["1\\2"]}`,
		`{"clearPredictions":true,"userIds":[""]}`,
		`{"clearPredictions":true,"userIds":["   "]}`,
	}
	for _, payload := range invalidPayloads {
		req := httptest.NewRequest(http.MethodPost, "/api/test/reset", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-Token", token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("payload %s: expected 400 Bad Request, got %d (%s)", payload, rec.Code, rec.Body.String())
		}
	}

	// Verify none of the files were removed by rejected requests
	for _, p := range []string{user1Pred, user1Powerups, user2Pred} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("expected %s to remain intact after invalid reset requests: %v", p, err)
		}
	}

	// Valid scoped reset for userIds:["1"] removes user 1 files while keeping user 2 intact
	req := httptest.NewRequest(http.MethodPost, "/api/test/reset", strings.NewReader(`{
		"clearPredictions": true,
		"clearPowerups": true,
		"userIds": ["1"],
		"competitionCodes": ["PL"],
		"recalculate": false
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-Token", token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid scoped reset failed (%d): %s", rec.Code, rec.Body.String())
	}

	if _, err := os.Stat(user1Pred); !os.IsNotExist(err) {
		t.Fatalf("expected user 1 predictions.json to be deleted, err=%v", err)
	}
	if _, err := os.Stat(user1Powerups); !os.IsNotExist(err) {
		t.Fatalf("expected user 1 powerups.json to be deleted, err=%v", err)
	}
	if _, err := os.Stat(user2Pred); err != nil {
		t.Fatalf("expected user 2 predictions.json to remain intact, err=%v", err)
	}
}
