package sonar

import (
	"context"
	"fmt"
	"net/http"
)

// OnboardingService handles communication with the onboarding related methods of the
// SonarQube V2 API. This service is available in Community Build since 26.9 and
// in Enterprise Edition since 2026.5.
type OnboardingService struct {
	// client is used to communicate with the SonarQube API.
	client *Client
}

//nolint:gochecknoglobals,goconst // constant sets of allowed values
var (
	// allowedOnboardingGetProjectsScanStatus is the set of allowed values for the corresponding option.
	allowedOnboardingGetProjectsScanStatus = map[string]struct{}{
		"SCANNED":     {},
		"NOT_SCANNED": {},
	}
	// allowedOnboardingGetProjectsAnalysisMode is the set of allowed values for the corresponding option.
	allowedOnboardingGetProjectsAnalysisMode = map[string]struct{}{
		"CI":        {},
		"AUTOMATIC": {},
		"NONE":      {},
	}
	// allowedOnboardingGetOrganizationsSort is the set of allowed values for the Sort option.
	allowedOnboardingGetOrganizationsSort = map[string]struct{}{
		"NAME":     {},
		"PROGRESS": {},
	}
	// allowedOnboardingGetOrganizationsDirection is the set of allowed values for the Direction option.
	allowedOnboardingGetOrganizationsDirection = map[string]struct{}{
		"ASC":  {},
		"DESC": {},
	}
)

const (
	// OnboardingDefaultEnterpriseID is the identifier of the single enterprise of a
	// SonarQube Server instance. Pass it as EnterpriseId to get the enterprise-wide
	// onboarding rollup (its only organization has the key "instance").
	OnboardingDefaultEnterpriseID = "00000000-0000-4000-0000-000000000001"

	// maxOnboardingOrganizationsPageSize is the largest page size accepted by
	// GET /api/v2/onboarding/organizations.
	maxOnboardingOrganizationsPageSize = 250
)

// -----------------------------------------------------------------------------
// Types
// -----------------------------------------------------------------------------

// OnboardingGetOverviewOptions contains parameters for the GetOverview method.
type OnboardingGetOverviewOptions struct {
	// OrganizationKey is the organization key.
	OrganizationKey string `json:"organizationKey,omitempty"`
	// EnterpriseId is the UUID of the enterprise to roll the overview up for.
	// On SonarQube Server, use OnboardingDefaultEnterpriseID. Since Community Build 26.12.
	EnterpriseId string `json:"enterpriseId,omitempty"`
}

// OnboardingCoverage represents the OnboardingCoverage object of the SonarQube V2 API.
// It is only returned for enterprise-scoped requests (EnterpriseId set).
type OnboardingCoverage struct {
	// OrganizationsTotal is the number of organizations of the enterprise.
	OrganizationsTotal int64 `json:"organizationsTotal,omitempty"`
	// OrganizationsUnavailable is the number of organizations whose data could not be read.
	OrganizationsUnavailable int64 `json:"organizationsUnavailable,omitempty"`
}

// OnboardingAnalyzedByMode represents the AnalyzedByMode object of the SonarQube V2 API.
type OnboardingAnalyzedByMode struct {
	// Ci is the number of projects analyzed from a CI pipeline.
	Ci int64 `json:"ci,omitempty"`
	// Automatic is the number of projects analyzed by automatic analysis.
	Automatic int64 `json:"automatic,omitempty"`
}

// OnboardingDevopsPlatformsStep represents the DevopsPlatformsStep object of the SonarQube V2 API.
//
//nolint:govet // Field alignment less important than maintaining consistent field order for readability
type OnboardingDevopsPlatformsStep struct {
	// Configured is the number of configured DevOps platform integrations.
	Configured int64 `json:"configured,omitempty"`
	// Total is the number of organizations, only set for enterprise-scoped requests.
	// Since Community Build 26.12.
	Total int64 `json:"total,omitempty"`
	// ByPlatform is the split of organizations per DevOps platform, only set for
	// enterprise-scoped requests. Since Community Build 26.12.
	ByPlatform []OnboardingPlatformShare `json:"byPlatform,omitempty"`
}

// OnboardingRepositoriesStep represents the RepositoriesStep object of the SonarQube V2 API.
type OnboardingRepositoriesStep struct {
	// Imported is the imported.
	Imported int64 `json:"imported,omitempty"`
	// Discovered is the discovered.
	Discovered int64 `json:"discovered,omitempty"`
	// Percent is the percent.
	Percent float64 `json:"percent,omitempty"`
}

// OnboardingProjectsStep represents the ProjectsStep object of the SonarQube V2 API.
//
//nolint:govet // Field alignment less important than maintaining consistent field order for readability
type OnboardingProjectsStep struct {
	// Analyzed is the analyzed.
	Analyzed int64 `json:"analyzed,omitempty"`
	// NotScanned is the not scanned.
	NotScanned int64 `json:"notScanned,omitempty"`
	// NotImported is the not imported.
	NotImported int64 `json:"notImported,omitempty"`
	// Total is the total.
	Total int64 `json:"total,omitempty"`
	// Percent is the percent.
	Percent float64 `json:"percent,omitempty"`
	// AnalyzedByMode splits the analyzed projects by analysis mode. It is null when
	// the server does not track the analysis mode. Since Community Build 26.12.
	AnalyzedByMode *OnboardingAnalyzedByMode `json:"analyzedByMode,omitempty"`
}

// OnboardingOnboardingSteps represents the OnboardingSteps object of the SonarQube V2 API.
//
//nolint:govet // Field alignment less important than maintaining consistent field order for readability
type OnboardingOnboardingSteps struct {
	// DevopsPlatforms is the devops platforms.
	DevopsPlatforms OnboardingDevopsPlatformsStep `json:"devopsPlatforms,omitzero"`
	// Repositories is the repositories.
	Repositories OnboardingRepositoriesStep `json:"repositories,omitzero"`
	// Projects is the projects.
	Projects OnboardingProjectsStep `json:"projects,omitzero"`
}

// OnboardingOnboardingOverviewResponse represents the OnboardingOverviewResponse object of the
// SonarQube V2 API.
//
//nolint:govet // Field alignment less important than maintaining consistent field order for readability
type OnboardingOnboardingOverviewResponse struct {
	// ProgressPct is the progress pct.
	ProgressPct float64 `json:"progressPct,omitempty"`
	// Steps is the steps.
	Steps OnboardingOnboardingSteps `json:"steps,omitzero"`
	// Coverage is only set for enterprise-scoped requests. Since Community Build 26.12.
	Coverage *OnboardingCoverage `json:"coverage,omitempty"`
}

// OnboardingGetProjectsOptions contains parameters for the GetProjects method.
type OnboardingGetProjectsOptions struct {
	// OrganizationKey is the organization key.
	OrganizationKey string `json:"organizationKey,omitempty"`
	// Q is the q.
	Q string `json:"q,omitempty"`
	// ScanStatus is the scan status. Allowed values: SCANNED, NOT_SCANNED.
	ScanStatus string `json:"scanStatus,omitempty"`
	// AnalysisMode is the analysis mode. Allowed values: CI, AUTOMATIC, NONE.
	AnalysisMode string `json:"analysisMode,omitempty"`
	// PageIndex is the page index.
	// Minimum value: 1. Default: 1.
	PageIndex int32 `json:"pageIndex,omitempty"`
	// PageSize is the page size.
	// Must be between 1 and 500. Default: 100.
	PageSize int32 `json:"pageSize,omitempty"`
}

// OnboardingOnboardingProjectRow represents the OnboardingProjectRow object of the SonarQube V2
// API.
type OnboardingOnboardingProjectRow struct {
	// Key is the key.
	Key string `json:"key,omitempty"`
	// Name is the name.
	Name string `json:"name,omitempty"`
	// Path is the path.
	Path string `json:"path,omitempty"`
	// Alm is the alm.
	Alm string `json:"alm,omitempty"`
	// ScanStatus is the scan status. Allowed values: SCANNED, NOT_SCANNED.
	ScanStatus string `json:"scanStatus,omitempty"`
	// AnalysisMode is the analysis mode. Allowed values: CI, AUTOMATIC, NONE.
	AnalysisMode string `json:"analysisMode,omitempty"`
	// LastScan is the last scan.
	LastScan int64 `json:"lastScan,omitempty"`
}

// OnboardingOnboardingProjectsResponse represents the OnboardingProjectsResponse object of the
// SonarQube V2 API.
//
//nolint:govet // Field alignment less important than maintaining consistent field order for readability
type OnboardingOnboardingProjectsResponse struct {
	// Page is the page.
	Page PageResponseV2 `json:"page,omitzero"`
	// Projects is the projects.
	Projects []OnboardingOnboardingProjectRow `json:"projects,omitempty"`
}

// OnboardingGetStatisticsOptions contains parameters for the GetStatistics method.
type OnboardingGetStatisticsOptions struct {
	// OrganizationKey is the organization key.
	OrganizationKey string `json:"organizationKey,omitempty"`
	// EnterpriseId is the UUID of the enterprise to roll the statistics up for.
	// On SonarQube Server, use OnboardingDefaultEnterpriseID. Since Community Build 26.12.
	EnterpriseId string `json:"enterpriseId,omitempty"`
	// StartDate is the start date.
	StartDate string `json:"startDate,omitempty"`
	// EndDate is the end date.
	EndDate string `json:"endDate,omitempty"`
}

// OnboardingTimelinePoint represents the TimelinePoint object of the SonarQube V2 API.
type OnboardingTimelinePoint struct {
	// Date is the date.
	Date string `json:"date,omitempty"`
	// RepositoriesImported is the repositories imported.
	RepositoriesImported int64 `json:"repositoriesImported,omitempty"`
	// ProjectsScanned is the projects scanned.
	ProjectsScanned int64 `json:"projectsScanned,omitempty"`
}

// OnboardingPlatformShare represents the PlatformShare object of the SonarQube V2 API.
type OnboardingPlatformShare struct {
	// Platform is the platform.
	Platform string `json:"platform,omitempty"`
	// Count is the count.
	Count int64 `json:"count,omitempty"`
	// Percentage is the percentage.
	Percentage float64 `json:"percentage,omitempty"`
}

// OnboardingDevopsPlatforms represents the DevopsPlatforms object of the SonarQube V2 API.
//
//nolint:govet // Field alignment less important than maintaining consistent field order for readability
type OnboardingDevopsPlatforms struct {
	// Total is the total.
	Total int64 `json:"total,omitempty"`
	// Shares is the shares.
	Shares []OnboardingPlatformShare `json:"shares,omitempty"`
}

// OnboardingOnboardingStatisticsResponse represents the OnboardingStatisticsResponse object of the
// SonarQube V2 API.
//
//nolint:govet // Field alignment less important than maintaining consistent field order for readability
type OnboardingOnboardingStatisticsResponse struct {
	// DiscoveredTotal is the discovered total.
	DiscoveredTotal int64 `json:"discoveredTotal,omitempty"`
	// Timeline is the timeline.
	Timeline []OnboardingTimelinePoint `json:"timeline,omitempty"`
	// DevopsPlatforms is the devops platforms.
	DevopsPlatforms OnboardingDevopsPlatforms `json:"devopsPlatforms,omitzero"`
	// Coverage is only set for enterprise-scoped requests. Since Community Build 26.12.
	Coverage *OnboardingCoverage `json:"coverage,omitempty"`
}

// OnboardingGetOrganizationsOptions contains parameters for the GetOrganizations method.
type OnboardingGetOrganizationsOptions struct {
	// EnterpriseId is the UUID of the enterprise whose organizations are listed.
	// This field is required. On SonarQube Server, use OnboardingDefaultEnterpriseID.
	EnterpriseId string `json:"enterpriseId,omitempty"`
	// Q filters organizations by name.
	Q string `json:"q,omitempty"`
	// Sort is the sort field. Allowed values: NAME, PROGRESS.
	Sort string `json:"sort,omitempty"`
	// Direction is the sort direction. Allowed values: ASC, DESC.
	Direction string `json:"direction,omitempty"`
	// PageIndex is the 1-based page index. Default: 1.
	PageIndex int32 `json:"pageIndex,omitempty"`
	// PageSize is the page size. Must be between 1 and 250. Default: 50.
	PageSize int32 `json:"pageSize,omitempty"`
}

// OnboardingOrganizationRow represents the OnboardingOrganizationRow object of the
// SonarQube V2 API.
//
//nolint:govet // Field alignment less important than maintaining consistent field order for readability
type OnboardingOrganizationRow struct {
	// Key is the organization key ("instance" on SonarQube Server).
	Key string `json:"key,omitempty"`
	// Name is the organization name.
	Name string `json:"name,omitempty"`
	// DevopsPlatform is the DevOps platform the organization is bound to, if any.
	DevopsPlatform string `json:"devopsPlatform,omitempty"`
	// Bound tells whether the organization is bound to a DevOps platform.
	Bound bool `json:"bound,omitempty"`
	// Availability is the availability of the organization data.
	// Possible values: AVAILABLE, UNAVAILABLE.
	Availability string `json:"availability,omitempty"`
	// ProgressPct is the onboarding progress percentage. Null when unavailable.
	ProgressPct float64 `json:"progressPct,omitempty"`
	// Repositories is the repositories onboarding step. Null when unavailable.
	Repositories *OnboardingRepositoriesStep `json:"repositories,omitempty"`
	// Projects is the projects onboarding step. Null when unavailable.
	Projects *OnboardingProjectsStep `json:"projects,omitempty"`
}

// OnboardingOrganizationsResponse represents the OnboardingOrganizationsResponse object of
// the SonarQube V2 API.
//
//nolint:govet // Field alignment less important than maintaining consistent field order for readability
type OnboardingOrganizationsResponse struct {
	// Page is the pagination information.
	Page PageResponseV2 `json:"page,omitzero"`
	// Organizations is the page of organizations.
	Organizations []OnboardingOrganizationRow `json:"organizations,omitempty"`
	// Coverage summarizes how many organizations could be read.
	Coverage OnboardingCoverage `json:"coverage,omitzero"`
}

// -----------------------------------------------------------------------------
// Validation Functions
// -----------------------------------------------------------------------------

// ValidateGetProjectsOpt validates the options for the GetProjects method.
func (s *OnboardingService) ValidateGetProjectsOpt(opt *OnboardingGetProjectsOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	err := IsValueAuthorized(opt.ScanStatus, allowedOnboardingGetProjectsScanStatus, "ScanStatus")
	if err != nil {
		return err
	}

	err = IsValueAuthorized(opt.AnalysisMode, allowedOnboardingGetProjectsAnalysisMode, "AnalysisMode")
	if err != nil {
		return err
	}

	if opt.PageIndex < 0 {
		return NewValidationError("PageIndex", "must be greater than 0", ErrOutOfRange)
	}

	if opt.PageSize < 0 || opt.PageSize > 500 {
		return NewValidationError("PageSize", "must be between 0 and 500", ErrOutOfRange)
	}

	return nil
}

// ValidateGetOrganizationsOpt validates the options for the GetOrganizations method.
func (s *OnboardingService) ValidateGetOrganizationsOpt(opt *OnboardingGetOrganizationsOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	err := ValidateRequired(opt.EnterpriseId, "EnterpriseId")
	if err != nil {
		return err
	}

	err = IsValueAuthorized(opt.Sort, allowedOnboardingGetOrganizationsSort, "Sort")
	if err != nil {
		return err
	}

	err = IsValueAuthorized(opt.Direction, allowedOnboardingGetOrganizationsDirection, "Direction")
	if err != nil {
		return err
	}

	if opt.PageIndex < 0 {
		return NewValidationError("PageIndex", "must be greater than 0", ErrOutOfRange)
	}

	if opt.PageSize < 0 || opt.PageSize > maxOnboardingOrganizationsPageSize {
		return NewValidationError("PageSize", fmt.Sprintf("must be between 0 and %d", maxOnboardingOrganizationsPageSize), ErrOutOfRange)
	}

	return nil
}

// -----------------------------------------------------------------------------
// Service Methods
// -----------------------------------------------------------------------------

// GetOrganizations lists the organizations of an enterprise with their onboarding progress.
//
// API endpoint: GET /api/v2/onboarding/organizations.
// Available in Community Build since 26.12 and Enterprise Edition since 2026.6.
func (s *OnboardingService) GetOrganizations(ctx context.Context, opt *OnboardingGetOrganizationsOptions) (*OnboardingOrganizationsResponse, *http.Response, error) {
	err := s.ValidateGetOrganizationsOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[OnboardingOrganizationsResponse](ctx, s.client, http.MethodGet, "onboarding/organizations", opt, nil)
}

// GetOverview calls GET /api/v2/onboarding/overview.
//
// API endpoint: GET /api/v2/onboarding/overview.
// Available in Community Build since 26.9 and Enterprise Edition since 2026.5.
func (s *OnboardingService) GetOverview(ctx context.Context, opt *OnboardingGetOverviewOptions) (*OnboardingOnboardingOverviewResponse, *http.Response, error) {
	req, err := s.client.NewSonarQubeV2APIRequest(ctx, http.MethodGet, "onboarding/overview", opt, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}

	result := new(OnboardingOnboardingOverviewResponse)

	resp, err := s.client.Do(req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetProjects calls GET /api/v2/onboarding/projects.
//
// API endpoint: GET /api/v2/onboarding/projects.
// Available in Community Build since 26.9 and Enterprise Edition since 2026.5.
func (s *OnboardingService) GetProjects(ctx context.Context, opt *OnboardingGetProjectsOptions) (*OnboardingOnboardingProjectsResponse, *http.Response, error) {
	err := s.ValidateGetProjectsOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewSonarQubeV2APIRequest(ctx, http.MethodGet, "onboarding/projects", opt, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}

	result := new(OnboardingOnboardingProjectsResponse)

	resp, err := s.client.Do(req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetStatistics calls GET /api/v2/onboarding/statistics.
//
// API endpoint: GET /api/v2/onboarding/statistics.
// Available in Community Build since 26.9 and Enterprise Edition since 2026.5.
func (s *OnboardingService) GetStatistics(ctx context.Context, opt *OnboardingGetStatisticsOptions) (*OnboardingOnboardingStatisticsResponse, *http.Response, error) {
	req, err := s.client.NewSonarQubeV2APIRequest(ctx, http.MethodGet, "onboarding/statistics", opt, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}

	result := new(OnboardingOnboardingStatisticsResponse)

	resp, err := s.client.Do(req, result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}
