package handlers

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"predictball_api/models"
	"predictball_api/services"
	"strconv"
	"strings"
	"time"
)

type contextKey string
const userIDKey contextKey = "userID"

type SessionEncryptor struct {
	key []byte
}

var defaultSessionKey = []byte("change_this_default_session_key_") // Exactly 32 bytes

func NewSessionEncryptor() *SessionEncryptor {
	keyHex := os.Getenv("SESSION_KEY")
	if keyHex != "" {
		key, err := hex.DecodeString(keyHex)
		if err == nil && len(key) == 32 {
			return &SessionEncryptor{key: key}
		}
	}
	return &SessionEncryptor{key: defaultSessionKey}
}

func (e *SessionEncryptor) Encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return hex.EncodeToString(ciphertext), nil
}

func (e *SessionEncryptor) Decrypt(ciphertextHex string) (string, error) {
	ciphertext, err := hex.DecodeString(ciphertextHex)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}
	nonce, actualCiphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, actualCiphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

type APIHandler struct {
	Service          services.APIService
	SessionEncryptor *SessionEncryptor
	TestDataConfig   TestDataAPIConfig
}

func NewAPIHandler(svc services.APIService) *APIHandler {
	return &APIHandler{
		Service:          svc,
		SessionEncryptor: NewSessionEncryptor(),
	}
}

func NewAPIHandlerWithConfig(svc services.APIService, testCfg TestDataAPIConfig) (*APIHandler, error) {
	if err := ValidateTestDataAPIConfig(testCfg); err != nil {
		return nil, err
	}
	return &APIHandler{
		Service:          svc,
		SessionEncryptor: NewSessionEncryptor(),
		TestDataConfig:   testCfg,
	}, nil
}

func sessionCookieSettings(r *http.Request) (bool, http.SameSite, bool) {
	sameSite := http.SameSiteLaxMode
	switch strings.ToLower(strings.TrimSpace(os.Getenv("COOKIE_SAMESITE"))) {
	case "none":
		sameSite = http.SameSiteNoneMode
	case "strict":
		sameSite = http.SameSiteStrictMode
	}

	secure := sameSite == http.SameSiteNoneMode ||
		strings.HasPrefix(strings.ToLower(r.Header.Get("Origin")), "https://") ||
		strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") ||
		r.TLS != nil

	partitioned := sameSite == http.SameSiteNoneMode
	switch strings.ToLower(strings.TrimSpace(os.Getenv("COOKIE_PARTITIONED"))) {
	case "true", "1", "yes":
		partitioned = true
		secure = true
	case "false", "0", "no":
		partitioned = false
	}

	return secure, sameSite, partitioned
}

func (h *APIHandler) setSessionCookie(w http.ResponseWriter, r *http.Request, userID int) {
	expiration := time.Now().Add(24 * time.Hour)
	plaintext := fmt.Sprintf("%d:%d", userID, expiration.Unix())
	encrypted, err := h.SessionEncryptor.Encrypt(plaintext)
	if err != nil {
		log.Printf("failed to encrypt session cookie: %v", err)
		return
	}

	secure, sameSite, partitioned := sessionCookieSettings(r)

	http.SetCookie(w, &http.Cookie{
		Name:        "session",
		Value:       encrypted,
		Path:        "/",
		Expires:     expiration,
		MaxAge:      86400,
		HttpOnly:    true,
		Secure:      secure,
		SameSite:    sameSite,
		Partitioned: partitioned,
	})
}

func (h *APIHandler) clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	secure, sameSite, partitioned := sessionCookieSettings(r)

	http.SetCookie(w, &http.Cookie{
		Name:        "session",
		Value:       "",
		Path:        "/",
		MaxAge:      -1,
		HttpOnly:    true,
		Secure:      secure,
		SameSite:    sameSite,
		Partitioned: partitioned,
	})
}

func (h *APIHandler) authorizeUser(r *http.Request, userID string) bool {
	authID, ok := r.Context().Value(userIDKey).(string)
	return ok && authID == userID
}

type statusResponseWriter struct {
	http.ResponseWriter
	statusCode  int
	wroteHeader bool
}

func (w *statusResponseWriter) WriteHeader(code int) {
	if w.wroteHeader {
		return
	}
	w.statusCode = code
	w.wroteHeader = true
	w.ResponseWriter.WriteHeader(code)
}

func (h *APIHandler) authorizeAdmin(r *http.Request) bool {
	reqToken := r.Header.Get("X-Admin-Token")
	if reqToken == "" {
		reqToken = r.Header.Get("Authorization")
		reqToken = strings.TrimPrefix(reqToken, "Bearer ")
	}
	if reqToken == "" {
		return false
	}

	adminToken := os.Getenv("ADMIN_TOKEN")
	if adminToken != "" && reqToken == adminToken {
		return true
	}

	decrypted, err := h.SessionEncryptor.Decrypt(reqToken)
	if err != nil {
		return false
	}
	parts := strings.Split(decrypted, ":")
	if len(parts) != 2 || parts[0] != "admin" {
		return false
	}
	expiresUnix, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return false
	}
	return time.Now().Unix() <= expiresUnix
}

func (h *APIHandler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		path := r.URL.Path
		services.GlobalStatsTracker.RecordRequest(path)

		sw := &statusResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		if h.TestDataConfig.Enabled && isTestDataPath(path) {
			if !h.authorizeTestData(r) {
				http.Error(sw, "Unauthorized: invalid or missing test token", http.StatusUnauthorized)
				services.GlobalStatsTracker.RecordError(path, r.Method, "", "Unauthorized test data access", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(sw, r)
			return
		}

		// When wrapping a ServeMux and no route matches (including disabled test routes),
		// delegate directly to the mux so unregistered routes return 404 Not Found.
		if mux, ok := next.(*http.ServeMux); ok {
			_, pattern := mux.Handler(r)
			if pattern == "" {
				next.ServeHTTP(sw, r)
				return
			}
		}

		if strings.HasPrefix(path, "/admin/") {
			if path == "/admin/login" && r.Method == http.MethodPost {
				next.ServeHTTP(sw, r)
				return
			}
			if !h.authorizeAdmin(r) {
				http.Error(sw, "Unauthorized: invalid or missing admin token", http.StatusUnauthorized)
				services.GlobalStatsTracker.RecordError(path, r.Method, "", "Unauthorized admin access", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(sw, r)
			return
		}

		if (path == "/user/authenticate" && r.Method == http.MethodPost) || (path == "/user" && r.Method == http.MethodPut) {
			next.ServeHTTP(sw, r)
			return
		}

		cookie, err := r.Cookie("session")
		if err != nil {
			http.Error(sw, "Unauthorized: missing session cookie", http.StatusUnauthorized)
			services.GlobalStatsTracker.RecordError(path, r.Method, "", "Missing session cookie", http.StatusUnauthorized)
			return
		}

		userID, err := h.decryptSession(cookie.Value)
		if err != nil {
			http.Error(sw, "Unauthorized: invalid session", http.StatusUnauthorized)
			services.GlobalStatsTracker.RecordError(path, r.Method, "", "Invalid session", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(sw, r.WithContext(ctx))
	})
}

func (h *APIHandler) decryptSession(cookieValue string) (string, error) {
	decrypted, err := h.SessionEncryptor.Decrypt(cookieValue)
	if err != nil {
		return "", err
	}
	parts := strings.Split(decrypted, ":")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid session format")
	}
	userID := parts[0]
	expiresUnix, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return "", err
	}
	if time.Now().Unix() > expiresUnix {
		return "", fmt.Errorf("session expired")
	}
	return userID, nil
}

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *APIHandler) HandleGetMatchSchedule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	season := r.URL.Query().Get("season")
	schedule, err := h.Service.GetMatchSchedule(r.Context(), id, season)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, schedule)
}

func (h *APIHandler) HandleRetireSeason(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdmin(r) {
		http.Error(w, "Forbidden: invalid or missing admin token", http.StatusForbidden)
		return
	}

	compId := r.PathValue("compId")
	season := r.PathValue("season")
	if season == "" {
		season = r.URL.Query().Get("season")
	}
	if strings.TrimSpace(season) == "" {
		http.Error(w, "Bad Request: season query or path parameter is required", http.StatusBadRequest)
		return
	}

	err := h.Service.RetireSeason(r.Context(), compId, season)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{
		"message":       "season retired successfully",
		"competitionId": compId,
		"season":        season,
	})
}

func (h *APIHandler) HandleGetMatch(w http.ResponseWriter, r *http.Request) {
	compId := r.PathValue("compId")
	matchId := r.PathValue("matchId")
	match, err := h.Service.GetMatch(r.Context(), compId, matchId)
	if err != nil {
		if errors.Is(err, services.ErrMatchNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, match)
}

func (h *APIHandler) HandleGetMatchDetails(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	details, err := h.Service.GetMatchDetails(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, details)
}

func (h *APIHandler) HandleGetCompetitions(w http.ResponseWriter, r *http.Request) {
	comps, err := h.Service.GetCompetitions(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, comps)
}

func (h *APIHandler) HandleGetCompetition(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("id")
	comp, err := h.Service.GetCompetition(r.Context(), code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, comp)
}

func (h *APIHandler) HandleGetBasketballCompetitions(w http.ResponseWriter, r *http.Request) {
	leagues, err := h.Service.GetBasketballCompetitions(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, leagues)
}

func (h *APIHandler) HandleGetBasketballGames(w http.ResponseWriter, r *http.Request) {
	compID := r.PathValue("compId")
	games, err := h.Service.GetBasketballGames(r.Context(), compID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, games)
}

func (h *APIHandler) HandleJoinGlobalLeague(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	userID := r.URL.Query().Get("user")
	if !h.authorizeUser(r, userID) {
		authID, _ := r.Context().Value(userIDKey).(string)
		http.Error(w, fmt.Sprintf("Forbidden: authID='%s', userID='%s'", authID, userID), http.StatusForbidden)
		return
	}
	league, err := h.Service.JoinGlobalLeague(r.Context(), id, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, league)
}

func (h *APIHandler) HandleGetUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user, err := h.Service.GetUser(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, user)
}

func (h *APIHandler) HandleGetUserLeagues(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !h.authorizeUser(r, id) {
		authID, _ := r.Context().Value(userIDKey).(string)
		http.Error(w, fmt.Sprintf("Forbidden: authID='%s', id='%s'", authID, id), http.StatusForbidden)
		return
	}
	leagues, err := h.Service.GetUserLeagues(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, leagues)
}

func (h *APIHandler) HandleAuthenticateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	authenticatedUser, err := h.Service.AuthenticateUser(r.Context(), user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	h.setSessionCookie(w, r, authenticatedUser.ID)

	WriteJSON(w, http.StatusOK, authenticatedUser)
}

func (h *APIHandler) HandlePutUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	created, err := h.Service.PutUser(r.Context(), user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.setSessionCookie(w, r, created.ID)

	WriteJSON(w, http.StatusOK, created)
}

func (h *APIHandler) HandleChangePassword(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !h.authorizeUser(r, id) {
		authID, _ := r.Context().Value(userIDKey).(string)
		http.Error(w, fmt.Sprintf("Forbidden: authID='%s', id='%s'", authID, id), http.StatusForbidden)
		return
	}
	var req struct {
		OldPassword string `json:"oldPassword"`
		NewPassword string `json:"newPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err := h.Service.ChangePassword(r.Context(), id, req.OldPassword, req.NewPassword)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "success"})
}

func (h *APIHandler) HandleUpdateDisplayName(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !h.authorizeUser(r, id) {
		authID, _ := r.Context().Value(userIDKey).(string)
		http.Error(w, fmt.Sprintf("Forbidden: authID='%s', id='%s'", authID, id), http.StatusForbidden)
		return
	}
	var req struct {
		DisplayName string `json:"displayName"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err := h.Service.UpdateDisplayName(r.Context(), id, req.DisplayName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "success"})
}

func (h *APIHandler) HandleDeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !h.authorizeUser(r, id) {
		authID, _ := r.Context().Value(userIDKey).(string)
		http.Error(w, fmt.Sprintf("Forbidden: authID='%s', id='%s'", authID, id), http.StatusForbidden)
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err := h.Service.DeleteUser(r.Context(), id, req.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	// Clear session cookie
	h.clearSessionCookie(w, r)

	WriteJSON(w, http.StatusOK, map[string]string{"message": "success"})
}

func (h *APIHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	h.clearSessionCookie(w, r)
	WriteJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

func (h *APIHandler) HandleGetCompetitionLeagues(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	userID := r.URL.Query().Get("user")
	season := r.URL.Query().Get("season")
	if !h.authorizeUser(r, userID) {
		authID, _ := r.Context().Value(userIDKey).(string)
		http.Error(w, fmt.Sprintf("Forbidden: authID='%s', userID='%s'", authID, userID), http.StatusForbidden)
		return
	}
	leagues, err := h.Service.GetCompetitionLeagues(r.Context(), id, userID, season)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, leagues)
}

func (h *APIHandler) HandleJoinLeagueByCode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	userID := r.URL.Query().Get("user")
	if !h.authorizeUser(r, userID) {
		authID, _ := r.Context().Value(userIDKey).(string)
		http.Error(w, fmt.Sprintf("Forbidden: authID='%s', userID='%s'", authID, userID), http.StatusForbidden)
		return
	}
	var req struct {
		JoinCode string `json:"joinCode"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	league, err := h.Service.JoinLeagueByCode(r.Context(), id, userID, req.JoinCode)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, league)
}

func (h *APIHandler) HandleGetPredictionLeague(w http.ResponseWriter, r *http.Request) {
	compId := r.PathValue("compId")
	leagueId := r.PathValue("leagueId")
	season := r.URL.Query().Get("season")

	authID, ok := r.Context().Value(userIDKey).(string)
	if !ok || authID == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	league, err := h.Service.GetPredictionLeague(r.Context(), compId, leagueId, season)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Authorize league access
	leagueJSON, err := json.Marshal(league)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var leagueCheck struct {
		ID     int  `json:"id"`
		Public bool `json:"public"`
		Users  []struct {
			UserID int `json:"userId"`
		} `json:"users"`
		UserIDs []int `json:"userIds"`
	}
	if err := json.Unmarshal(leagueJSON, &leagueCheck); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if !leagueCheck.Public {
		uid, _ := strconv.Atoi(authID)
		isMember := false
		for _, u := range leagueCheck.Users {
			if u.UserID == uid {
				isMember = true
				break
			}
		}
		for _, uID := range leagueCheck.UserIDs {
			if uID == uid {
				isMember = true
				break
			}
		}
		if !isMember {
			http.Error(w, "Forbidden: you are not a member of this private league", http.StatusForbidden)
			return
		}
	}

	WriteJSON(w, http.StatusOK, league)
}

func (h *APIHandler) HandlePutPredictionLeague(w http.ResponseWriter, r *http.Request) {
	compId := r.PathValue("compId")
	userID := r.URL.Query().Get("user")
	if !h.authorizeUser(r, userID) {
		authID, _ := r.Context().Value(userIDKey).(string)
		http.Error(w, fmt.Sprintf("Forbidden: authID='%s', userID='%s'", authID, userID), http.StatusForbidden)
		return
	}
	var league models.PredictionLeague

	if err := json.NewDecoder(r.Body).Decode(&league); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	created, err := h.Service.PutPredictionLeague(r.Context(), compId, userID, league)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, created)
}

func (h *APIHandler) HandleGetPredictions(w http.ResponseWriter, r *http.Request) {
	userId := r.PathValue("id")
	authID, ok := r.Context().Value(userIDKey).(string)
	if !ok || authID == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	compId := r.PathValue("compId")
	var req struct {
		MatchIDs []int `json:"matchIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	preds, err := h.Service.GetPredictions(r.Context(), userId, compId, req.MatchIDs)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// If requesting someone else's predictions, only allow predictions for matches that have already started (locked)
	if authID != userId {
		schedule, err := h.Service.GetMatchSchedule(r.Context(), compId)
		if err != nil {
			http.Error(w, "Failed to load match schedule for verification: "+err.Error(), http.StatusInternalServerError)
			return
		}

		lockedMatches := make(map[int]bool)
		for _, m := range schedule {
			isPredictable := (string(m.Status) == "SCHEDULED" || string(m.Status) == "TIMED" || string(m.Status) == "LINEUPS-READY") && m.StartTime.After(time.Now())
			if !isPredictable {
				lockedMatches[m.ID] = true
			}
		}

		var filteredPreds []models.Prediction
		for _, p := range preds {
			if lockedMatches[p.MatchID] {
				filteredPreds = append(filteredPreds, p)
			}
		}
		preds = filteredPreds
	}

	WriteJSON(w, http.StatusOK, preds)
}

func (h *APIHandler) HandlePutPrediction(w http.ResponseWriter, r *http.Request) {
	userId := r.PathValue("id")
	if !h.authorizeUser(r, userId) {
		authID, _ := r.Context().Value(userIDKey).(string)
		http.Error(w, fmt.Sprintf("Forbidden: authID='%s', userId='%s'", authID, userId), http.StatusForbidden)
		return
	}
	compId := r.PathValue("compId")
	matchIdStr := r.PathValue("matchId")
	matchId, err := strconv.Atoi(matchIdStr)
	if err != nil {
		http.Error(w, "invalid match id", http.StatusBadRequest)
		return
	}

	var pred models.Prediction
	if err := json.NewDecoder(r.Body).Decode(&pred); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	pred.MatchID = matchId
	pred.UserID, _ = strconv.Atoi(userId)

	created, err := h.Service.PutPrediction(r.Context(), userId, compId, pred)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, created)
}

func (h *APIHandler) HandleGetPowerups(w http.ResponseWriter, r *http.Request) {
	userId := r.PathValue("id")
	authID, ok := r.Context().Value(userIDKey).(string)
	if !ok || authID == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	compId := r.PathValue("compId")

	data, err := h.Service.GetPowerups(r.Context(), userId, compId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// If requesting someone else's powerups, mask powerups for matches that have not started yet (not locked)
	if authID != userId {
		schedule, err := h.Service.GetMatchSchedule(r.Context(), compId)
		if err != nil {
			http.Error(w, "Failed to load match schedule for verification: "+err.Error(), http.StatusInternalServerError)
			return
		}

		lockedMatches := make(map[int]bool)
		for _, m := range schedule {
			isPredictable := (string(m.Status) == "SCHEDULED" || string(m.Status) == "TIMED" || string(m.Status) == "LINEUPS-READY") && m.StartTime.After(time.Now())
			if !isPredictable {
				lockedMatches[m.ID] = true
			}
		}

		if data != nil && len(data.Matchdays) > 0 {
			var filteredMatchdays []models.MatchdayPowerups
			for _, md := range data.Matchdays {
				filteredMd := models.MatchdayPowerups{
					MatchdayNumber: md.MatchdayNumber,
				}
				if md.DoubleScorerMatchId > 0 && lockedMatches[md.DoubleScorerMatchId] {
					filteredMd.DoubleScorerMatchId = md.DoubleScorerMatchId
					filteredMd.DoubleScorerId = md.DoubleScorerId
				}
				if md.TripleScoreMatchId > 0 && lockedMatches[md.TripleScoreMatchId] {
					filteredMd.TripleScoreMatchId = md.TripleScoreMatchId
				}
				if md.ReversalMatchId > 0 && lockedMatches[md.ReversalMatchId] {
					filteredMd.ReversalMatchId = md.ReversalMatchId
				}
				filteredMatchdays = append(filteredMatchdays, filteredMd)
			}
			data.Matchdays = filteredMatchdays
		}
	}

	WriteJSON(w, http.StatusOK, data)
}

func (h *APIHandler) HandlePutPowerups(w http.ResponseWriter, r *http.Request) {
	userId := r.PathValue("id")
	if !h.authorizeUser(r, userId) {
		authID, _ := r.Context().Value(userIDKey).(string)
		http.Error(w, fmt.Sprintf("Forbidden: authID='%s', userId='%s'", authID, userId), http.StatusForbidden)
		return
	}
	compId := r.PathValue("compId")

	var req models.PowerupsData
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	data, err := h.Service.PutPowerups(r.Context(), userId, compId, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, data)
}

func (h *APIHandler) HandleGetScoringSystem(w http.ResponseWriter, r *http.Request) {
	system, err := h.Service.GetScoringSystem(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, system)
}

func (h *APIHandler) HandleGetTeamDetails(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid team ID", http.StatusBadRequest)
		return
	}
	team, err := h.Service.GetTeamDetails(r.Context(), id, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, team)
}

func (h *APIHandler) HandleAdminLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	adminUser := os.Getenv("ADMIN_USERNAME")
	if adminUser == "" {
		adminUser = "admin"
	}
	adminPass := os.Getenv("ADMIN_PASSWORD")
	if adminPass == "" {
		adminPass = "admin123"
	}

	if req.Username != adminUser || req.Password != adminPass {
		http.Error(w, "invalid admin credentials", http.StatusUnauthorized)
		return
	}

	expiration := time.Now().Add(24 * time.Hour)
	tokenPayload := fmt.Sprintf("admin:%d", expiration.Unix())
	encryptedToken, err := h.SessionEncryptor.Encrypt(tokenPayload)
	if err != nil {
		http.Error(w, "failed to generate admin token", http.StatusInternalServerError)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{
		"token":    encryptedToken,
		"username": req.Username,
	})
}

func (h *APIHandler) HandleGetAvailableCompetitions(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdmin(r) {
		http.Error(w, "Forbidden: invalid admin token", http.StatusForbidden)
		return
	}
	comps, err := h.Service.GetAllAvailableCompetitions(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, comps)
}

func (h *APIHandler) HandleAddCompetition(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdmin(r) {
		http.Error(w, "Forbidden: invalid admin token", http.StatusForbidden)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" {
		http.Error(w, "bad request: id is required", http.StatusBadRequest)
		return
	}
	comp, err := h.Service.AddCompetition(r.Context(), req.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, comp)
}

func (h *APIHandler) HandleGetAdminCompetitionDetail(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdmin(r) {
		http.Error(w, "Forbidden: invalid admin token", http.StatusForbidden)
		return
	}
	compId := r.PathValue("compId")
	comp, err := h.Service.GetCompetitionDetail(r.Context(), compId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, comp)
}

func (h *APIHandler) HandleAdminDeleteCompetition(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdmin(r) {
		http.Error(w, "Forbidden: invalid admin token", http.StatusForbidden)
		return
	}
	compId := r.PathValue("compId")
	if err := h.Service.DeleteCompetition(r.Context(), compId); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{
		"message":       "competition deleted successfully",
		"competitionId": compId,
	})
}

func (h *APIHandler) HandleGetStats(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdmin(r) {
		http.Error(w, "Forbidden: invalid admin token", http.StatusForbidden)
		return
	}
	stats := h.Service.GetStats(r.Context())
	WriteJSON(w, http.StatusOK, stats)
}

func (h *APIHandler) HandleGetAdminUsers(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdmin(r) {
		http.Error(w, "Forbidden: invalid admin token", http.StatusForbidden)
		return
	}
	users, err := h.Service.GetAdminUserList(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, users)
}

func (h *APIHandler) HandleAdminDeleteUser(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdmin(r) {
		http.Error(w, "Forbidden: invalid admin token", http.StatusForbidden)
		return
	}
	id := r.PathValue("id")
	if err := h.Service.AdminDeleteUser(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "user deleted successfully"})
}

func (h *APIHandler) HandleAdminUpdateDisplayName(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeAdmin(r) {
		http.Error(w, "Forbidden: invalid admin token", http.StatusForbidden)
		return
	}
	id := r.PathValue("id")
	var req struct {
		DisplayName string `json:"displayName"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.DisplayName == "" {
		http.Error(w, "bad request: displayName is required", http.StatusBadRequest)
		return
	}
	if err := h.Service.AdminUpdateDisplayName(r.Context(), id, req.DisplayName); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "display name updated successfully"})
}

func isOriginAllowed(origin string) bool {
	if origin == "" {
		return false
	}
	lowerOrigin := strings.TrimRight(strings.ToLower(strings.TrimSpace(origin)), "/")

	rawAllowed := strings.TrimSpace(os.Getenv("ALLOWED_ORIGINS"))
	if rawAllowed == "" {
		return lowerOrigin == "https://predict-ball.eu" ||
			lowerOrigin == "https://www.predict-ball.eu" ||
			lowerOrigin == "http://localhost:4200"
	}

	for _, allowed := range strings.Split(rawAllowed, ",") {
		normalized := strings.TrimRight(strings.ToLower(strings.TrimSpace(allowed)), "/")
		if normalized != "" && lowerOrigin == normalized {
			return true
		}
	}
	return false
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		if isOriginAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept, Origin, X-Requested-With, Accept-Encoding, X-CSRF-Token, X-Admin-Token, X-Test-Token")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		// Handle preflight requests, which are sent by the browser before the actual request.
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (h *APIHandler) HandleGetCasualMatches(w http.ResponseWriter, r *http.Request) {
	compId := r.PathValue("compId")
	if compId == "" {
		http.Error(w, "Competition ID required", http.StatusBadRequest)
		return
	}

	season := r.URL.Query().Get("season")
	casualIDs, byMatchday, err := h.Service.GetCasualMatchIDs(r.Context(), compId, season)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"casualMatchIds": casualIDs,
		"byMatchday":     byMatchday,
	})
}

func (h *APIHandler) HandleGenerateCasualMatches(w http.ResponseWriter, r *http.Request) {
	compId := r.PathValue("compId")
	if compId == "" {
		http.Error(w, "Competition ID required", http.StatusBadRequest)
		return
	}

	season := r.URL.Query().Get("season")
	casualIDs, byMatchday, err := h.Service.GenerateCasualMatches(r.Context(), compId, season)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"casualMatchIds": casualIDs,
		"byMatchday":     byMatchday,
	})
}

func (h *APIHandler) HandleInitCasualLeague(w http.ResponseWriter, r *http.Request) {
	compId := r.PathValue("compId")
	if compId == "" {
		http.Error(w, "Competition ID required", http.StatusBadRequest)
		return
	}

	err := h.Service.InitGlobalCasualLeague(r.Context(), compId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Global Casual League initialized successfully"})
}

func (h *APIHandler) HandleUpdateLeagueViewPreference(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("id")
	authID, ok := r.Context().Value(userIDKey).(string)
	if !ok || authID != userID {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		LeagueID       string `json:"leagueId"`
		ViewOnlyCasual bool   `json:"viewOnlyCasual"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	err := h.Service.UpdateUserLeagueViewPreference(r.Context(), userID, req.LeagueID, req.ViewOnlyCasual)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Preference updated successfully"})
}

func RegisterRoutes(mux *http.ServeMux, h *APIHandler) http.Handler {
	mux.HandleFunc("GET /competition/{id}/match-schedule", h.HandleGetMatchSchedule)
	mux.HandleFunc("GET /match-details/{id}", h.HandleGetMatchDetails)
	mux.HandleFunc("GET /competition/{compId}/match/{matchId}", h.HandleGetMatch)

	mux.HandleFunc("GET /competitions", h.HandleGetCompetitions)
	mux.HandleFunc("GET /competition/{id}", h.HandleGetCompetition)

	mux.HandleFunc("GET /basketball/competitions", h.HandleGetBasketballCompetitions)
	mux.HandleFunc("GET /basketball/competitions/{compId}/games", h.HandleGetBasketballGames)

	mux.HandleFunc("GET /user/{id}", h.HandleGetUser)
	mux.HandleFunc("GET /user/{id}/leagues", h.HandleGetUserLeagues)
	mux.HandleFunc("PUT /user", h.HandlePutUser)
	mux.HandleFunc("PUT /user/{id}/password", h.HandleChangePassword)
	mux.HandleFunc("PUT /user/{id}/display-name", h.HandleUpdateDisplayName)
	mux.HandleFunc("PUT /user/{id}/league-preferences", h.HandleUpdateLeagueViewPreference)
	mux.HandleFunc("POST /user/{id}/delete", h.HandleDeleteUser)
	mux.HandleFunc("POST /user/authenticate", h.HandleAuthenticateUser)
	mux.HandleFunc("POST /user/logout", h.HandleLogout)

	mux.HandleFunc("GET /competition/{compId}/league/{leagueId}", h.HandleGetPredictionLeague)
	mux.HandleFunc("PUT /competition/{compId}/league", h.HandlePutPredictionLeague)
	mux.HandleFunc("GET /competition/{id}/get-leagues", h.HandleGetCompetitionLeagues)
	mux.HandleFunc("PUT /competition/{id}/join-by-code", h.HandleJoinLeagueByCode)
	mux.HandleFunc("PUT /join/{id}", h.HandleJoinGlobalLeague)
	mux.HandleFunc("GET /competition/{compId}/casual-matches", h.HandleGetCasualMatches)

	mux.HandleFunc("POST /user/{id}/competition/{compId}/predictions", h.HandleGetPredictions)
	mux.HandleFunc("PUT /user/{id}/competition/{compId}/prediction/{matchId}", h.HandlePutPrediction)

	mux.HandleFunc("GET /user/{id}/competition/{compId}/powerups", h.HandleGetPowerups)
	mux.HandleFunc("PUT /user/{id}/competition/{compId}/powerups", h.HandlePutPowerups)

	mux.HandleFunc("GET /scoring-system", h.HandleGetScoringSystem)
	mux.HandleFunc("GET /team-details/{id}", h.HandleGetTeamDetails)

	mux.HandleFunc("POST /admin/login", h.HandleAdminLogin)
	mux.HandleFunc("GET /admin/available-competitions", h.HandleGetAvailableCompetitions)
	mux.HandleFunc("POST /admin/competition/add", h.HandleAddCompetition)
	mux.HandleFunc("GET /admin/competition/{compId}", h.HandleGetAdminCompetitionDetail)
	mux.HandleFunc("POST /admin/competition/{compId}/season/{season}/retire", h.HandleRetireSeason)
	mux.HandleFunc("POST /admin/competition/{compId}/retire-season", h.HandleRetireSeason)
	mux.HandleFunc("POST /admin/competition/{compId}/delete", h.HandleAdminDeleteCompetition)
	mux.HandleFunc("DELETE /admin/competition/{compId}", h.HandleAdminDeleteCompetition)
	mux.HandleFunc("POST /admin/competition/{compId}/generate-casual-matches", h.HandleGenerateCasualMatches)
	mux.HandleFunc("POST /admin/competition/{compId}/init-casual-league", h.HandleInitCasualLeague)

	mux.HandleFunc("GET /admin/stats", h.HandleGetStats)
	mux.HandleFunc("GET /admin/users", h.HandleGetAdminUsers)
	mux.HandleFunc("DELETE /admin/user/{id}", h.HandleAdminDeleteUser)
	mux.HandleFunc("POST /admin/user/{id}/delete", h.HandleAdminDeleteUser)
	mux.HandleFunc("PUT /admin/user/{id}/display-name", h.HandleAdminUpdateDisplayName)

	if h.TestDataConfig.Enabled {
		h.registerTestDataRoutes(mux)
	}

	return corsMiddleware(h.AuthMiddleware(mux))
}
