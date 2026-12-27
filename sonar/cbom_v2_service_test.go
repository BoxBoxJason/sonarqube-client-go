package sonar

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCbomService_GetEnablement(t *testing.T) {
	client := newStrictClient(t, mockHandlerWithParams(t, http.MethodGet, "/v2/cbom/enabled", http.StatusOK,
		map[string]string{"organizationId": "org"}, map[string]any{"enabled": true}))

	result, _, err := client.V2.Cbom.GetEnablement(context.Background(), &CbomGetEnablementOptions{OrganizationId: "org"})
	require.NoError(t, err)
	assert.True(t, result.Enabled)
}

func TestCbomService_SubmitReport(t *testing.T) {
	opt := &CbomSubmitReportOptions{CeTaskId: "task", Report: map[string]any{"bomFormat": "CycloneDX"}}
	client := newStrictClient(t, mockJSONBodyHandler(t, http.MethodPost, "/v2/cbom/report-submissions", http.StatusCreated, opt,
		map[string]any{"id": "s1", "ceTaskId": "task", "reportId": "branch"}))

	result, resp, err := client.V2.Cbom.SubmitReport(context.Background(), opt)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Equal(t, "branch", result.ReportId)
}

func TestCbomService_Reports(t *testing.T) {
	ctx := context.Background()
	opt := &CbomReportsOptions{BranchIds: []string{"b1", "b2"}}
	params := map[string]string{"branchIds": "b1,b2"}

	client := newStrictClient(t, mockHandlerWithParams(t, http.MethodGet, "/v2/cbom/reports", http.StatusOK, params,
		map[string]any{"reports": []any{map[string]any{"id": "b1", "projectId": "p", "ceTaskId": "task", "report": map[string]any{"any": []any{1}}}}}))
	reports, _, err := client.V2.Cbom.ListReports(ctx, opt)
	require.NoError(t, err)
	require.Len(t, reports.Reports, 1)
	assert.Contains(t, reports.Reports[0].Report, "any")

	client = newStrictClient(t, mockHandlerWithParams(t, http.MethodGet, "/v2/cbom/reports/availability", http.StatusOK, params,
		map[string]any{"availableBranchIds": []string{"b1"}}))
	availability, _, err := client.V2.Cbom.GetReportAvailability(ctx, opt)
	require.NoError(t, err)
	assert.Equal(t, []string{"b1"}, availability.AvailableBranchIds)
}

func TestCbomService_ValidationError(t *testing.T) {
	ctx := context.Background()
	svc := newLocalhostClient(t).V2.Cbom

	for _, opt := range []*CbomGetEnablementOptions{nil, {}, {OrganizationId: "o", EnterpriseId: "e"}} {
		_, _, err := svc.GetEnablement(ctx, opt)
		require.Error(t, err)
	}

	for _, opt := range []*CbomSubmitReportOptions{nil, {Report: map[string]any{}}, {CeTaskId: "t"}} {
		_, _, err := svc.SubmitReport(ctx, opt)
		require.Error(t, err)
	}

	for _, opt := range []*CbomReportsOptions{nil, {}} {
		_, _, err := svc.ListReports(ctx, opt)
		require.Error(t, err)
		_, _, err = svc.GetReportAvailability(ctx, opt)
		require.Error(t, err)
	}
}
