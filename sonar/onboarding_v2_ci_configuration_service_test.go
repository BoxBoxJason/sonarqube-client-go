package sonar

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testCiRunID = "6f1c9a52-3c1e-4b8e-9d0e-0a6a8f1d2c3b"

func TestOnboardingService_GetCiConfigurationCapabilities(t *testing.T) {
	// Payload captured from a live SonarQube Community Build 26.12 instance.
	response := `{"providers":["GITLAB","GITHUB"],"runs":false,"status":true}`
	server := newTestServer(t, mockHandlerWithParams(t, http.MethodGet, "/v2/onboarding/ci-configuration/capabilities",
		http.StatusOK, map[string]string{"organizationKey": "org"}, response))
	client := newTestClient(t, server.url())

	result, resp, err := client.V2.Onboarding.GetCiConfigurationCapabilities(context.Background(), &OnboardingCiConfigurationOptions{OrganizationKey: "org"})
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, &OnboardingCiConfigurationCapabilities{Status: true, Providers: []string{"GITLAB", "GITHUB"}}, result)
}

func TestOnboardingService_GetCiConfigurationStatus(t *testing.T) {
	// Payload captured from a live SonarQube Community Build 26.12 instance.
	response := `{"projects":[{"mergeRequestUrl":null,"projectKey":"p1","provider":null,"state":"UNKNOWN","stateSince":null},` +
		`{"mergeRequestUrl":"https://gitlab.example.com/g/r/-/merge_requests/1","projectKey":"p2","provider":"GITLAB",` +
		`"state":"OPEN","stateSince":"2026-12-01T10:00:00Z"}]}`
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v2/onboarding/ci-configuration/status", r.URL.Path)
		assert.Equal(t, []string{"p1", "p2"}, r.URL.Query()["projectKeys"])
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, response)
	})
	client := newTestClient(t, server.url())

	result, _, err := client.V2.Onboarding.GetCiConfigurationStatus(context.Background(), &OnboardingGetCiConfigurationStatusOptions{ProjectKeys: []string{"p1", "p2"}})
	require.NoError(t, err)
	assert.Equal(t, &OnboardingCiConfigurationStatusResponse{Projects: []OnboardingCiConfigurationProjectStatus{
		{ProjectKey: "p1", State: "UNKNOWN"},
		{
			ProjectKey: "p2", Provider: "GITLAB", State: "OPEN",
			MergeRequestUrl: "https://gitlab.example.com/g/r/-/merge_requests/1", StateSince: "2026-12-01T10:00:00Z",
		},
	}}, result)
}

func TestOnboardingService_GetCiConfigurationStatus_ValidationError(t *testing.T) {
	client := newLocalhostClient(t)

	_, _, err := client.V2.Onboarding.GetCiConfigurationStatus(context.Background(), nil)
	require.Error(t, err)

	_, _, err = client.V2.Onboarding.GetCiConfigurationStatus(context.Background(), &OnboardingGetCiConfigurationStatusOptions{})
	require.Error(t, err)
}

// ciRunPayload follows the CiConfigurationRun schema of the 26.12 OpenAPI
// specification: SonarQube Server keeps the runs feature flag off, so no live
// payload can be captured.
const ciRunPayload = `{"id":"` + testCiRunID + `","provider":"GITLAB","dopSettingKey":"gitlab","dryRun":true,` +
	`"status":"COMPLETED","createdAt":"2026-12-01T10:00:00Z","startedAt":"2026-12-01T10:00:01Z",` +
	`"finishedAt":"2026-12-01T10:00:05Z","createdBy":"admin",` +
	`"counts":{"total":3,"queued":0,"running":0,"opened":0,"wouldOpen":1,"skipped":1,"failed":1},` +
	`"skippedByReason":{"ALREADY_CONFIGURED":1},"error":null}`

func expectedCiRun() OnboardingCiConfigurationRun {
	return OnboardingCiConfigurationRun{
		Id: testCiRunID, Provider: "GITLAB", DopSettingKey: "gitlab", DryRun: true, Status: "COMPLETED",
		CreatedAt: "2026-12-01T10:00:00Z", StartedAt: "2026-12-01T10:00:01Z", FinishedAt: "2026-12-01T10:00:05Z",
		CreatedBy:       "admin",
		Counts:          OnboardingCiRunCounts{Total: 3, WouldOpen: 1, Skipped: 1, Failed: 1},
		SkippedByReason: map[string]int32{"ALREADY_CONFIGURED": 1},
	}
}

func TestOnboardingService_ListCiConfigurationRuns(t *testing.T) {
	server := newTestServer(t, mockHandlerWithParams(t, http.MethodGet, "/v2/onboarding/ci-configuration/runs",
		http.StatusOK, map[string]string{"pageSize": "5"}, `{"runs":[`+ciRunPayload+`]}`))
	client := newTestClient(t, server.url())

	result, _, err := client.V2.Onboarding.ListCiConfigurationRuns(context.Background(), &OnboardingListCiConfigurationRunsOptions{PageSize: 5})
	require.NoError(t, err)
	assert.Equal(t, &OnboardingCiConfigurationRunsResponse{Runs: []OnboardingCiConfigurationRun{expectedCiRun()}}, result)
}

func TestOnboardingService_ListCiConfigurationRuns_ValidationError(t *testing.T) {
	client := newLocalhostClient(t)

	_, _, err := client.V2.Onboarding.ListCiConfigurationRuns(context.Background(), &OnboardingListCiConfigurationRunsOptions{PageSize: 51})
	require.Error(t, err)
}

func TestOnboardingService_ListCiConfigurationRuns_NotAvailable(t *testing.T) {
	// Response of SonarQube Server 26.12, where the runs feature flag is off.
	server := newTestServer(t, mockHandler(t, http.MethodGet, "/v2/onboarding/ci-configuration/runs",
		http.StatusNotFound, `{"message":"CI configuration runs are not available"}`))
	client := newTestClient(t, server.url())

	_, resp, err := client.V2.Onboarding.ListCiConfigurationRuns(context.Background(), nil)
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Contains(t, err.Error(), "CI configuration runs are not available")
}

func TestOnboardingService_GetCiConfigurationRun(t *testing.T) {
	server := newTestServer(t, mockHandlerWithParams(t, http.MethodGet, "/v2/onboarding/ci-configuration/runs/"+testCiRunID,
		http.StatusOK, map[string]string{"organizationKey": "org"}, ciRunPayload))
	client := newTestClient(t, server.url())

	result, _, err := client.V2.Onboarding.GetCiConfigurationRun(context.Background(), &OnboardingCiConfigurationRunOptions{Id: testCiRunID, OrganizationKey: "org"})
	require.NoError(t, err)

	expected := expectedCiRun()
	assert.Equal(t, &expected, result)
}

func TestOnboardingService_CancelCiConfigurationRun(t *testing.T) {
	server := newTestServer(t, mockEmptyHandler(t, http.MethodPost, "/v2/onboarding/ci-configuration/runs/"+testCiRunID+"/cancel", http.StatusOK))
	client := newTestClient(t, server.url())

	resp, err := client.V2.Onboarding.CancelCiConfigurationRun(context.Background(), &OnboardingCiConfigurationRunOptions{Id: testCiRunID})
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestOnboardingService_ListCiConfigurationRunItems(t *testing.T) {
	// Payload follows the CiConfigurationItemsResponse schema of the 26.12 OpenAPI specification.
	response := `{"items":[{"repository":"group/repo","projectKey":"repo","status":"SKIPPED",` +
		`"skipReason":"ALREADY_CONFIGURED","mergeRequestUrl":null,"error":null}],` +
		`"page":{"pageIndex":2,"pageSize":10,"total":11}}`
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v2/onboarding/ci-configuration/runs/"+testCiRunID+"/items", r.URL.Path)
		assert.Equal(t, []string{"SKIPPED", "FAILED"}, r.URL.Query()["status"])
		assert.Equal(t, "2", r.URL.Query().Get("pageIndex"))
		assert.Equal(t, "10", r.URL.Query().Get("pageSize"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, response)
	})
	client := newTestClient(t, server.url())

	result, _, err := client.V2.Onboarding.ListCiConfigurationRunItems(context.Background(), &OnboardingListCiConfigurationRunItemsOptions{
		Id: testCiRunID, Status: []string{"SKIPPED", "FAILED"}, PageIndex: 2, PageSize: 10,
	})
	require.NoError(t, err)
	assert.Equal(t, &OnboardingCiConfigurationItemsResponse{
		Items: []OnboardingCiConfigurationItem{{Repository: "group/repo", ProjectKey: "repo", Status: "SKIPPED", SkipReason: "ALREADY_CONFIGURED"}},
		Page:  OnboardingCiConfigurationPage{PageIndex: 2, PageSize: 10, Total: 11},
	}, result)
}

func TestOnboardingService_CiConfigurationRun_ValidationError(t *testing.T) {
	client := newLocalhostClient(t)
	ctx := context.Background()

	_, _, err := client.V2.Onboarding.GetCiConfigurationRun(ctx, nil)
	require.Error(t, err)

	_, _, err = client.V2.Onboarding.GetCiConfigurationRun(ctx, &OnboardingCiConfigurationRunOptions{})
	require.Error(t, err)

	_, err = client.V2.Onboarding.CancelCiConfigurationRun(ctx, &OnboardingCiConfigurationRunOptions{})
	require.Error(t, err)

	tests := map[string]*OnboardingListCiConfigurationRunItemsOptions{
		"nil":            nil,
		"missing Id":     {},
		"invalid Status": {Id: testCiRunID, Status: []string{"DONE"}},
		"PageIndex":      {Id: testCiRunID, PageIndex: -1},
		"PageSize":       {Id: testCiRunID, PageSize: 501},
	}
	for name, opt := range tests {
		t.Run(name, func(t *testing.T) {
			_, _, err := client.V2.Onboarding.ListCiConfigurationRunItems(ctx, opt)
			require.Error(t, err)
		})
	}
}

func TestOnboardingService_CreateCiConfigurationRun(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v2/onboarding/ci-configuration/runs", r.URL.Path)
		assert.Equal(t, "org", r.URL.Query().Get("organizationKey"))

		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		// The server rejects unknown properties, so the organization key must not leak into the body.
		assert.JSONEq(t, `{"provider":"GITLAB","dopSettingKey":"gitlab",`+
			`"selection":{"projectKeys":["p1"]},`+
			`"options":{"triggerOn":"MR","skipAnalyzedProjects":true},`+
			`"dryRun":true,"credential":{"type":"PERSONAL_ACCESS_TOKEN","token":"secret"}}`, string(body))

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"`+testCiRunID+`","status":"QUEUED"}`)
	})
	client := newTestClient(t, server.url())

	result, _, err := client.V2.Onboarding.CreateCiConfigurationRun(context.Background(), &OnboardingCreateCiConfigurationRunOptions{
		OrganizationKey: "org",
		Provider:        "GITLAB",
		DopSettingKey:   "gitlab",
		Selection:       OnboardingCiRunSelection{ProjectKeys: []string{"p1"}},
		Options:         &OnboardingCiRunOptions{TriggerOn: "MR", SkipAnalyzedProjects: true},
		DryRun:          true,
		Credential:      OnboardingCiCredential{Type: "PERSONAL_ACCESS_TOKEN", Token: "secret"},
	})
	require.NoError(t, err)
	assert.Equal(t, &OnboardingCreateCiConfigurationRunResponse{Id: testCiRunID, Status: "QUEUED"}, result)
}

func TestOnboardingService_CreateCiConfigurationRun_ValidationError(t *testing.T) {
	client := newLocalhostClient(t)
	credential := OnboardingCiCredential{Type: "PERSONAL_ACCESS_TOKEN", Token: "secret"}

	tests := map[string]*OnboardingCreateCiConfigurationRunOptions{
		"nil":                     nil,
		"missing Provider":        {Credential: credential},
		"invalid Provider":        {Provider: "BITBUCKET", Credential: credential},
		"missing Credential.Type": {Provider: "GITHUB", Credential: OnboardingCiCredential{Token: "secret"}},
		"invalid Credential.Type": {Provider: "GITHUB", Credential: OnboardingCiCredential{Type: "OAUTH", Token: "secret"}},
		"missing Credential.Token": {
			Provider: "GITHUB", Credential: OnboardingCiCredential{Type: "PERSONAL_ACCESS_TOKEN"},
		},
		"invalid Options.TriggerOn": {
			Provider: "GITHUB", Credential: credential, Options: &OnboardingCiRunOptions{TriggerOn: "ALWAYS"},
		},
	}
	for name, opt := range tests {
		t.Run(name, func(t *testing.T) {
			_, _, err := client.V2.Onboarding.CreateCiConfigurationRun(context.Background(), opt)
			require.Error(t, err)
		})
	}
}
