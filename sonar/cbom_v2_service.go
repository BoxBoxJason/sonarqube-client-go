package sonar

import (
	"context"
	"net/http"
	"strings"
)

// CbomService handles communication with the Cryptographic Bill of Materials (CBOM) related
// methods of the SonarQube V2 API. This service is available in Enterprise Edition since 2026.6.
// The underlying endpoints are marked internal by SonarQube and may change without notice.
type CbomService struct {
	// client is used to communicate with the SonarQube API.
	client *Client
}

// -----------------------------------------------------------------------------
// Types
// -----------------------------------------------------------------------------

// CbomEnablement represents the response from the GetEnablement method.
type CbomEnablement struct {
	// Enabled tells whether CBOM reports are available.
	Enabled bool `json:"enabled,omitempty"`
}

// CbomReportSubmission represents the receipt returned by the SubmitReport method.
type CbomReportSubmission struct {
	// Id is the submission identifier. The receipt cannot be retrieved afterwards.
	Id string `json:"id,omitempty"`
	// AnalysisId is the source analysis identifier. Only set by SonarQube Cloud.
	AnalysisId string `json:"analysisId,omitempty"`
	// CeTaskId is the Compute Engine task that submitted the report.
	CeTaskId string `json:"ceTaskId,omitempty"`
	// ReportId is the identifier of the current report of the branch, equal to the branch identifier.
	ReportId string `json:"reportId,omitempty"`
}

// CbomReport represents the current CBOM report of a branch.
type CbomReport struct {
	// Report is the submitted report, returned as is.
	Report map[string]any `json:"report,omitempty"`
	// Id is the branch identifier.
	Id string `json:"id,omitempty"`
	// ProjectId is the project UUID.
	ProjectId string `json:"projectId,omitempty"`
	// AnalysisId is the source analysis identifier. Only set by SonarQube Cloud.
	AnalysisId string `json:"analysisId,omitempty"`
	// CeTaskId is the Compute Engine task that submitted the report.
	CeTaskId string `json:"ceTaskId,omitempty"`
}

// CbomReports represents the response from the ListReports method.
type CbomReports struct {
	// Reports is the list of reports.
	Reports []CbomReport `json:"reports,omitempty"`
}

// CbomReportAvailability represents the response from the GetReportAvailability method.
type CbomReportAvailability struct {
	// AvailableBranchIds is the list of branches that have a report.
	AvailableBranchIds []string `json:"availableBranchIds,omitempty"`
}

// CbomGetEnablementOptions contains parameters for the GetEnablement method.
// Exactly one of OrganizationId and EnterpriseId is required.
type CbomGetEnablementOptions struct {
	// OrganizationId is the UUID of the organization.
	OrganizationId string `json:"organizationId,omitempty"`
	// EnterpriseId is the UUID of the enterprise.
	EnterpriseId string `json:"enterpriseId,omitempty"`
}

// CbomSubmitReportOptions contains the request body for the SubmitReport method.
type CbomSubmitReportOptions struct {
	// Report is the CBOM report, as any JSON object. This field is required.
	Report map[string]any `json:"report"`
	// CeTaskId is the Compute Engine task of the analysis the report belongs to. This field is required.
	CeTaskId string `json:"ceTaskId"`
}

// CbomReportsOptions contains parameters for the ListReports and GetReportAvailability methods.
type CbomReportsOptions struct {
	// BranchIds is the list of branch identifiers. This field is required.
	BranchIds []string `json:"branchIds"`
}

// cbomBranchIDsQuery is the wire form of CbomReportsOptions: the server expects a single
// comma-separated branchIds parameter.
type cbomBranchIDsQuery struct {
	BranchIds string `json:"branchIds"`
}

// query returns the wire form of the options.
func (o *CbomReportsOptions) query() *cbomBranchIDsQuery {
	return &cbomBranchIDsQuery{BranchIds: strings.Join(o.BranchIds, ",")}
}

// -----------------------------------------------------------------------------
// Validation Functions
// -----------------------------------------------------------------------------

// ValidateGetEnablementOpt validates the options for the GetEnablement method.
func (s *CbomService) ValidateGetEnablementOpt(opt *CbomGetEnablementOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	if (opt.OrganizationId == "") == (opt.EnterpriseId == "") {
		return NewValidationError("OrganizationId", "exactly one of OrganizationId and EnterpriseId is required", ErrMissingRequired)
	}

	return nil
}

// ValidateSubmitReportOpt validates the options for the SubmitReport method.
func (s *CbomService) ValidateSubmitReportOpt(opt *CbomSubmitReportOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	err := ValidateRequired(opt.CeTaskId, "CeTaskId")
	if err != nil {
		return err
	}

	if opt.Report == nil {
		return NewValidationError("Report", "is required", ErrMissingRequired)
	}

	return nil
}

// ValidateReportsOpt validates the options for the ListReports and GetReportAvailability methods.
func (s *CbomService) ValidateReportsOpt(opt *CbomReportsOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	if len(opt.BranchIds) == 0 {
		return NewValidationError("BranchIds", "is required", ErrMissingRequired)
	}

	return nil
}

// -----------------------------------------------------------------------------
// Service Methods
// -----------------------------------------------------------------------------

// GetEnablement tells whether CBOM reports are available for an organization or enterprise. On
// SonarQube Server, it requires the Advanced Security entitlement and the sonar.cbom.enabled setting.
//
// API endpoint: GET /api/v2/cbom/enabled.
// Enterprise Edition only. Since 2026.6. Marked internal by SonarQube.
func (s *CbomService) GetEnablement(ctx context.Context, opt *CbomGetEnablementOptions) (*CbomEnablement, *http.Response, error) {
	err := s.ValidateGetEnablementOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[CbomEnablement](ctx, s.client, http.MethodGet, "cbom/enabled", opt, nil)
}

// SubmitReport stores the CBOM report of an analysis, replacing the current report of its branch.
//
// API endpoint: POST /api/v2/cbom/report-submissions.
// Enterprise Edition only. Since 2026.6. Marked internal by SonarQube.
func (s *CbomService) SubmitReport(ctx context.Context, opt *CbomSubmitReportOptions) (*CbomReportSubmission, *http.Response, error) {
	err := s.ValidateSubmitReportOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[CbomReportSubmission](ctx, s.client, http.MethodPost, "cbom/report-submissions", nil, opt)
}

// ListReports returns the current CBOM reports of the given branches. Branches without a report are omitted.
//
// API endpoint: GET /api/v2/cbom/reports.
// Enterprise Edition only. Since 2026.6. Marked internal by SonarQube.
func (s *CbomService) ListReports(ctx context.Context, opt *CbomReportsOptions) (*CbomReports, *http.Response, error) {
	err := s.ValidateReportsOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[CbomReports](ctx, s.client, http.MethodGet, "cbom/reports", opt.query(), nil)
}

// GetReportAvailability returns which of the given branches have a CBOM report.
//
// API endpoint: GET /api/v2/cbom/reports/availability.
// Enterprise Edition only. Since 2026.6. Marked internal by SonarQube.
func (s *CbomService) GetReportAvailability(ctx context.Context, opt *CbomReportsOptions) (*CbomReportAvailability, *http.Response, error) {
	err := s.ValidateReportsOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[CbomReportAvailability](ctx, s.client, http.MethodGet, "cbom/reports/availability", opt.query(), nil)
}
