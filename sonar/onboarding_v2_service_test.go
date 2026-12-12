package sonar

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOnboardingService_GetOverview(t *testing.T) {
	server := newTestServer(t, mockHandler(t, http.MethodGet, "/v2/onboarding/overview", http.StatusOK, map[string]any{}))
	client := newTestClient(t, server.url())

	result, resp, err := client.V2.Onboarding.GetOverview(context.Background(), &OnboardingGetOverviewOptions{})
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.NotNil(t, result)
}

func TestOnboardingService_GetProjects(t *testing.T) {
	server := newTestServer(t, mockHandler(t, http.MethodGet, "/v2/onboarding/projects", http.StatusOK, map[string]any{}))
	client := newTestClient(t, server.url())

	result, resp, err := client.V2.Onboarding.GetProjects(context.Background(), &OnboardingGetProjectsOptions{})
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.NotNil(t, result)
}

func TestOnboardingService_GetProjects_ValidationError(t *testing.T) {
	client := newLocalhostClient(t)

	_, _, err := client.V2.Onboarding.GetProjects(context.Background(), nil)
	require.Error(t, err)
}

func TestOnboardingService_GetStatistics(t *testing.T) {
	server := newTestServer(t, mockHandler(t, http.MethodGet, "/v2/onboarding/statistics", http.StatusOK, map[string]any{}))
	client := newTestClient(t, server.url())

	result, resp, err := client.V2.Onboarding.GetStatistics(context.Background(), &OnboardingGetStatisticsOptions{})
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.NotNil(t, result)
}

func TestOnboardingService_GetOverview_Enterprise(t *testing.T) {
	// Payload captured from a live SonarQube Community Build 26.12 instance.
	response := `{"coverage":{"organizationsTotal":1,"organizationsUnavailable":0},"progressPct":0.0,` +
		`"steps":{"devopsPlatforms":{"byPlatform":[{"count":1,"percentage":100.0,"platform":"GITLAB"}],"configured":1,"total":1},` +
		`"projects":{"analyzed":1,"analyzedByMode":{"ci":1,"automatic":0},"notImported":null,"notScanned":0,"percent":null,"total":null},` +
		`"repositories":{"discovered":null,"imported":0,"percent":null}}}`
	server := newTestServer(t, mockHandlerWithParams(t, http.MethodGet, "/v2/onboarding/overview",
		http.StatusOK, map[string]string{"enterpriseId": OnboardingDefaultEnterpriseID}, response))
	client := newTestClient(t, server.url())

	result, _, err := client.V2.Onboarding.GetOverview(context.Background(), &OnboardingGetOverviewOptions{EnterpriseId: OnboardingDefaultEnterpriseID})
	require.NoError(t, err)
	assert.Equal(t, &OnboardingCoverage{OrganizationsTotal: 1}, result.Coverage)
	assert.Equal(t, OnboardingDevopsPlatformsStep{
		Configured: 1, Total: 1, ByPlatform: []OnboardingPlatformShare{{Platform: "GITLAB", Count: 1, Percentage: 100}},
	}, result.Steps.DevopsPlatforms)
	assert.Equal(t, &OnboardingAnalyzedByMode{Ci: 1}, result.Steps.Projects.AnalyzedByMode)
}

func TestOnboardingService_GetOverview_InstanceNullFields(t *testing.T) {
	// Payload captured from a live SonarQube Community Build 26.12 instance (no enterprise scope).
	response := `{"coverage":null,"progressPct":0.0,"steps":{"devopsPlatforms":{"byPlatform":null,"configured":0,"total":null},` +
		`"projects":{"analyzed":0,"analyzedByMode":null,"notImported":null,"notScanned":0,"percent":null,"total":null},` +
		`"repositories":{"discovered":null,"imported":0,"percent":null}}}`
	server := newTestServer(t, mockHandler(t, http.MethodGet, "/v2/onboarding/overview", http.StatusOK, response))
	client := newTestClient(t, server.url())

	result, _, err := client.V2.Onboarding.GetOverview(context.Background(), nil)
	require.NoError(t, err)
	assert.Nil(t, result.Coverage)
	assert.Nil(t, result.Steps.Projects.AnalyzedByMode)
	assert.Nil(t, result.Steps.DevopsPlatforms.ByPlatform)
}

func TestOnboardingService_GetStatistics_Enterprise(t *testing.T) {
	// Payload captured from a live SonarQube Community Build 26.12 instance.
	response := `{"coverage":{"organizationsTotal":1,"organizationsUnavailable":0},` +
		`"devopsPlatforms":{"shares":[{"count":1,"percentage":100.0,"platform":"NOT_BOUND"}],"total":1},` +
		`"discoveredTotal":null,"timeline":[{"date":"2026-12-01T00:00:00Z","projectsScanned":1,"repositoriesImported":1}]}`
	server := newTestServer(t, mockHandlerWithParams(t, http.MethodGet, "/v2/onboarding/statistics",
		http.StatusOK, map[string]string{"enterpriseId": OnboardingDefaultEnterpriseID}, response))
	client := newTestClient(t, server.url())

	result, _, err := client.V2.Onboarding.GetStatistics(context.Background(), &OnboardingGetStatisticsOptions{EnterpriseId: OnboardingDefaultEnterpriseID})
	require.NoError(t, err)
	assert.Equal(t, &OnboardingCoverage{OrganizationsTotal: 1}, result.Coverage)
	assert.Equal(t, int64(1), result.DevopsPlatforms.Total)
	require.Len(t, result.Timeline, 1)
}

func TestOnboardingService_GetOrganizations(t *testing.T) {
	// Payload captured from a live SonarQube Community Build 26.12 instance.
	response := `{"coverage":{"organizationsTotal":1,"organizationsUnavailable":0},"organizations":[{"availability":"AVAILABLE",` +
		`"bound":true,"devopsPlatform":null,"key":"instance","name":"SonarQube Server","progressPct":0.0,` +
		`"projects":{"analyzed":1,"analyzedByMode":null,"notImported":null,"notScanned":0,"percent":null,"total":null},` +
		`"repositories":{"discovered":null,"imported":0,"percent":null}}],"page":{"pageIndex":1,"pageSize":10,"total":1}}`
	server := newTestServer(t, mockHandlerWithParams(t, http.MethodGet, "/v2/onboarding/organizations", http.StatusOK, map[string]string{
		"enterpriseId": OnboardingDefaultEnterpriseID, "q": "Sonar", "sort": "PROGRESS", "direction": "DESC", "pageSize": "10",
	}, response))
	client := newTestClient(t, server.url())

	result, _, err := client.V2.Onboarding.GetOrganizations(context.Background(), &OnboardingGetOrganizationsOptions{
		EnterpriseId: OnboardingDefaultEnterpriseID, Q: "Sonar", Sort: "PROGRESS", Direction: "DESC", PageSize: 10,
	})
	require.NoError(t, err)
	assert.Equal(t, &OnboardingOrganizationsResponse{
		Page: PageResponseV2{PageIndex: 1, PageSize: 10, Total: 1},
		Organizations: []OnboardingOrganizationRow{{
			Key: "instance", Name: "SonarQube Server", Bound: true, Availability: "AVAILABLE",
			Repositories: &OnboardingRepositoriesStep{},
			Projects:     &OnboardingProjectsStep{Analyzed: 1},
		}},
		Coverage: OnboardingCoverage{OrganizationsTotal: 1},
	}, result)
}

func TestOnboardingService_GetOrganizations_ValidationError(t *testing.T) {
	client := newLocalhostClient(t)

	tests := map[string]*OnboardingGetOrganizationsOptions{
		"nil":                  nil,
		"missing EnterpriseId": {},
		"invalid Sort":         {EnterpriseId: OnboardingDefaultEnterpriseID, Sort: "KEY"},
		"invalid Direction":    {EnterpriseId: OnboardingDefaultEnterpriseID, Direction: "UP"},
		"PageIndex":            {EnterpriseId: OnboardingDefaultEnterpriseID, PageIndex: -1},
		"PageSize":             {EnterpriseId: OnboardingDefaultEnterpriseID, PageSize: 251},
	}
	for name, opt := range tests {
		t.Run(name, func(t *testing.T) {
			_, _, err := client.V2.Onboarding.GetOrganizations(context.Background(), opt)
			require.Error(t, err)
		})
	}
}
