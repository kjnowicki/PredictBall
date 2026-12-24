package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"predictball_api/models"
	"testing"
	"time"
)

func resetUserPackageState() {
	usersLoaded = false
	usersLastModified = time.Time{}
	userLeaguesLoaded = false
	userLeaguesLastModified = time.Time{}
	userLeagues = nil
}

func setupUserTestEnv(t *testing.T) *PredictballAPIService {
	t.Helper()

	tmpDir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get cwd: %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}

	resetUserPackageState()

	// Point external API calls to a failing local server so schedule cache is used deterministically.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))

	t.Cleanup(func() {
		server.Close()
		resetUserPackageState()
		_ = os.Chdir(origWD)
	})

	svc := NewFootballAPIService("test_token")
	svc.BaseURL = server.URL
	return svc
}

func TestPutUser_NoIDCollisionAfterDeletion(t *testing.T) {
	svc := setupUserTestEnv(t)
	ctx := context.Background()

	userA, err := svc.PutUser(ctx, models.User{Username: "userA", DisplayName: "User A", Password: "passwordA"})
	if err != nil {
		t.Fatalf("failed to create user A: %v", err)
	}
	userB, err := svc.PutUser(ctx, models.User{Username: "userB", DisplayName: "User B", Password: "passwordB"})
	if err != nil {
		t.Fatalf("failed to create user B: %v", err)
	}
	userC, err := svc.PutUser(ctx, models.User{Username: "userC", DisplayName: "User C", Password: "passwordC"})
	if err != nil {
		t.Fatalf("failed to create user C: %v", err)
	}

	if userA.ID != 1 || userB.ID != 2 || userC.ID != 3 {
		t.Fatalf("expected initial IDs 1, 2, 3; got %d, %d, %d", userA.ID, userB.ID, userC.ID)
	}

	if err := svc.DeleteUser(ctx, fmt.Sprint(userB.ID), "passwordB"); err != nil {
		t.Fatalf("failed to delete user B: %v", err)
	}

	userD, err := svc.PutUser(ctx, models.User{Username: "userD", DisplayName: "User D", Password: "passwordD"})
	if err != nil {
		t.Fatalf("failed to create user D: %v", err)
	}

	if userD.ID != 4 {
		t.Fatalf("expected user D to receive ID 4 (not colliding with ID 3), got %d", userD.ID)
	}

	gotC, err := svc.GetUser(ctx, "3")
	if err != nil {
		t.Fatalf("expected user C (ID 3) to remain intact, got error: %v", err)
	}
	if gotC.DisplayName != "User C" {
		t.Fatalf("expected user C display name to remain 'User C', got %q", gotC.DisplayName)
	}

	authC, err := svc.AuthenticateUser(ctx, models.User{Username: "userC", Password: "passwordC"})
	if err != nil {
		t.Fatalf("expected user C to still authenticate after user D creation, got error: %v", err)
	}
	if authC.ID != 3 {
		t.Fatalf("expected authenticated user C to have ID 3, got %d", authC.ID)
	}

	if _, err := svc.AuthenticateUser(ctx, models.User{Username: "userC", Password: "passwordD"}); err == nil {
		t.Fatalf("expected user C authentication with user D password to fail")
	}

	authD, err := svc.AuthenticateUser(ctx, models.User{Username: "userD", Password: "passwordD"})
	if err != nil {
		t.Fatalf("expected user D to authenticate, got error: %v", err)
	}
	if authD.ID != 4 {
		t.Fatalf("expected authenticated user D to have ID 4, got %d", authD.ID)
	}
}

func TestDeleteUser_CleansUpLeaguesAndUserDirectory(t *testing.T) {
	svc := setupUserTestEnv(t)
	ctx := context.Background()
	compID := "2000"

	// Seed a future scheduled match in schedule cache so PutPrediction succeeds.
	scheduleCacheDir := filepath.Join("cache", "schedules")
	if err := os.MkdirAll(scheduleCacheDir, 0755); err != nil {
		t.Fatalf("failed to create schedule cache dir: %v", err)
	}
	futureSchedule := []models.Match{
		{
			ID:        501,
			Matchday:  1,
			StartTime: time.Now().Add(48 * time.Hour),
			Status:    models.StatusScheduled,
		},
	}
	schedBytes, _ := json.Marshal(futureSchedule)
	if err := os.WriteFile(filepath.Join(scheduleCacheDir, compID+"_2026_9999999999.json"), schedBytes, 0644); err != nil {
		t.Fatalf("failed to seed schedule cache: %v", err)
	}

	userA, err := svc.PutUser(ctx, models.User{Username: "playerA", DisplayName: "Player A", Password: "passwordA"})
	if err != nil {
		t.Fatalf("failed to create user A: %v", err)
	}
	userAID := fmt.Sprint(userA.ID)

	// Join global competition league and create a private league.
	if _, err := svc.JoinGlobalLeague(ctx, compID, userAID); err != nil {
		t.Fatalf("failed to join global league: %v", err)
	}
	privLeague, err := svc.PutPredictionLeague(ctx, compID, userAID, models.PredictionLeague{Name: "Test Private League"})
	if err != nil {
		t.Fatalf("failed to create private league: %v", err)
	}

	// Save a prediction (which creates data/users/{userID}/competition/{compID}/predictions.json).
	if _, err := svc.PutPrediction(ctx, userAID, compID, models.Prediction{
		MatchID:   501,
		HomeScore: 2,
		AwayScore: 1,
	}); err != nil {
		t.Fatalf("failed to save prediction: %v", err)
	}

	// Sanity check pre-deletion state.
	beforeLeagues, err := svc.GetUserLeagues(ctx, userAID)
	if err != nil || len(beforeLeagues.Competitions) != 1 {
		t.Fatalf("expected user A to have 1 joined competition before deletion, got %+v (err=%v)", beforeLeagues, err)
	}
	userDir := filepath.Join("data", "users", userAID)
	if _, err := os.Stat(userDir); err != nil {
		t.Fatalf("expected user directory %s to exist before deletion: %v", userDir, err)
	}

	// Delete user A.
	if err := svc.DeleteUser(ctx, userAID, "passwordA"); err != nil {
		t.Fatalf("failed to delete user A: %v", err)
	}

	// Assert GetUserLeagues returns empty competitions.
	afterLeagues, err := svc.GetUserLeagues(ctx, userAID)
	if err != nil {
		t.Fatalf("GetUserLeagues returned unexpected error: %v", err)
	}
	if len(afterLeagues.Competitions) != 0 {
		t.Fatalf("expected deleted user to have 0 joined competitions, got %+v", afterLeagues.Competitions)
	}

	// Reload userLeagues from disk to verify persistence in data/userLeagues.json.
	userLeaguesLoaded = false
	userLeaguesLastModified = time.Time{}
	userLeagues = nil
	reloadedLeagues, err := svc.GetUserLeagues(ctx, userAID)
	if err != nil {
		t.Fatalf("GetUserLeagues after reload returned error: %v", err)
	}
	if len(reloadedLeagues.Competitions) != 0 {
		t.Fatalf("expected deleted user to have 0 joined competitions after reloading from disk, got %+v", reloadedLeagues.Competitions)
	}

	// Assert data/users/{userID} directory is removed.
	if _, err := os.Stat(userDir); !os.IsNotExist(err) {
		t.Fatalf("expected user directory %s to be removed, stat err: %v", userDir, err)
	}

	// Assert user was removed from competition global (0.json), casual (C.json), and private leagues.
	leaguesDir := filepath.Join("data", "competitions", compID, "leagues")
	for _, filename := range []string{"0.json", "C.json"} {
		data, err := os.ReadFile(filepath.Join(leaguesDir, filename))
		if err != nil {
			t.Fatalf("failed to read %s: %v", filename, err)
		}
		var gLeague models.GlobalLeague
		if err := json.Unmarshal(data, &gLeague); err != nil {
			t.Fatalf("failed to unmarshal %s: %v", filename, err)
		}
		for _, u := range gLeague.Users {
			if u.UserID == userA.ID {
				t.Fatalf("expected deleted user %d to be removed from %s", userA.ID, filename)
			}
		}
	}

	privData, err := os.ReadFile(filepath.Join(leaguesDir, fmt.Sprintf("%d.json", privLeague.ID)))
	if err != nil {
		t.Fatalf("failed to read private league file: %v", err)
	}
	var savedPriv models.PredictionLeague
	if err := json.Unmarshal(privData, &savedPriv); err != nil {
		t.Fatalf("failed to unmarshal private league file: %v", err)
	}
	for _, uid := range savedPriv.UserIDs {
		if uid == userA.ID {
			t.Fatalf("expected deleted user %d to be removed from private league %d", userA.ID, privLeague.ID)
		}
	}

	// Register a new user and verify they start with 0 joined competitions.
	newUser, err := svc.PutUser(ctx, models.User{Username: "playerNew", DisplayName: "Player New", Password: "passwordNew"})
	if err != nil {
		t.Fatalf("failed to create new user: %v", err)
	}
	newUserLeagues, err := svc.GetUserLeagues(ctx, fmt.Sprint(newUser.ID))
	if err != nil {
		t.Fatalf("GetUserLeagues for new user returned error: %v", err)
	}
	if len(newUserLeagues.Competitions) != 0 {
		t.Fatalf("expected newly registered user (ID %d) to start with 0 joined competitions, got %+v", newUser.ID, newUserLeagues.Competitions)
	}
}

func TestAdminDeleteUser_CleansUpLeaguesAndUserDirectory(t *testing.T) {
	svc := setupUserTestEnv(t)
	ctx := context.Background()
	compID := "2000"

	userA, err := svc.PutUser(ctx, models.User{Username: "adminTarget", DisplayName: "Admin Target", Password: "passwordA"})
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	userAID := fmt.Sprint(userA.ID)

	if _, err := svc.JoinGlobalLeague(ctx, compID, userAID); err != nil {
		t.Fatalf("failed to join global league: %v", err)
	}

	userDir := filepath.Join("data", "users", userAID)
	if err := os.MkdirAll(userDir, 0755); err != nil {
		t.Fatalf("failed to create user dir: %v", err)
	}

	if err := svc.AdminDeleteUser(ctx, userAID); err != nil {
		t.Fatalf("AdminDeleteUser failed: %v", err)
	}

	afterLeagues, err := svc.GetUserLeagues(ctx, userAID)
	if err != nil {
		t.Fatalf("GetUserLeagues returned error: %v", err)
	}
	if len(afterLeagues.Competitions) != 0 {
		t.Fatalf("expected admin-deleted user to have 0 joined competitions, got %+v", afterLeagues.Competitions)
	}

	if _, err := os.Stat(userDir); !os.IsNotExist(err) {
		t.Fatalf("expected user directory %s to be removed by AdminDeleteUser, stat err: %v", userDir, err)
	}
}
