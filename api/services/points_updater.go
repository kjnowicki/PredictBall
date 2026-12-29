package services

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"predictball_api/models"
	"sort"
	"strconv"
	"strings"
	"time"
)

func (s *PredictballAPIService) StartPointsUpdater(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Minute)
	go func() {
		s.updateGlobalLeaguePoints(ctx)
		s.updateGlobalCasualLeaguePoints(ctx)
		for {
			select {
			case <-ticker.C:
				s.updateGlobalLeaguePoints(ctx)
				s.updateGlobalCasualLeaguePoints(ctx)
			case <-ctx.Done():
				ticker.Stop()
				return
			}
		}
	}()
}

func calculatePointsForPrediction(match models.Match, prediction models.Prediction, activePowerup string, doubleScorerID int, scoring *models.ScoringSystem) int {
	if match.Status != "FINISHED" {
		return 0
	}

	actualHome := match.MatchDetails.HomeScore
	actualAway := match.MatchDetails.AwayScore
	predHome := prediction.HomeScore
	predAway := prediction.AwayScore

	if prediction.Winner != 0 {
		actualWinner := 0
		if actualHome > actualAway {
			actualWinner = match.HomeTeamID
		} else if actualAway > actualHome {
			actualWinner = match.AwayTeamID
		}
		if actualWinner != 0 && prediction.Winner == actualWinner {
			return scoring.WinnerPoints
		}
		return 0
	}

	if activePowerup == "reversal" && actualHome != actualAway {
		actualDiff := actualHome - actualAway
		predDiff := predHome - predAway
		if (actualDiff > 0 && predDiff < 0) || (actualDiff < 0 && predDiff > 0) {
			predHome, predAway = predAway, predHome
		}
	}

	points := 0
	if actualHome == predHome {
		points += scoring.ScoreHomeExact
	}

	if actualAway == predAway {
		points += scoring.ScoreAwayExact
	}

	if actualHome == predHome && actualAway == predAway {
		points += scoring.ScoreExact
	}

	actualSign := 0
	if actualHome > actualAway {
		actualSign = 1
	} else if actualHome < actualAway {
		actualSign = -1
	}

	predSign := 0
	if predHome > predAway {
		predSign = 1
	} else if predHome < predAway {
		predSign = -1
	}

	if actualSign == predSign {
		points += scoring.Result
	}

	if actualHome-actualAway == predHome-predAway {
		points += scoring.ScoreDif
	}

	scorerCounts := make(map[int]int)
	for _, s := range match.MatchDetails.Scorers {
		scorerCounts[s.ID]++
	}

	scorerPoints := 0
	firstScorerCorrect := false
	secondScorerCorrect := false

	if len(match.MatchDetails.Scorers) == 0 && prediction.ScorerID == 0 {
		scorerPoints += scoring.Scorer
		firstScorerCorrect = true
	} else if prediction.ScorerID != 0 && scorerCounts[prediction.ScorerID] > 0 {
		scorerPoints += scoring.Scorer
		scorerCounts[prediction.ScorerID]--
		firstScorerCorrect = true
	}

	if activePowerup == "doubleScorer" {
		if len(match.MatchDetails.Scorers) == 0 && doubleScorerID == 0 {
			scorerPoints += scoring.Scorer
			secondScorerCorrect = true
		} else if doubleScorerID != 0 && scorerCounts[doubleScorerID] > 0 {
			scorerPoints += scoring.Scorer
			scorerCounts[doubleScorerID]--
			secondScorerCorrect = true
		}
	}

	if firstScorerCorrect && secondScorerCorrect {
		scorerPoints += scoring.BothScorers
	}
	points += scorerPoints

	if activePowerup == "tripleScore" {
		points *= 3
	}

	return points
}

func (s *PredictballAPIService) RecalculateScoring(ctx context.Context, competitionCodes ...string) ([]string, error) {
	var filter map[string]bool
	if len(competitionCodes) > 0 {
		filter = make(map[string]bool, len(competitionCodes))
		for _, code := range competitionCodes {
			trimmed := strings.TrimSpace(code)
			if trimmed == "" {
				continue
			}
			if resolvedID, err := s.ResolveCompetitionID(ctx, trimmed); err == nil && resolvedID != "" {
				filter[resolvedID] = true
			} else {
				filter[trimmed] = true
			}
		}
	}

	processedSet := make(map[string]bool)
	for _, cid := range s.updateGlobalLeaguePointsFiltered(ctx, filter) {
		processedSet[cid] = true
	}
	for _, cid := range s.updateGlobalCasualLeaguePointsFiltered(ctx, filter) {
		processedSet[cid] = true
	}

	processed := make([]string, 0, len(processedSet))
	for cid := range processedSet {
		processed = append(processed, cid)
	}
	sort.Strings(processed)
	return processed, nil
}

func (s *PredictballAPIService) updateGlobalLeaguePoints(ctx context.Context) {
	s.updateGlobalLeaguePointsFiltered(ctx, nil)
}

func (s *PredictballAPIService) updateGlobalLeaguePointsFiltered(ctx context.Context, filter map[string]bool) []string {
	competitionsDir := "data/competitions"
	files, err := os.ReadDir(competitionsDir)
	if err != nil {
		return nil
	}

	var processed []string
	for _, file := range files {
		if !file.IsDir() {
			continue
		}
		compID := file.Name()
		if len(filter) > 0 && !filter[compID] {
			continue
		}
		scoring, err := s.GetScoringSystemForSport(ctx, SportForCode(compID))
		if err != nil {
			log.Printf("skipping competition %s: %v", compID, err)
			continue
		}
		leaguePath := filepath.Join(competitionsDir, compID, "leagues", "0.json")

		s.mu.RLock()
		data, err := os.ReadFile(leaguePath)
		s.mu.RUnlock()
		if err != nil {
			continue
		}

		var globalLeague models.GlobalLeague
		if err := json.Unmarshal(data, &globalLeague); err != nil {
			continue
		}

		schedule, err := s.GetMatchSchedule(ctx, compID)
		if err != nil {
			continue
		}

		// Group schedule matches by matchday/stage key to get match counts and N
		matchdayCounts := make(map[string]int)
		for _, m := range schedule {
			key := getMatchdayKey(m)
			if key != "" {
				matchdayCounts[key]++
			}
		}

		N := 0
		for _, count := range matchdayCounts {
			if count > N {
				N = count
			}
		}

		matches := make(map[int]models.Match)
		for _, m := range schedule {
			if m.Status == "FINISHED" {
				// Enrich match with details like scorers
				if detailedMatch, err := s.GetMatch(ctx, compID, strconv.Itoa(m.ID)); err == nil {
					m = *detailedMatch
				}
			}
			matches[m.ID] = m
		}

		updated := false
		for i, user := range globalLeague.Users {
			userIDStr := strconv.Itoa(user.UserID)

			s.mu.RLock()
			preds, err := loadPredictions(userIDStr, compID)
			powerupBytes, _ := os.ReadFile(getPowerupsPath(userIDStr, compID))
			s.mu.RUnlock()

			if err != nil {
				continue
			}

			var pData map[string]any
			json.Unmarshal(powerupBytes, &pData)

			powerupForMatch := make(map[int]string)
			doubleScorerForMatch := make(map[int]int)

			if matchdays, ok := pData["matchdays"].([]any); ok {
				for _, md := range matchdays {
					if mdMap, ok := md.(map[string]any); ok {
						if dsmID, ok := mdMap["doubleScorerMatchId"].(float64); ok && dsmID != 0 {
							powerupForMatch[int(dsmID)] = "doubleScorer"
							if dsID, ok := mdMap["doubleScorerId"].(float64); ok {
								doubleScorerForMatch[int(dsmID)] = int(dsID)
							}
						}
						if tsmID, ok := mdMap["tripleScoreMatchId"].(float64); ok && tsmID != 0 {
							powerupForMatch[int(tsmID)] = "tripleScore"
						}
						if rsmID, ok := mdMap["reversalMatchId"].(float64); ok && rsmID != 0 {
							powerupForMatch[int(rsmID)] = "reversal"
						}
					}
				}
			}

			matchdayRawPoints := make(map[string]int)
			fallbackPoints := 0
			for _, pred := range preds {
				if match, ok := matches[pred.MatchID]; ok {
					activePowerup := powerupForMatch[match.ID]
					doubleScorerID := doubleScorerForMatch[match.ID]

					key := getMatchdayKey(match)
					if key != "" {
						numMatches := matchdayCounts[key]
						mult := getMatchdayMultiplier(numMatches, N)
						if activePowerup == "tripleScore" && mult > 1 {
							activePowerup = ""
						}
						if activePowerup == "reversal" && numMatches <= 2 {
							activePowerup = ""
						}
					}

					pts := calculatePointsForPrediction(match, pred, activePowerup, doubleScorerID, scoring)

					if key != "" {
						matchdayRawPoints[key] += pts
					} else {
						fallbackPoints += pts
					}
				}
			}

			totalPoints := fallbackPoints
			for key, rawSum := range matchdayRawPoints {
				numMatches := matchdayCounts[key]
				mult := getMatchdayMultiplier(numMatches, N)
				totalPoints += rawSum * mult
			}

			if globalLeague.Users[i].Points != totalPoints {
				globalLeague.Users[i].Points = totalPoints
				updated = true
			}
		}

		if updated {
			b, err := json.MarshalIndent(globalLeague, "", "  ")
			if err == nil {
				s.mu.Lock()
				os.WriteFile(leaguePath, b, 0644)
				s.mu.Unlock()
			}
		}
		processed = append(processed, compID)
	}
	return processed
}

func getMatchdayKey(m models.Match) string {
	if m.Matchday > 0 {
		return strconv.Itoa(m.Matchday)
	}
	return m.Stage
}

func getMatchdayMultiplier(numMatches int, N int) int {
	if numMatches == 1 {
		return 4
	}
	if numMatches >= 2 && numMatches <= 4 {
		return 3
	}
	if numMatches >= 5 && numMatches <= N/2 {
		return 2
	}
	return 1
}

func (s *PredictballAPIService) updateGlobalCasualLeaguePoints(ctx context.Context) {
	s.updateGlobalCasualLeaguePointsFiltered(ctx, nil)
}

func (s *PredictballAPIService) updateGlobalCasualLeaguePointsFiltered(ctx context.Context, filter map[string]bool) []string {
	competitionsDir := "data/competitions"
	files, err := os.ReadDir(competitionsDir)
	if err != nil {
		return nil
	}

	var processed []string
	for _, file := range files {
		if !file.IsDir() {
			continue
		}
		compID := file.Name()
		if len(filter) > 0 && !filter[compID] {
			continue
		}
		scoring, err := s.GetScoringSystemForSport(ctx, SportForCode(compID))
		if err != nil {
			log.Printf("skipping competition %s: %v", compID, err)
			continue
		}
		leaguePath := filepath.Join(competitionsDir, compID, "leagues", "C.json")

		s.mu.RLock()
		data, err := os.ReadFile(leaguePath)
		s.mu.RUnlock()
		if err != nil {
			continue
		}

		var casualLeague models.GlobalLeague
		if err := json.Unmarshal(data, &casualLeague); err != nil {
			continue
		}

		casualIDs, _, err := s.GetCasualMatchIDs(ctx, compID)
		if err != nil || len(casualIDs) == 0 {
			continue
		}

		casualSet := make(map[int]bool)
		for _, id := range casualIDs {
			casualSet[id] = true
		}

		schedule, err := s.GetMatchSchedule(ctx, compID)
		if err != nil {
			continue
		}

		matchdayCounts := make(map[string]int)
		for _, m := range schedule {
			key := getMatchdayKey(m)
			if key != "" {
				matchdayCounts[key]++
			}
		}

		N := 0
		for _, count := range matchdayCounts {
			if count > N {
				N = count
			}
		}

		matches := make(map[int]models.Match)
		for _, m := range schedule {
			if m.Status == "FINISHED" {
				if detailedMatch, err := s.GetMatch(ctx, compID, strconv.Itoa(m.ID)); err == nil {
					m = *detailedMatch
				}
			}
			matches[m.ID] = m
		}

		updated := false
		for i, user := range casualLeague.Users {
			userIDStr := strconv.Itoa(user.UserID)

			s.mu.RLock()
			preds, err := loadPredictions(userIDStr, compID)
			powerupBytes, _ := os.ReadFile(getPowerupsPath(userIDStr, compID))
			s.mu.RUnlock()

			if err != nil {
				continue
			}

			var pData map[string]any
			json.Unmarshal(powerupBytes, &pData)

			powerupForMatch := make(map[int]string)
			doubleScorerForMatch := make(map[int]int)

			if matchdays, ok := pData["matchdays"].([]any); ok {
				for _, md := range matchdays {
					if mdMap, ok := md.(map[string]any); ok {
						if dsmID, ok := mdMap["doubleScorerMatchId"].(float64); ok && dsmID != 0 {
							powerupForMatch[int(dsmID)] = "doubleScorer"
							if dsID, ok := mdMap["doubleScorerId"].(float64); ok {
								doubleScorerForMatch[int(dsmID)] = int(dsID)
							}
						}
						if tsmID, ok := mdMap["tripleScoreMatchId"].(float64); ok && tsmID != 0 {
							powerupForMatch[int(tsmID)] = "tripleScore"
						}
						if rsmID, ok := mdMap["reversalMatchId"].(float64); ok && rsmID != 0 {
							powerupForMatch[int(rsmID)] = "reversal"
						}
					}
				}
			}

			matchdayRawPoints := make(map[string]int)
			fallbackPoints := 0
			for _, pred := range preds {
				if !casualSet[pred.MatchID] {
					continue
				}
				if match, ok := matches[pred.MatchID]; ok {
					activePowerup := powerupForMatch[match.ID]
					doubleScorerID := doubleScorerForMatch[match.ID]

					key := getMatchdayKey(match)
					if key != "" {
						numMatches := matchdayCounts[key]
						mult := getMatchdayMultiplier(numMatches, N)
						if activePowerup == "tripleScore" && mult > 1 {
							activePowerup = ""
						}
						if activePowerup == "reversal" && numMatches <= 2 {
							activePowerup = ""
						}
					}

					pts := calculatePointsForPrediction(match, pred, activePowerup, doubleScorerID, scoring)

					if key != "" {
						matchdayRawPoints[key] += pts
					} else {
						fallbackPoints += pts
					}
				}
			}

			totalPoints := fallbackPoints
			for key, rawSum := range matchdayRawPoints {
				numMatches := matchdayCounts[key]
				mult := getMatchdayMultiplier(numMatches, N)
				totalPoints += rawSum * mult
			}

			if casualLeague.Users[i].Points != totalPoints {
				casualLeague.Users[i].Points = totalPoints
				updated = true
			}
		}

		if updated {
			b, err := json.MarshalIndent(casualLeague, "", "  ")
			if err == nil {
				s.mu.Lock()
				os.WriteFile(leaguePath, b, 0644)
				s.mu.Unlock()
			}
		}
		processed = append(processed, compID)
	}
	return processed
}
