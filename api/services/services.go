package services

import (
	"context"
	"predictball_api/models"
	footballdata "predictball_api/models/football-data"
)

type APIService interface {
	GetMatchSchedule(ctx context.Context, compID string, season ...string) ([]models.Match, error)
	RetireSeason(ctx context.Context, compID string, season string) error
	GetMatch(ctx context.Context, compID string, matchID string) (*models.Match, error)
	GetMatchDetails(ctx context.Context, matchID string) (*models.MatchDetails, error)

	GetUser(ctx context.Context, userID string) (*models.User, error)
	PutUser(ctx context.Context, user models.User) (*models.User, error)
	ChangePassword(ctx context.Context, userID string, oldPassword string, newPassword string) error
	UpdateDisplayName(ctx context.Context, userID string, displayName string) error
	DeleteUser(ctx context.Context, userID string, password string) error
	AuthenticateUser(ctx context.Context, req models.User) (*models.User, error)
	GetUserLeagues(ctx context.Context, userID string) (*models.UserLeagues, error)

	GetCompetitions(ctx context.Context) ([]footballdata.Competition, error)
	GetCompetition(ctx context.Context, code string) (*footballdata.Competition, error)

	GetPredictionLeague(ctx context.Context, competitionID string, leagueID string, season ...string) (any, error)
	PutPredictionLeague(ctx context.Context, competitionID string, userID string, league models.PredictionLeague) (*models.PredictionLeague, error)
	JoinGlobalLeague(ctx context.Context, competitionID string, userID string) (*models.GlobalLeague, error)
	GetCompetitionLeagues(ctx context.Context, competitionID string, userID string, season ...string) (any, error)
	JoinLeagueByCode(ctx context.Context, competitionID string, userID string, joinCode string) (any, error)

	GetPredictions(ctx context.Context, userID string, compID string, matchIDs []int) ([]models.Prediction, error)
	PutPrediction(ctx context.Context, userID string, compID string, prediction models.Prediction) (*models.Prediction, error)

	GetPowerups(ctx context.Context, userID string, compID string) (*models.PowerupsData, error)
	PutPowerups(ctx context.Context, userID string, compID string, data models.PowerupsData) (*models.PowerupsData, error)

	GetScoringSystem(ctx context.Context) (*models.ScoringSystem, error)
	GetScoringSystemForSport(ctx context.Context, sport string) (*models.ScoringSystem, error)
	GetTeam(ctx context.Context, teamID int) (*footballdata.Team, error)
	GetTeamDetails(ctx context.Context, teamID int, params map[string]string) (*footballdata.Team, error)

	GetAllAvailableCompetitions(ctx context.Context) ([]footballdata.Competition, error)
	AddCompetition(ctx context.Context, compID string) (*footballdata.Competition, error)
	DeleteCompetition(ctx context.Context, compID string) error
	GetCompetitionDetail(ctx context.Context, compCode string) (*footballdata.Competition, error)

	GetAdminUserList(ctx context.Context) ([]models.AdminUserDetail, error)
	AdminDeleteUser(ctx context.Context, userID string) error
	AdminUpdateDisplayName(ctx context.Context, userID string, displayName string) error

	GetStats(ctx context.Context) models.StatsSummary

	GetCompetitionsForSport(ctx context.Context, sport string) ([]models.CompetitionEntry, error)
	AddBasketballCompetition(ctx context.Context, compID, name, espnSlug string) error
	GetBasketballGames(ctx context.Context, compID string) (*BasketballGamesResponse, error)

	GetCasualMatchIDs(ctx context.Context, competitionID string, season ...string) ([]int, map[string][]int, error)
	GenerateCasualMatches(ctx context.Context, competitionID string, season ...string) ([]int, map[string][]int, error)
	InitGlobalCasualLeague(ctx context.Context, competitionID string) error
	UpdateUserLeagueViewPreference(ctx context.Context, userID string, leagueID string, viewOnlyCasual bool) error
}
