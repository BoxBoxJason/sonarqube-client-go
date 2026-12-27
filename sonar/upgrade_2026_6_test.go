package sonar

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScaService_BulkCheckFixability(t *testing.T) {
	ctx := context.Background()
	opt := &ScaBulkFixabilityOptions{IssueReleaseKeys: []string{"k1", "k2"}}
	client := newStrictClient(t, mockJSONBodyHandler(t, http.MethodPost, "/v2/sca/issues-releases/bulk-fixability", http.StatusOK, opt,
		map[string]any{"enabled": true, "fixableIssueReleaseKeys": []string{"k1"}}))

	result, _, err := client.V2.Sca.BulkCheckFixability(ctx, opt)
	require.NoError(t, err)
	assert.True(t, result.Enabled)
	assert.Equal(t, []string{"k1"}, result.FixableIssueReleaseKeys)

	for _, invalid := range []*ScaBulkFixabilityOptions{nil, {}, {IssueReleaseKeys: make([]string, 101)}} {
		_, _, err = client.V2.Sca.BulkCheckFixability(ctx, invalid)
		require.Error(t, err)
	}
}

func TestScaService_GetReachabilityLanguages(t *testing.T) {
	ctx := context.Background()
	client := newStrictClient(t, mockHandlerWithParams(t, http.MethodGet, "/v2/sca/reachability/supported-languages", http.StatusOK,
		map[string]string{"projectKey": "p"}, map[string]any{"languages": []string{"java", "cs", "py"}}))

	result, _, err := client.V2.Sca.GetReachabilityLanguages(ctx, &ScaReachabilityLanguagesOptions{ProjectKey: "p"})
	require.NoError(t, err)
	assert.Equal(t, []string{"java", "cs", "py"}, result.Languages)

	_, _, err = client.V2.Sca.GetReachabilityLanguages(ctx, nil)
	require.Error(t, err)
	_, _, err = client.V2.Sca.GetReachabilityLanguages(ctx, &ScaReachabilityLanguagesOptions{})
	require.Error(t, err)
}

func TestScaService_ContainerScope(t *testing.T) {
	ctx := context.Background()
	scope := ScaContainerScope{Organization: "org", ImageRepository: "a/b", Digest: "sha256:aa"}
	params := map[string]string{"organization": "org", "imageRepository": "a/b", "digest": "sha256:aa"}

	client := newTestClient(t, newTestServer(t, mockHandlerWithParams(t, http.MethodGet, "/v2/sca/issues-releases", http.StatusOK, params, map[string]any{})).URL)
	_, _, err := client.V2.Sca.SearchDependencyRisks(ctx, &ScaDependencyRisksSearchOptions{ScaContainerScope: scope, FixLevels: []string{"SAME_PATCH"}})
	require.NoError(t, err)

	client = newTestClient(t, newTestServer(t, mockHandlerWithParams(t, http.MethodGet, "/v2/sca/releases", http.StatusOK, params,
		json.RawMessage(`{"releases":[],"licenseCounts":[{"id":"1","licenseId":"MIT","releaseCount":2}],"countWithoutFilters":2}`))).URL)
	releases, _, err := client.V2.Sca.SearchReleases(ctx, &ScaReleasesSearchOptions{ScaContainerScope: scope, Licenses: []string{"MIT"}})
	require.NoError(t, err)
	assert.Equal(t, []ScaReleaseLicenseCount{{Id: "1", LicenseId: "MIT", ReleaseCount: 2}}, releases.LicenseCounts)
	assert.EqualValues(t, 2, *releases.CountWithoutFilters)

	client = newTestClient(t, newTestServer(t, mockHandlerWithParams(t, http.MethodGet, "/v2/sca/issues-releases/all-assignees", http.StatusOK, params, []any{})).URL)
	_, _, err = client.V2.Sca.GetAllAssignees(ctx, &ScaAllAssigneesOptions{ScaContainerScope: scope})
	require.NoError(t, err)

	svc := newLocalhostClient(t).V2.Sca
	for _, incomplete := range []ScaContainerScope{{}, {Organization: "o"}, {Organization: "o", ImageRepository: "r"}, {ImageRepository: "r", Digest: "d"}} {
		require.Error(t, svc.ValidateSearchReleasesOpt(&ScaReleasesSearchOptions{ScaContainerScope: incomplete}))
		require.Error(t, svc.ValidateSearchDependencyRisksOpt(&ScaDependencyRisksSearchOptions{ScaContainerScope: incomplete}))
		require.Error(t, svc.ValidateAllAssigneesOpt(&ScaAllAssigneesOptions{ScaContainerScope: incomplete}))
	}

	require.Error(t, svc.ValidateSearchDependencyRisksOpt(&ScaDependencyRisksSearchOptions{ProjectKey: "p", FixLevels: []string{"BOGUS"}}))
}

func TestUpgrade20266_AllowedValues(t *testing.T) {
	client := newLocalhostClient(t)

	require.NoError(t, client.SecurityReports.ValidateShowOpt(&SecurityReportsShowOptions{Project: "p", Standard: "cra"}))
	require.Error(t, client.SecurityReports.ValidateShowOpt(&SecurityReportsShowOptions{Project: "p", Standard: "owaspLlmTop10-2026"}))
	require.NoError(t, client.SecurityReports.ValidateDownloadOpt(&SecurityReportsDownloadOptions{Project: "p", Standards: []string{"cra", "owaspLlmTop10-2026"}}))

	event := &CagRecordImpactEventOptions{
		OrganizationId: "o", ProjectId: "p", InvocationId: "i", CagInstanceId: "c", EventType: "ARCHITECTURE_CONSTRAINTS",
		EventVersion: 1, Success: true, Transport: "ASC", Payload: map[string]any{"constraintCount": 2},
	}
	require.NoError(t, client.V2.Cag.ValidateRecordImpactEventOpt(event))

	require.NoError(t, client.V2.A3s.ValidateCreatePublicAnalysisOpt(&A3sCreatePublicAnalysisOptions{InternalContextMode: "AUTO"}))
	require.Error(t, client.V2.A3s.ValidateCreatePublicAnalysisOpt(&A3sCreatePublicAnalysisOptions{InternalContextMode: "BOGUS"}))
	require.NoError(t, client.V2.A3s.ValidateCreatePrivateAnalysisOpt(&A3sCreatePrivateAnalysisOptions{OrganizationId: "o", InternalContextMode: "DISABLED"}))
	require.NoError(t, ValidateLanguage(LanguageDelphi))
}
