package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"predictball_api/models"
	"predictball_api/models/basketball"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const espnBaseURL = "https://site.api.espn.com/apis/site/v2/sports/basketball"

// ErrMatchNotFound is returned when a match id cannot be resolved against the
// cumulative schedule. Handlers map it to HTTP 404 instead of serving a
// synthetic placeholder match that does not exist upstream.
var ErrMatchNotFound = errors.New("match not found")

// BasketballLeague is a basketball competition served by the ESPN adapter.
// Leagues are registered through the unified competition catalog
// (data/competitions.json) via the admin panel, not in code.
type BasketballLeague struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Sport string `json:"sport"`
}

func basketballLeagueFor(code string) *BasketballLeague {
	entry := catalogEntryFor(code)
	if entry == nil || entry.Sport != models.SportBasketball {
		return nil
	}
	return &BasketballLeague{ID: entry.ID, Name: entry.Name, Sport: entry.Source.Slug}
}

// AddBasketballCompetition registers a basketball competition in the unified
// catalog and creates its global league file. Name and slug default to the
// competition ID (slug lower-cased) when empty.
func (s *PredictballAPIService) AddBasketballCompetition(ctx context.Context, compID, name, espnSlug string) error {
	if err := ValidateCompetitionID(compID); err != nil {
		return err
	}
	if strings.TrimSpace(name) == "" {
		name = compID
	}
	if strings.TrimSpace(espnSlug) == "" {
		espnSlug = strings.ToLower(compID)
	}

	entry := models.CompetitionEntry{
		ID:     compID,
		Name:   name,
		Sport:  models.SportBasketball,
		Source: models.CompetitionSource{Type: "espn", Slug: espnSlug},
	}
	if err := upsertCompetitionCatalog(entry); err != nil {
		return fmt.Errorf("failed to write competition catalog: %w", err)
	}

	s.ensureBasketballLeagueData(compID)
	return nil
}


func basketballET() *time.Location {
	if loc, err := time.LoadLocation("America/New_York"); err == nil {
		return loc
	}
	return time.UTC
}

// gameDayKey returns the US Eastern calendar date for an event start time.
// Grouping by ET date keeps midnight-spanning games (e.g. 23:00 CET and
// 01:30 CET next morning) on the same game day.
func gameDayKey(startTime time.Time) string {
	return startTime.In(basketballET()).Format("2006-01-02")
}

type espnScoreboardResponse struct {
	Scoreboard basketball.Scoreboard `json:"scoreboard"`
	Events     []basketball.Event    `json:"events"`
}

func (s *PredictballAPIService) fetchESPNScoreboard(ctx context.Context, league *BasketballLeague, from, to time.Time) (*basketball.Scoreboard, error) {
	loc := basketballET()
	fromDay := from.In(loc)
	fromDay = time.Date(fromDay.Year(), fromDay.Month(), fromDay.Day(), 0, 0, 0, 0, loc)
	toDay := to.In(loc)
	toDay = time.Date(toDay.Year(), toDay.Month(), toDay.Day(), 0, 0, 0, 0, loc)
	fromKey := fromDay.Format("20060102")
	toKey := toDay.Format("20060102")

	h := fnv.New32a()
	h.Write([]byte(league.Sport + "/" + fromKey + "-" + toKey))
	cacheBaseName := filepath.Join("cache", "basketball", fmt.Sprintf("%s_%x", league.ID, h.Sum32()))

	var apiData basketball.Scoreboard
	if readCache(s, cacheBaseName, &apiData) {
		GlobalStatsTracker.RecordAPICacheHit("espn/" + league.Sport + "/scoreboard (" + fromKey + "-" + toKey + ")")
		return &apiData, nil
	}
	GlobalStatsTracker.RecordAPICacheMiss("espn/" + league.Sport + "/scoreboard (" + fromKey + "-" + toKey + ")")

	// ESPN's scoreboard endpoint rejects dates=A-B ranges with HTTP 400,
	// so the window is fetched one day at a time and merged.
	var mu sync.Mutex
	var wg sync.WaitGroup
	var fetchErr error
	events := make([]basketball.Event, 0)

	for d := fromDay; !d.After(toDay); d = d.AddDate(0, 0, 1) {
		day := d.Format("20060102")
		wg.Add(1)
		go func(day string) {
			defer wg.Done()
			dayEvents, err := s.fetchESPNDayScoreboard(ctx, league, day)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if fetchErr == nil {
					fetchErr = err
				}
				return
			}
			events = append(events, dayEvents...)
		}(day)
	}
	wg.Wait()

	if fetchErr != nil {
		if readCacheAny(s, cacheBaseName, &apiData) {
			return &apiData, nil
		}
		return nil, fetchErr
	}

	apiData = basketball.Scoreboard{Events: events}

	// Live games need fresher data than settled days.
	ttl := 30 * time.Minute
	for _, e := range apiData.Events {
		if e.Status.Type.State == "in" {
			ttl = 2 * time.Minute
			break
		}
	}
	writeCache(s, cacheBaseName, apiData, ttl)

	return &apiData, nil
}

func (s *PredictballAPIService) fetchESPNDayScoreboard(ctx context.Context, league *BasketballLeague, day string) ([]basketball.Event, error) {
	reqURL := fmt.Sprintf("%s/%s/scoreboard?dates=%s", espnBaseURL, league.Sport, day)
	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "PredictBall/1.0")

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("espn api responded with status: %d for date %s", resp.StatusCode, day)
	}

	var data basketball.Scoreboard
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	return data.Events, nil
}

// parseESPNTime parses ESPN event dates. ESPN sometimes omits seconds
// ("2026-12-12T22:00Z"), which strict RFC3339 rejects.
func parseESPNTime(s string) (time.Time, bool) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	if t, err := time.Parse("2006-01-02T15:04Z07:00", s); err == nil {
		return t, true
	}
	return time.Time{}, false
}

func espnEventToMatch(e basketball.Event) (models.Match, bool) {
	startTime, ok := parseESPNTime(e.Date)
	if !ok {
		return models.Match{}, false
	}

	match := models.Match{
		Sport:     models.SportBasketball,
		StartTime: startTime,
		Matchday:  startTime.In(basketballET()).Day(), // Use day of month as matchday
		Stage:     "REGULAR_SEASON",
	}
	idNum, err := strconv.Atoi(e.ID)
	if err != nil {
		return models.Match{}, false
	}
	match.ID = idNum

	switch e.Status.Type.State {
	case "in":
		match.Status = models.StatusLive
	case "post":
		match.Status = models.StatusFinished
	default:
		match.Status = models.StatusScheduled
	}

	for _, comp := range e.Competitions {
		for _, c := range comp.Competitors {
			teamID, _ := strconv.Atoi(c.Team.ID)
			score, _ := strconv.Atoi(c.Score)
			if c.HomeAway == "home" {
				match.HomeTeamID = teamID
				match.HomeTeamLogo = c.Team.Logo
				match.MatchDetails.HomeScore = score
				match.MatchDetails.LiveHomeScore = score
			} else if c.HomeAway == "away" {
				match.AwayTeamID = teamID
				match.AwayTeamLogo = c.Team.Logo
				match.MatchDetails.AwayScore = score
				match.MatchDetails.LiveAwayScore = score
			}
		}
	}

	if match.HomeTeamID == 0 || match.AwayTeamID == 0 {
		return models.Match{}, false
	}
	return match, true
}

func espnTeamFromEvent(e basketball.Event, home bool) (BasketballTeamDTO, bool) {
	for _, comp := range e.Competitions {
		for _, c := range comp.Competitors {
			isHome := c.HomeAway == "home"
			if isHome != home {
				continue
			}
			teamID, _ := strconv.Atoi(c.Team.ID)
			if teamID == 0 {
				return BasketballTeamDTO{}, false
			}
			return BasketballTeamDTO{
				ID:          teamID,
				Name:        c.Team.DisplayName,
				ShortName:   c.Team.ShortDisplayName,
				Abbreviation: c.Team.Abbreviation,
				Logo:        c.Team.Logo,
			}, true
		}
	}
	return BasketballTeamDTO{}, false
}

// getBasketballSchedule maintains a cumulative schedule cache for a basketball
// league. Each refresh fetches a rolling window (past week to next week) and
// merges it into the cache, so finished games from earlier game days keep their
// results for points calculation while upcoming games stay predictable.
func (s *PredictballAPIService) getBasketballSchedule(ctx context.Context, league *BasketballLeague) ([]models.Match, error) {
	schedule, _, err := s.getBasketballScheduleWithTeams(ctx, league)
	return schedule, err
}

// getBasketballScheduleWithTeams is getBasketballSchedule plus team metadata
// (names, logos) extracted from the same scoreboard window. Callers that need
// display data use this instead of fetching a second window, since the schedule
// window is a superset of any recent window they would request.
func (s *PredictballAPIService) getBasketballScheduleWithTeams(ctx context.Context, league *BasketballLeague) ([]models.Match, map[int]BasketballTeamDTO, error) {
	now := time.Now()
	scoreboard, fetchErr := s.fetchESPNScoreboard(ctx, league, now.AddDate(0, 0, -7), now.AddDate(0, 0, 7))

	cacheBaseName := filepath.Join("cache", "schedules", league.ID+"_basketball")
	var existingSchedule []models.Match
	cacheExists := readCacheAny(s, cacheBaseName, &existingSchedule)

	existingMap := make(map[int]models.Match)
	if cacheExists {
		for _, m := range existingSchedule {
			existingMap[m.ID] = m
		}
	}

	if fetchErr != nil {
		if cacheExists {
			return existingSchedule, nil, nil
		}
		return nil, nil, fetchErr
	}

	teamInfo := make(map[int]BasketballTeamDTO)
	for _, e := range scoreboard.Events {
		m, ok := espnEventToMatch(e)
		if !ok {
			continue
		}
		existingMap[m.ID] = m
		if home, ok := espnTeamFromEvent(e, true); ok {
			teamInfo[home.ID] = home
		}
		if away, ok := espnTeamFromEvent(e, false); ok {
			teamInfo[away.ID] = away
		}
	}

	updatedSchedule := make([]models.Match, 0, len(existingMap))
	for _, m := range existingMap {
		updatedSchedule = append(updatedSchedule, m)
	}
	sort.Slice(updatedSchedule, func(i, j int) bool {
		if updatedSchedule[i].StartTime.Equal(updatedSchedule[j].StartTime) {
			return updatedSchedule[i].ID < updatedSchedule[j].ID
		}
		return updatedSchedule[i].StartTime.Before(updatedSchedule[j].StartTime)
	})

	// 1 year TTL: this file acts as a persistent layer across ESPN fetch windows.
	writeCache(s, cacheBaseName, updatedSchedule, 24*time.Hour*365)

	s.ensureBasketballLeagueData(league.ID)

	return updatedSchedule, teamInfo, nil
}

// ensureBasketballLeagueData creates the global league file for a basketball
// competition so the points updater and join flows work out of the box.
func (s *PredictballAPIService) ensureBasketballLeagueData(compID string) {
	// compID becomes a filesystem path segment; refuse anything that is not a
	// plain id (defense in depth — registration validates ids as well).
	if !competitionIDPattern.MatchString(compID) {
		log.Printf("ensureBasketballLeagueData: ignoring unsafe competition id %q", compID)
		return
	}

	leagueFile := filepath.Join("data", "competitions", compID, "leagues", "0.json")
	if _, err := os.Stat(leagueFile); err == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := os.Stat(leagueFile); err == nil {
		return
	}

	os.MkdirAll(filepath.Dir(leagueFile), 0755)
	globalLeague := models.GlobalLeague{
		PredictionLeague: models.PredictionLeague{
			ID:    0,
			Name:  "Global League",
			Public: true,
		},
		Users: []models.LeagueUser{},
	}
	if b, err := json.MarshalIndent(globalLeague, "", "  "); err == nil {
		_ = os.WriteFile(leagueFile, b, 0644)
	}
}

type BasketballTeamDTO struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	ShortName    string `json:"shortName"`
	Abbreviation string `json:"abbreviation"`
	Logo         string `json:"logo"`
}

type BasketballGameDTO struct {
	ID        int               `json:"id"`
	GameDay   string            `json:"gameDay"`
	StartTime time.Time         `json:"startTime"`
	Status    models.MatchStatus `json:"status"`
	HomeTeam  BasketballTeamDTO `json:"homeTeam"`
	AwayTeam  BasketballTeamDTO `json:"awayTeam"`
	HomeScore int               `json:"homeScore"`
	AwayScore int               `json:"awayScore"`
}

type BasketballGameDayDTO struct {
	GameDay string              `json:"gameDay"`
	Games   []BasketballGameDTO `json:"games"`
}

type BasketballGamesResponse struct {
	CompetitionID string                 `json:"competitionId"`
	GameDays      []BasketballGameDayDTO `json:"gameDays"`
}

// GetBasketballGames returns games grouped by US Eastern game day.
// Default window: yesterday through 3 days ahead (ET), so results from the
// previous evening's game day and upcoming picks are both visible.
func (s *PredictballAPIService) GetBasketballGames(ctx context.Context, compID string) (*BasketballGamesResponse, error) {
	league := basketballLeagueFor(compID)
	if league == nil {
		return nil, fmt.Errorf("basketball competition not found: %s", compID)
	}

	// Team metadata (names, logos) is extracted from the same scoreboard
	// window the schedule was built from — no second ESPN fetch needed.
	schedule, teamInfo, err := s.getBasketballScheduleWithTeams(ctx, league)
	if err != nil {
		return nil, err
	}

	et := basketballET()
	fromDay := time.Now().In(et).AddDate(0, 0, -1)
	toDay := time.Now().In(et).AddDate(0, 0, 3)

	daysMap := make(map[string][]BasketballGameDTO)
	for _, m := range schedule {
		day := gameDayKey(m.StartTime)
		dayTime, err := time.ParseInLocation("2006-01-02", day, et)
		if err != nil {
			continue
		}
		if dayTime.Before(fromDay) || dayTime.After(toDay) {
			continue
		}
		home, okHome := teamInfo[m.HomeTeamID]
		if !okHome {
			home = BasketballTeamDTO{ID: m.HomeTeamID, Name: fmt.Sprintf("Team %d", m.HomeTeamID)}
		}
		away, okAway := teamInfo[m.AwayTeamID]
		if !okAway {
			away = BasketballTeamDTO{ID: m.AwayTeamID, Name: fmt.Sprintf("Team %d", m.AwayTeamID)}
		}
		daysMap[day] = append(daysMap[day], BasketballGameDTO{
			ID:        m.ID,
			GameDay:   day,
			StartTime: m.StartTime,
			Status:    m.Status,
			HomeTeam:  home,
			AwayTeam:  away,
			HomeScore: m.MatchDetails.HomeScore,
			AwayScore: m.MatchDetails.AwayScore,
		})
	}

	resp := BasketballGamesResponse{
		CompetitionID: league.ID,
		GameDays:      []BasketballGameDayDTO{},
	}
	for day, games := range daysMap {
		sort.Slice(games, func(i, j int) bool {
			return games[i].StartTime.Before(games[j].StartTime)
		})
		resp.GameDays = append(resp.GameDays, BasketballGameDayDTO{GameDay: day, Games: games})
	}
	sort.Slice(resp.GameDays, func(i, j int) bool {
		return resp.GameDays[i].GameDay < resp.GameDays[j].GameDay
	})

	return &resp, nil
}

// getBasketballMatch looks a match up in the cumulative schedule cache.
// Basketball matches carry score/status data directly, so no enrichment
// (lineups/scorers) is available or needed. Ids that are not in the
// schedule return ErrMatchNotFound rather than a synthetic placeholder.
func (s *PredictballAPIService) getBasketballMatch(ctx context.Context, league *BasketballLeague, matchID string) (*models.Match, error) {
	idNum, err := strconv.Atoi(matchID)
	if err != nil {
		return nil, fmt.Errorf("invalid basketball match id: %s", matchID)
	}

	cacheBaseName := filepath.Join("cache", "schedules", league.ID+"_basketball")
	var schedule []models.Match
	if readCacheAny(s, cacheBaseName, &schedule) {
		for _, m := range schedule {
			if m.ID == idNum {
				match := m
				return &match, nil
			}
		}
	}

	schedule, schedErr := s.getBasketballSchedule(ctx, league)
	if schedErr != nil {
		return nil, schedErr
	}
	for _, m := range schedule {
		if m.ID == idNum {
			match := m
			return &match, nil
		}
	}

	return nil, fmt.Errorf("%w: basketball match %s is not in the schedule", ErrMatchNotFound, matchID)
}
