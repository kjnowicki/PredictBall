package handlers

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"predictball_api/services"
	"strconv"
	"strings"
)

type TestDataAPIConfig struct {
	Enabled bool
	AppEnv  string
	Token   string
}

var allowedTestDataEnvs = map[string]bool{
	"test":        true,
	"local":       true,
	"development": true,
	"dev":         true,
}

func isTruthyEnvVal(val string) bool {
	v := strings.ToLower(strings.TrimSpace(val))
	return v == "true" || v == "1" || v == "yes"
}

func isProductionOrigin(rawOrigin string) bool {
	trimmed := strings.TrimSpace(rawOrigin)
	if trimmed == "" {
		return false
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Hostname() == "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "predict-ball.eu" || host == "www.predict-ball.eu"
}

func LoadTestDataAPIConfigFromEnv() (TestDataAPIConfig, error) {
	appEnv := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	enabled := isTruthyEnvVal(os.Getenv("ENABLE_TEST_DATA_API"))

	if !enabled {
		return TestDataAPIConfig{
			Enabled: false,
			AppEnv:  appEnv,
		}, nil
	}

	if appEnv == "" {
		return TestDataAPIConfig{}, fmt.Errorf("REFUSING TO START: ENABLE_TEST_DATA_API=true requires explicit non-production APP_ENV (allowed: test, local, development, dev)")
	}
	if !allowedTestDataEnvs[appEnv] {
		return TestDataAPIConfig{}, fmt.Errorf("REFUSING TO START: ENABLE_TEST_DATA_API=true is forbidden when APP_ENV=%q (allowed: test, local, development, dev)", appEnv)
	}

	for _, envKey := range []string{"GO_ENV", "ENVIRONMENT"} {
		v := strings.ToLower(strings.TrimSpace(os.Getenv(envKey)))
		if v == "prod" || v == "production" || v == "live" {
			return TestDataAPIConfig{}, fmt.Errorf("REFUSING TO START: ENABLE_TEST_DATA_API=true is forbidden when %s=%q", envKey, v)
		}
	}

	rawAllowedOrigins := strings.TrimSpace(os.Getenv("ALLOWED_ORIGINS"))
	if rawAllowedOrigins != "" {
		for _, origin := range strings.Split(rawAllowedOrigins, ",") {
			if isProductionOrigin(origin) {
				return TestDataAPIConfig{}, fmt.Errorf("REFUSING TO START: ENABLE_TEST_DATA_API=true is forbidden when ALLOWED_ORIGINS includes production origin %q", strings.TrimSpace(origin))
			}
		}
	}

	token := strings.TrimSpace(os.Getenv("TEST_DATA_TOKEN"))
	if token == "" {
		token = strings.TrimSpace(os.Getenv("ADMIN_TOKEN"))
	}
	if token == "" {
		return TestDataAPIConfig{}, fmt.Errorf("REFUSING TO START: ENABLE_TEST_DATA_API=true requires TEST_DATA_TOKEN (or ADMIN_TOKEN) to be configured")
	}

	return TestDataAPIConfig{
		Enabled: true,
		AppEnv:  appEnv,
		Token:   token,
	}, nil
}

func ValidateTestDataAPIConfig(cfg TestDataAPIConfig) error {
	if !cfg.Enabled {
		return nil
	}
	env := strings.ToLower(strings.TrimSpace(cfg.AppEnv))
	if !allowedTestDataEnvs[env] {
		return fmt.Errorf("invalid test data API environment %q", cfg.AppEnv)
	}
	if strings.TrimSpace(cfg.Token) == "" {
		return fmt.Errorf("test data API requires a non-empty shared secret token")
	}
	return nil
}

func isTestDataPath(path string) bool {
	return path == "/api/test" || strings.HasPrefix(path, "/api/test/") ||
		path == "/test" || strings.HasPrefix(path, "/test/")
}

func (h *APIHandler) authorizeTestData(r *http.Request) bool {
	if !h.TestDataConfig.Enabled || h.TestDataConfig.Token == "" {
		return false
	}

	reqToken := strings.TrimSpace(r.Header.Get("X-Test-Token"))
	if reqToken == "" {
		reqToken = strings.TrimSpace(r.Header.Get("X-Admin-Token"))
	}
	if reqToken == "" {
		auth := strings.TrimSpace(r.Header.Get("Authorization"))
		if strings.HasPrefix(auth, "Bearer ") {
			reqToken = strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		}
	}
	if reqToken == "" {
		return false
	}

	expected := []byte(h.TestDataConfig.Token)
	actual := []byte(reqToken)
	if len(expected) != len(actual) {
		return false
	}
	return subtle.ConstantTimeCompare(expected, actual) == 1
}

func (h *APIHandler) registerTestDataRoutes(mux *http.ServeMux) {
	if !h.TestDataConfig.Enabled {
		return
	}

	// Register under both /api/test/... (direct API access) and /test/... (dev proxy stripped /api prefix).
	for _, prefix := range []string{"/api/test", "/test"} {
		mux.HandleFunc("POST "+prefix+"/competitions/{code}/matches", h.HandleTestUpsertMatches)
		mux.HandleFunc("POST "+prefix+"/matches", h.HandleTestUpsertMatches)
		mux.HandleFunc("PATCH "+prefix+"/matches/{id}", h.HandleTestPatchMatch)
		mux.HandleFunc("POST "+prefix+"/scoring/recalculate", h.HandleTestRecalculateScoring)
		mux.HandleFunc("POST "+prefix+"/reset", h.HandleTestReset)
		mux.HandleFunc("POST "+prefix+"/seed", h.HandleTestSeed)
		mux.HandleFunc("GET "+prefix+"/state", h.HandleTestState)
	}
}

func (h *APIHandler) getTestDataService(w http.ResponseWriter, r *http.Request) (services.TestDataService, bool) {
	if !h.TestDataConfig.Enabled {
		http.NotFound(w, r)
		return nil, false
	}
	if !h.authorizeTestData(r) {
		http.Error(w, "Unauthorized: invalid or missing test token", http.StatusUnauthorized)
		return nil, false
	}
	testSvc, ok := h.Service.(services.TestDataService)
	if !ok {
		http.Error(w, "Test data service not supported by active backend", http.StatusNotImplemented)
		return nil, false
	}
	return testSvc, true
}

func writeTestDataError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrTestInvalidInput):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, services.ErrTestNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, services.ErrTestDisabled):
		http.Error(w, err.Error(), http.StatusNotFound)
	default:
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func decodeOptionalJSON(body io.Reader, target any) error {
	if body == nil {
		return nil
	}
	raw, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil
	}
	return json.Unmarshal(raw, target)
}

func (h *APIHandler) HandleTestUpsertMatches(w http.ResponseWriter, r *http.Request) {
	testSvc, ok := h.getTestDataService(w, r)
	if !ok {
		return
	}

	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		http.Error(w, "request body is required", http.StatusBadRequest)
		return
	}

	var req services.TestUpsertMatchesRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		http.Error(w, "invalid JSON payload: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Allow single-match flat payload shorthand (e.g. {"id": 990001, "matchday": 17, ...})
	if len(req.Matches) == 0 && req.Match == nil && req.CurrentMatchday == nil {
		var single services.TestMatchInput
		if err := json.Unmarshal(raw, &single); err == nil && single.ID > 0 {
			req.Matches = []services.TestMatchInput{single}
		}
	}

	if pathCode := strings.TrimSpace(r.PathValue("code")); pathCode != "" {
		req.CompetitionCode = pathCode
	}

	resp, err := testSvc.UpsertTestMatches(r.Context(), req)
	if err != nil {
		writeTestDataError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, resp)
}

func (h *APIHandler) HandleTestPatchMatch(w http.ResponseWriter, r *http.Request) {
	testSvc, ok := h.getTestDataService(w, r)
	if !ok {
		return
	}

	matchID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || matchID <= 0 {
		http.Error(w, "invalid match id", http.StatusBadRequest)
		return
	}

	var req services.TestPatchMatchRequest
	if err := decodeOptionalJSON(r.Body, &req); err != nil {
		http.Error(w, "invalid JSON payload: "+err.Error(), http.StatusBadRequest)
		return
	}
	if req.CompetitionCode == "" {
		req.CompetitionCode = strings.TrimSpace(r.URL.Query().Get("competitionCode"))
	}

	resp, err := testSvc.PatchTestMatch(r.Context(), matchID, req)
	if err != nil {
		writeTestDataError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, resp)
}

func (h *APIHandler) HandleTestRecalculateScoring(w http.ResponseWriter, r *http.Request) {
	testSvc, ok := h.getTestDataService(w, r)
	if !ok {
		return
	}

	var req struct {
		CompetitionCode  string   `json:"competitionCode,omitempty"`
		CompetitionCodes []string `json:"competitionCodes,omitempty"`
	}
	if err := decodeOptionalJSON(r.Body, &req); err != nil {
		http.Error(w, "invalid JSON payload: "+err.Error(), http.StatusBadRequest)
		return
	}

	codes := append([]string{}, req.CompetitionCodes...)
	if strings.TrimSpace(req.CompetitionCode) != "" {
		codes = append(codes, strings.TrimSpace(req.CompetitionCode))
	}

	processed, err := testSvc.RecalculateScoring(r.Context(), codes...)
	if err != nil {
		writeTestDataError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{
		"message":               "scoring recalculated",
		"competitionsProcessed": processed,
	})
}

func (h *APIHandler) HandleTestReset(w http.ResponseWriter, r *http.Request) {
	testSvc, ok := h.getTestDataService(w, r)
	if !ok {
		return
	}

	var req services.TestResetRequest
	if err := decodeOptionalJSON(r.Body, &req); err != nil {
		http.Error(w, "invalid JSON payload: "+err.Error(), http.StatusBadRequest)
		return
	}

	resp, err := testSvc.ResetTestData(r.Context(), req)
	if err != nil {
		writeTestDataError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, resp)
}

func (h *APIHandler) HandleTestSeed(w http.ResponseWriter, r *http.Request) {
	testSvc, ok := h.getTestDataService(w, r)
	if !ok {
		return
	}

	var req services.TestSeedRequest
	if err := decodeOptionalJSON(r.Body, &req); err != nil {
		http.Error(w, "invalid JSON payload: "+err.Error(), http.StatusBadRequest)
		return
	}

	resp, err := testSvc.SeedTestData(r.Context(), req)
	if err != nil {
		writeTestDataError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, resp)
}

func (h *APIHandler) HandleTestState(w http.ResponseWriter, r *http.Request) {
	testSvc, ok := h.getTestDataService(w, r)
	if !ok {
		return
	}

	state, err := testSvc.GetTestDataState(r.Context())
	if err != nil {
		writeTestDataError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, state)
}
