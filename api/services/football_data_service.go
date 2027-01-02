package services

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log"
	"net/url"
	"os"
	"path/filepath"
	footballdata "predictball_api/models/football-data"
	"time"
)

type FootballDataService struct {
	apiClient *PredictballAPIService
}

type MatchesResponse struct {
	Filters     any                      `json:"filters"`
	ResultSet   any                      `json:"resultSet"`
	Competition footballdata.Competition `json:"competition"`
	Matches     []footballdata.Match     `json:"matches"`
}

type CompetitionsResponse struct {
	Count        int                        `json:"count"`
	Competitions []footballdata.Competition `json:"competitions"`
}

func (s *FootballDataService) fetchCached(ctx context.Context, endpoint string, params map[string]string, target any, cacheDuration time.Duration) error {
	queryParams := url.Values{}
	for k, v := range params {
		queryParams.Set(k, v)
	}
	h := fnv.New32a()
	h.Write([]byte(queryParams.Encode()))
	cacheBaseName := filepath.Join("cache", endpoint, fmt.Sprintf("%x", h.Sum32()))

	displayEndpoint := "v4/" + endpoint
	if len(params) > 0 {
		displayEndpoint += " (" + queryParams.Encode() + ")"
	}

	if s.apiClient.OfflineMode {
		if readCacheAny(s.apiClient, cacheBaseName, target) {
			GlobalStatsTracker.RecordAPICacheHit(displayEndpoint)
			return nil
		}
		GlobalStatsTracker.RecordAPICacheMiss(displayEndpoint)
		return fmt.Errorf("cache miss for %s in offline mock mode", endpoint)
	}

	if readCache(s.apiClient, cacheBaseName, target) {
		GlobalStatsTracker.RecordAPICacheHit(displayEndpoint)
		return nil
	}

	GlobalStatsTracker.RecordAPICacheMiss(displayEndpoint)

	if err := s.apiClient.fetchAPI(ctx, endpoint, queryParams, target); err != nil {
		if readCacheAny(s.apiClient, cacheBaseName, target) {
			log.Printf("fetchAPI for %s failed (%v); using fallback cached data", endpoint, err)
			writeCache(s.apiClient, cacheBaseName, target, cacheDuration)
			return nil
		}
		return err
	}

	writeCache(s.apiClient, cacheBaseName, target, cacheDuration)

	return nil
}

func readAnyCacheFileInDir(s *PredictballAPIService, dir string, target any) bool {
	s.mu.RLock()
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	s.mu.RUnlock()
	if err != nil || len(files) == 0 {
		return false
	}

	var bestFile string
	var bestMod time.Time
	for _, f := range files {
		if info, err := os.Stat(f); err == nil && !info.IsDir() {
			if bestFile == "" || info.ModTime().After(bestMod) {
				bestMod = info.ModTime()
				bestFile = f
			}
		}
	}
	if bestFile == "" {
		return false
	}
	data, err := os.ReadFile(bestFile)
	if err != nil || len(data) == 0 {
		return false
	}
	return json.Unmarshal(data, target) == nil
}

func mockCompetitionsResponse() *CompetitionsResponse {
	now := time.Now().UTC()
	year := now.Format("2006")
	return &CompetitionsResponse{
		Count: 1,
		Competitions: []footballdata.Competition{
			{
				ID:   2021,
				Name: "Mock Competition",
				Code: "MOC",
				CurrentSeason: footballdata.Season{
					ID:              1,
					StartDate:       year + "-08-01",
					EndDate:         fmt.Sprintf("%d-05-31", now.Year()+1),
					CurrentMatchday: 1,
				},
			},
		},
	}
}

func mockMatchesResponse(compCode string) *MatchesResponse {
	now := time.Now().UTC()
	// Generate unique match IDs based on compCode hash so different
	// competitions don't collide in the test data store.
	h := fnv.New32a()
	h.Write([]byte(compCode))
	baseID := int(h.Sum32() % 100000) * 1000
	return &MatchesResponse{
		Competition: footballdata.Competition{
			ID:   2021,
			Name: "Mock Competition",
			Code: compCode,
		},
		Matches: []footballdata.Match{
			{
				ID:       baseID + 1,
				Matchday: 1,
				UtcDate:  now.Add(24 * time.Hour).Format(time.RFC3339),
				Status:   "SCHEDULED",
				HomeTeam: footballdata.MatchTeam{ID: 10, Name: "Mock Arsenal", ShortName: "Arsenal", Tla: "ARS"},
				AwayTeam: footballdata.MatchTeam{ID: 20, Name: "Mock Man City", ShortName: "Man City", Tla: "MCI"},
			},
			{
				ID:       baseID + 2,
				Matchday: 1,
				UtcDate:  now.Add(48 * time.Hour).Format(time.RFC3339),
				Status:   "SCHEDULED",
				HomeTeam: footballdata.MatchTeam{ID: 30, Name: "Mock Liverpool", ShortName: "Liverpool", Tla: "LIV"},
				AwayTeam: footballdata.MatchTeam{ID: 40, Name: "Mock Tottenham", ShortName: "Spurs", Tla: "TOT"},
			},
		},
	}
}

func (s *FootballDataService) GetMatches(ctx context.Context, compCode string, params map[string]string) (*MatchesResponse, error) {
	var apiData MatchesResponse
	endpoint := fmt.Sprintf("competitions/%s/matches", compCode)
	if err := s.fetchCached(ctx, endpoint, params, &apiData, 30*time.Minute); err != nil {
		if s.apiClient.OfflineMode {
			if readAnyCacheFileInDir(s.apiClient, filepath.Join("cache", endpoint), &apiData) {
				return &apiData, nil
			}
			return mockMatchesResponse(compCode), nil
		}
		return nil, err
	}
	return &apiData, nil
}

func (s *FootballDataService) GetCompetitions(ctx context.Context, params map[string]string) (*CompetitionsResponse, error) {
	var apiData CompetitionsResponse
	if err := s.fetchCached(ctx, "competitions", params, &apiData, 30*time.Minute); err != nil {
		if s.apiClient.OfflineMode {
			if !readAnyCacheFileInDir(s.apiClient, filepath.Join("cache", "competitions"), &apiData) {
				apiData = *mockCompetitionsResponse()
			}
		} else {
			return nil, err
		}
	}

	var filtered []footballdata.Competition
	for _, comp := range apiData.Competitions {
		dirPath := fmt.Sprintf("data/competitions/%d", comp.ID)
		if info, err := os.Stat(dirPath); err == nil && info.IsDir() {
			filtered = append(filtered, comp)
		}
	}
	apiData.Competitions = filtered
	apiData.Count = len(filtered)

	return &apiData, nil
}

func (s *FootballDataService) GetAllAvailableCompetitions(ctx context.Context) (*CompetitionsResponse, error) {
	var apiData CompetitionsResponse
	// Cache available competition options from v4/competitions with 1 month (30 days) expiration date
	if err := s.fetchCached(ctx, "competitions", nil, &apiData, 30*24*time.Hour); err != nil {
		if s.apiClient.OfflineMode {
			if readAnyCacheFileInDir(s.apiClient, filepath.Join("cache", "competitions"), &apiData) {
				return &apiData, nil
			}
			return mockCompetitionsResponse(), nil
		}
		return nil, err
	}
	return &apiData, nil
}

func (s *FootballDataService) GetCompetitionDetail(ctx context.Context, compCode string) (*footballdata.Competition, error) {
	var apiData footballdata.Competition
	endpoint := fmt.Sprintf("competitions/%s", compCode)
	if err := s.fetchCached(ctx, endpoint, nil, &apiData, 24*time.Hour); err != nil {
		if s.apiClient.OfflineMode {
			if comps, compErr := s.GetAllAvailableCompetitions(ctx); compErr == nil {
				for _, c := range comps.Competitions {
					if c.Code == compCode || fmt.Sprint(c.ID) == compCode {
						copyComp := c
						return &copyComp, nil
					}
				}
			}
			return NewTemplateService().GetCompetitionDetail(ctx, compCode)
		}
		return nil, err
	}
	return &apiData, nil
}

func (s *FootballDataService) GetTeamDetails(ctx context.Context, teamID int, params map[string]string) (*footballdata.Team, error) {
	var apiData footballdata.Team
	if err := s.fetchCached(ctx, fmt.Sprintf("teams/%d", teamID), params, &apiData, 7*24*time.Hour); err != nil {
		return &footballdata.Team{
			ID:          teamID,
			Name:        fmt.Sprintf("Team %d", teamID),
			ShortName:   fmt.Sprintf("Team %d", teamID),
			LastUpdated: time.Now().Format(time.RFC3339),
		}, nil
	}
	return &apiData, nil
}
