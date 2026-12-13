package services

import (
	"context"
	"predictball_api/models"
	footballdata "predictball_api/models/football-data"
	"time"
)

type TemplateService struct{}

func NewTemplateService() *TemplateService {
	return &TemplateService{}
}

func (s *TemplateService) GetMatchSchedule(ctx context.Context, compID string, season ...string) ([]models.Match, error) {
	return []models.Match{
		{
			ID:         1,
			Matchday:   1,
			HomeTeamID: 10,
			AwayTeamID: 20,
			StartTime:  time.Now().Add(24 * time.Hour),
			Status:     models.StatusScheduled,
			MatchDetails: models.MatchDetails{
				HomeScore: 0,
				AwayScore: 0,
				HomeLineup: models.TeamSquad{
					TeamID: 10,
					Players: []models.Player{
						{ID: 1, Name: "Bukayo Saka", Position: "Forward"},
						{ID: 2, Name: "Declan Rice", Position: "Midfielder"},
					},
				},
				AwayLineup: models.TeamSquad{
					TeamID: 20,
					Players: []models.Player{
						{ID: 3, Name: "Phil Foden", Position: "Midfielder"},
						{ID: 4, Name: "Erling Haaland", Position: "Forward"},
					},
				},
				Scorers: []models.Player{},
			},
		},
		{
			ID:         2,
			Matchday:   1,
			HomeTeamID: 30,
			AwayTeamID: 40,
			StartTime:  time.Now().Add(48 * time.Hour),
			Status:     models.StatusScheduled,
			MatchDetails: models.MatchDetails{
				HomeScore: 0,
				AwayScore: 0,
				HomeLineup: models.TeamSquad{
					TeamID: 30,
					Players: []models.Player{
						{ID: 5, Name: "Mohamed Salah", Position: "Forward"},
					},
				},
				AwayLineup: models.TeamSquad{
					TeamID: 40,
					Players: []models.Player{
						{ID: 6, Name: "Son Heung-min", Position: "Forward"},
					},
				},
				Scorers: []models.Player{},
			},
		},
	}, nil
}

func (s *TemplateService) GetMatch(ctx context.Context, compID string, matchID string) (*models.Match, error) {
	return &models.Match{
		ID:         1,
		Matchday:   1,
		HomeTeamID: 10,
		AwayTeamID: 20,
		StartTime:  time.Now().Add(24 * time.Hour),
		Status:     models.StatusScheduled,
		MatchDetails: models.MatchDetails{
			HomeScore: 0,
			AwayScore: 0,
		},
	}, nil
}

func (s *TemplateService) GetMatchDetails(ctx context.Context, matchID string) (*models.MatchDetails, error) {
	return &models.MatchDetails{
		HomeScore: 2,
		AwayScore: 1,
		HomeLineup: models.TeamSquad{
			TeamID: 10,
			Players: []models.Player{
				{ID: 1, Name: "Bukayo Saka", Position: "Forward"},
				{ID: 2, Name: "Declan Rice", Position: "Midfielder"},
			},
		},
		AwayLineup: models.TeamSquad{
			TeamID: 20,
			Players: []models.Player{
				{ID: 3, Name: "Phil Foden", Position: "Midfielder"},
				{ID: 4, Name: "Erling Haaland", Position: "Forward"},
			},
		},
		Scorers: []models.Player{
			{ID: 1, Name: "Bukayo Saka", Position: "Forward"},
			{ID: 3, Name: "Phil Foden", Position: "Midfielder"},
		},
	}, nil
}

func (s *TemplateService) GetUser(ctx context.Context, userID string) (*models.User, error) {
	return &models.User{ID: 1, Username: "football_fan", Password: "hashedpassword"}, nil
}

func (s *TemplateService) PutUser(ctx context.Context, user models.User) (*models.User, error) {
	if user.ID == 0 {
		user.ID = 123
	}
	return &user, nil
}

func (s *TemplateService) ChangePassword(ctx context.Context, userID string, oldPassword string, newPassword string) error {
	return nil
}

func (s *TemplateService) UpdateDisplayName(ctx context.Context, userID string, displayName string) error {
	return nil
}

func (s *TemplateService) DeleteUser(ctx context.Context, userID string, password string) error {
	return nil
}

func (s *TemplateService) AuthenticateUser(ctx context.Context, req models.User) (*models.User, error) {
	return &req, nil
}

func (s *TemplateService) GetUserLeagues(ctx context.Context, userID string) (*models.UserLeagues, error) {
	return &models.UserLeagues{
		UserID: 1,
		Competitions: []models.UserCompetitionLeagues{
			{CompetitionID: models.CompetitionIDRef("1"), LeagueIDs: []int{1}},
		},
	}, nil
}

func (s *TemplateService) GetCompetitions(ctx context.Context) ([]footballdata.Competition, error) {
	return []footballdata.Competition{
		{ID: 1, Name: "Mock Competition"},
	}, nil
}

func (s *TemplateService) GetCompetition(ctx context.Context, code string) (*footballdata.Competition, error) {
	return &footballdata.Competition{ID: 1, Code: code, Name: "Mock Competition"}, nil
}

func (s *TemplateService) JoinGlobalLeague(ctx context.Context, competitionID string, userID string) (*models.GlobalLeague, error) {
	return &models.GlobalLeague{}, nil
}

func (s *TemplateService) GetPredictionLeague(ctx context.Context, competitionID string, leagueID string, season ...string) (any, error) {
	return &models.PredictionLeague{ID: 1, Name: "Premier League Predictors", JoinCode: "PL2026"}, nil
}

func (s *TemplateService) GetCompetitionLeagues(ctx context.Context, competitionID string, userID string, season ...string) (any, error) {
	return map[string]any{
		"publicLeagues": []map[string]any{
			{"id": 1, "name": "Global League", "public": true, "participants": 100},
		},
		"yourLeagues": []map[string]any{
			{"id": 2, "name": "Friends League", "public": false, "participants": 5},
		},
	}, nil
}

func (s *TemplateService) JoinLeagueByCode(ctx context.Context, competitionID string, userID string, joinCode string) (any, error) {
	return map[string]any{"id": 2, "name": "Private League", "public": false, "participants": 2}, nil
}

func (s *TemplateService) PutPredictionLeague(ctx context.Context, competitionID string, userID string, league models.PredictionLeague) (*models.PredictionLeague, error) {
	if league.ID == 0 {
		league.ID = 123
		league.JoinCode = "RANDOM"
		league.Public = false
	}
	return &league, nil
}

func (s *TemplateService) GetPredictions(ctx context.Context, userID string, compID string, matchIDs []int) ([]models.Prediction, error) {
	return []models.Prediction{{ID: 1, UserID: 1, MatchID: 1, HomeScore: 1, AwayScore: 0, ScorerID: 1}}, nil
}

func (s *TemplateService) PutPrediction(ctx context.Context, userID string, compID string, prediction models.Prediction) (*models.Prediction, error) {
	if prediction.ID == 0 {
		prediction.ID = 123
	}
	return &prediction, nil
}

func (s *TemplateService) GetPowerups(ctx context.Context, userID string, compID string) (*models.PowerupsData, error) {
	return &models.PowerupsData{}, nil
}

func (s *TemplateService) PutPowerups(ctx context.Context, userID string, compID string, data models.PowerupsData) (*models.PowerupsData, error) {
	return &data, nil
}

func (s *TemplateService) GetScoringSystem(ctx context.Context) (*models.ScoringSystem, error) {
	return &models.ScoringSystem{ScoreDif: 1, ScoreExact: 3, ScoreHomeExact: 1, ScoreAwayExact: 1, Scorer: 2}, nil
}

func (s *TemplateService) GetScoringSystemForSport(ctx context.Context, sport string) (*models.ScoringSystem, error) {
	return s.GetScoringSystem(ctx)
}

func (s *TemplateService) GetTeam(ctx context.Context, teamID int) (*footballdata.Team, error) {
	return &footballdata.Team{
		ID:          teamID,
		Name:        "Mocked FC",
		ShortName:   "Mocked",
		Tla:         "MOC",
		Crest:       "https://example.com/crest.png",
		Address:     "123 Fake Street",
		Website:     "https://mockedfc.com",
		Founded:     1899,
		ClubColors:  "Red / White",
		Venue:       "Mock Stadium",
		MarketValue: 15000000,
		LastUpdated: time.Now().Format(time.RFC3339),
	}, nil
}

func (s *TemplateService) GetTeamDetails(ctx context.Context, teamID int, params map[string]string) (*footballdata.Team, error) {
	return s.GetTeam(ctx, teamID)
}

func (s *TemplateService) RetireSeason(ctx context.Context, compID string, season string) error {
	return nil
}

func (s *TemplateService) GetAllAvailableCompetitions(ctx context.Context) ([]footballdata.Competition, error) {
	return []footballdata.Competition{}, nil
}

func (s *TemplateService) AddCompetition(ctx context.Context, compID string) (*footballdata.Competition, error) {
	return &footballdata.Competition{ID: 2021, Name: "Premier League", Code: "PL"}, nil
}

func (s *TemplateService) DeleteCompetition(ctx context.Context, compID string) error {
	return nil
}

func (s *TemplateService) GetCompetitionDetail(ctx context.Context, compCode string) (*footballdata.Competition, error) {
	return &footballdata.Competition{ID: 2021, Name: "Premier League", Code: "PL"}, nil
}

func (s *TemplateService) GetAdminUserList(ctx context.Context) ([]models.AdminUserDetail, error) {
	return []models.AdminUserDetail{}, nil
}

func (s *TemplateService) AdminDeleteUser(ctx context.Context, userID string) error {
	return nil
}

func (s *TemplateService) AdminUpdateDisplayName(ctx context.Context, userID string, displayName string) error {
	return nil
}

func (s *TemplateService) GetStats(ctx context.Context) models.StatsSummary {
	return GlobalStatsTracker.GetSummary()
}

func (s *TemplateService) GetBasketballCompetitions(ctx context.Context) ([]BasketballLeague, error) {
	return []BasketballLeague{{ID: "NBA", Name: "NBA", Sport: "nba"}}, nil
}

func (s *TemplateService) AddBasketballCompetition(ctx context.Context, compID, name, espnSlug string) error {
	return nil
}

func (s *TemplateService) GetBasketballGames(ctx context.Context, compID string) (*BasketballGamesResponse, error) {
	today := time.Now().Format("2006-01-02")
	return &BasketballGamesResponse{
		CompetitionID: "NBA",
		GameDays: []BasketballGameDayDTO{
			{
				GameDay: today,
				Games: []BasketballGameDTO{
					{
						ID:        100,
						GameDay:   today,
						StartTime: time.Now().Add(3 * time.Hour),
						Status:    models.StatusScheduled,
						HomeTeam:  BasketballTeamDTO{ID: 10, Name: "Boston Celtics", ShortName: "Celtics", Abbreviation: "BOS"},
						AwayTeam:  BasketballTeamDTO{ID: 20, Name: "Los Angeles Lakers", ShortName: "Lakers", Abbreviation: "LAL"},
					},
				},
			},
		},
	}, nil
}

func (s *TemplateService) GetCasualMatchIDs(ctx context.Context, competitionID string, season ...string) ([]int, map[string][]int, error) {
	return []int{1}, map[string][]int{"1": {1}}, nil
}

func (s *TemplateService) GenerateCasualMatches(ctx context.Context, competitionID string, season ...string) ([]int, map[string][]int, error) {
	return []int{1}, map[string][]int{"1": {1}}, nil
}

func (s *TemplateService) InitGlobalCasualLeague(ctx context.Context, competitionID string) error {
	return nil
}

func (s *TemplateService) UpdateUserLeagueViewPreference(ctx context.Context, userID string, leagueID string, viewOnlyCasual bool) error {
	return nil
}
