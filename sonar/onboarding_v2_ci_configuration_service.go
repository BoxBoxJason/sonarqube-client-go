package sonar

import (
	"context"
	"fmt"
	"net/http"
)

// This file holds the CI configuration endpoints of the onboarding V2 API
// (/api/v2/onboarding/ci-configuration), added in Community Build 26.12. They
// detect whether projects have a SonarQube analysis set up in their CI and can
// open merge or pull requests that add one.
//
// The "runs" endpoints are gated by the growth-enable-ci-configuration-runs
// feature flag. When it is off, CiConfigurationCapabilities.Runs is false and
// every runs endpoint answers 404 "CI configuration runs are not available".
// SonarQube Server 26.12 ships with the flag off and offers no way to turn it on.

//nolint:gochecknoglobals // constant sets of allowed values
var (
	// allowedOnboardingCiProviders is the set of CI providers supported by CI configuration runs.
	allowedOnboardingCiProviders = map[string]struct{}{
		"GITLAB": {},
		"GITHUB": {},
	}
	// allowedOnboardingCiItemStatuses is the set of statuses of a CI configuration run item.
	allowedOnboardingCiItemStatuses = map[string]struct{}{
		"QUEUED":         {},
		"RUNNING":        {},
		"OPENED":         {},
		"WOULD_OPEN":     {},
		"SKIPPED":        {},
		TaskStatusFailed: {},
	}
	// allowedOnboardingCiCredentialTypes is the set of credential types accepted by CI configuration runs.
	allowedOnboardingCiCredentialTypes = map[string]struct{}{
		"PERSONAL_ACCESS_TOKEN": {},
	}
	// allowedOnboardingCiTriggerOn is the set of pipeline triggers of the generated CI configuration.
	allowedOnboardingCiTriggerOn = map[string]struct{}{
		"MR":           {},
		"PR":           {},
		IssueScopeMain: {},
		"BOTH":         {},
	}
)

const (
	// onboardingCiConfigurationPath is the base path of the CI configuration endpoints.
	onboardingCiConfigurationPath = "onboarding/ci-configuration"
	// onboardingCiConfigurationRunsPath is the base path of the CI configuration runs endpoints.
	onboardingCiConfigurationRunsPath = onboardingCiConfigurationPath + "/runs"
	// maxOnboardingCiRunsPageSize is the largest page size accepted when listing runs.
	maxOnboardingCiRunsPageSize = 50
	// maxOnboardingCiRunItemsPageSize is the largest page size accepted when listing run items.
	maxOnboardingCiRunItemsPageSize = 500
)

// -----------------------------------------------------------------------------
// Request Types
// -----------------------------------------------------------------------------

// OnboardingCiConfigurationOptions contains the parameters shared by the CI
// configuration endpoints that only accept an organization.
type OnboardingCiConfigurationOptions struct {
	// OrganizationKey is the organization key.
	OrganizationKey string `json:"organizationKey,omitempty"`
}

// OnboardingListCiConfigurationRunsOptions contains parameters for the
// ListCiConfigurationRuns method.
type OnboardingListCiConfigurationRunsOptions struct {
	// OrganizationKey is the organization key.
	OrganizationKey string `json:"organizationKey,omitempty"`
	// PageSize is the number of runs to return. Must be between 1 and 50. Default: 20.
	PageSize int32 `json:"pageSize,omitempty"`
}

// OnboardingCiConfigurationRunOptions contains parameters for the methods that
// act on a single CI configuration run.
type OnboardingCiConfigurationRunOptions struct {
	// Id is the UUID of the run.
	// This field is required.
	Id string `json:"-"`
	// OrganizationKey is the organization key.
	OrganizationKey string `json:"organizationKey,omitempty"`
}

// OnboardingListCiConfigurationRunItemsOptions contains parameters for the
// ListCiConfigurationRunItems method.
type OnboardingListCiConfigurationRunItemsOptions struct {
	// Id is the UUID of the run.
	// This field is required.
	Id string `json:"-"`
	// OrganizationKey is the organization key.
	OrganizationKey string `json:"organizationKey,omitempty"`
	// Status filters the items by status.
	// Allowed values: QUEUED, RUNNING, OPENED, WOULD_OPEN, SKIPPED, FAILED.
	Status []string `json:"status,omitempty"`
	// PageIndex is the 1-based page index. Default: 1.
	PageIndex int32 `json:"pageIndex,omitempty"`
	// PageSize is the page size. Must be between 1 and 500. Default: 50.
	PageSize int32 `json:"pageSize,omitempty"`
}

// OnboardingGetCiConfigurationStatusOptions contains parameters for the
// GetCiConfigurationStatus method.
type OnboardingGetCiConfigurationStatusOptions struct {
	// OrganizationKey is the organization key.
	OrganizationKey string `json:"organizationKey,omitempty"`
	// ProjectKeys is the list of project keys to get the CI configuration status of.
	// This field is required.
	ProjectKeys []string `json:"projectKeys,omitempty"`
}

// OnboardingCiRunSelection selects the repositories a CI configuration run applies to.
type OnboardingCiRunSelection struct {
	// ProjectKeys selects repositories by the key of their bound project.
	ProjectKeys []string `json:"projectKeys,omitempty"`
	// GroupPath selects every repository of a DevOps platform group.
	GroupPath string `json:"groupPath,omitempty"`
	// RepoPaths selects repositories by path.
	RepoPaths []string `json:"repoPaths,omitempty"`
}

// OnboardingCiRunOptions customizes the CI configuration written by a run.
//
//nolint:govet // Field alignment less important than maintaining consistent field order for readability
type OnboardingCiRunOptions struct {
	// TriggerOn selects when the analysis job runs. Allowed values: MR, PR, MAIN, BOTH.
	TriggerOn string `json:"triggerOn,omitempty"`
	// Stage is the CI stage the analysis job is added to.
	Stage string `json:"stage,omitempty"`
	// AllowFailure lets the pipeline pass when the analysis job fails.
	AllowFailure bool `json:"allowFailure,omitempty"`
	// SonarTokenVarName is the name of the CI variable holding the SonarQube token.
	SonarTokenVarName string `json:"sonarTokenVarName,omitempty"`
	// ScannerProperties are extra scanner properties, in key=value form.
	ScannerProperties []string `json:"scannerProperties,omitempty"`
	// JobTemplate is a custom template for the analysis job.
	JobTemplate string `json:"jobTemplate,omitempty"`
	// ServerUrl is the SonarQube URL written in the CI configuration.
	ServerUrl string `json:"serverUrl,omitempty"`
	// SkipAnalyzedProjects skips repositories whose project has already been analyzed.
	SkipAnalyzedProjects bool `json:"skipAnalyzedProjects,omitempty"`
}

// OnboardingCiCredential is the credential a CI configuration run uses to open
// merge or pull requests.
type OnboardingCiCredential struct {
	// Type is the credential type. Allowed values: PERSONAL_ACCESS_TOKEN.
	// This field is required.
	Type string `json:"type"`
	// Token is the credential secret.
	// This field is required.
	Token string `json:"token"`
}

// OnboardingCreateCiConfigurationRunOptions contains parameters for the
// CreateCiConfigurationRun method. OrganizationKey is sent as a query parameter
// and every other field as the JSON request body.
//
//nolint:govet // Field alignment less important than maintaining consistent field order for readability
type OnboardingCreateCiConfigurationRunOptions struct {
	// OrganizationKey is the organization key.
	OrganizationKey string `json:"-"`
	// Provider is the CI provider. Allowed values: GITLAB, GITHUB.
	// This field is required.
	Provider string `json:"provider"`
	// DopSettingKey is the key of the DevOps platform setting to use.
	DopSettingKey string `json:"dopSettingKey,omitempty"`
	// Selection selects the repositories to configure.
	// This field is required.
	Selection OnboardingCiRunSelection `json:"selection"`
	// Options customizes the generated CI configuration.
	Options *OnboardingCiRunOptions `json:"options,omitempty"`
	// DryRun computes the outcome without opening merge or pull requests.
	DryRun bool `json:"dryRun,omitempty"`
	// Credential is the credential used to open merge or pull requests.
	// This field is required.
	Credential OnboardingCiCredential `json:"credential"`
}

// -----------------------------------------------------------------------------
// Response Types
// -----------------------------------------------------------------------------

// OnboardingCiConfigurationCapabilities represents the CiConfigurationCapabilities
// object of the SonarQube V2 API.
//
//nolint:govet // Field alignment less important than maintaining consistent field order for readability
type OnboardingCiConfigurationCapabilities struct {
	// Runs tells whether CI configuration runs are available.
	Runs bool `json:"runs,omitempty"`
	// Status tells whether the CI configuration status endpoint is available.
	Status bool `json:"status,omitempty"`
	// Providers is the list of supported CI providers (GITLAB, GITHUB).
	Providers []string `json:"providers,omitempty"`
}

// OnboardingCiRunCounts represents the CiRunCounts object of the SonarQube V2 API.
type OnboardingCiRunCounts struct {
	// Total is the number of items of the run.
	Total int32 `json:"total,omitempty"`
	// Queued is the number of queued items.
	Queued int32 `json:"queued,omitempty"`
	// Running is the number of running items.
	Running int32 `json:"running,omitempty"`
	// Opened is the number of items for which a merge or pull request was opened.
	Opened int32 `json:"opened,omitempty"`
	// WouldOpen is the number of items that would open a merge or pull request (dry run).
	WouldOpen int32 `json:"wouldOpen,omitempty"`
	// Skipped is the number of skipped items.
	Skipped int32 `json:"skipped,omitempty"`
	// Failed is the number of failed items.
	Failed int32 `json:"failed,omitempty"`
}

// OnboardingCiConfigurationRun represents the CiConfigurationRun object of the SonarQube V2 API.
//
//nolint:govet // Field alignment less important than maintaining consistent field order for readability
type OnboardingCiConfigurationRun struct {
	// Id is the UUID of the run.
	Id string `json:"id,omitempty"`
	// Provider is the CI provider (GITLAB, GITHUB).
	Provider string `json:"provider,omitempty"`
	// DopSettingKey is the key of the DevOps platform setting used by the run.
	DopSettingKey string `json:"dopSettingKey,omitempty"`
	// DryRun tells whether the run is a dry run.
	DryRun bool `json:"dryRun,omitempty"`
	// Status is the run status. Possible values: QUEUED, RUNNING, COMPLETED, FAILED, CANCELLED.
	Status string `json:"status,omitempty"`
	// CreatedAt is the creation date-time of the run.
	CreatedAt string `json:"createdAt,omitempty"`
	// StartedAt is the start date-time of the run.
	StartedAt string `json:"startedAt,omitempty"`
	// FinishedAt is the end date-time of the run.
	FinishedAt string `json:"finishedAt,omitempty"`
	// CreatedBy is the login of the user who created the run.
	CreatedBy string `json:"createdBy,omitempty"`
	// Counts is the number of items per status.
	Counts OnboardingCiRunCounts `json:"counts,omitzero"`
	// SkippedByReason is the number of skipped items per skip reason.
	SkippedByReason map[string]int32 `json:"skippedByReason,omitempty"`
	// Error is the error message of a failed run.
	Error string `json:"error,omitempty"`
}

// OnboardingCiConfigurationRunsResponse represents the CiConfigurationRunsResponse
// object of the SonarQube V2 API.
type OnboardingCiConfigurationRunsResponse struct {
	// Runs is the list of runs, most recent first.
	Runs []OnboardingCiConfigurationRun `json:"runs,omitempty"`
}

// OnboardingCreateCiConfigurationRunResponse represents the
// CreateCiConfigurationRunResponse object of the SonarQube V2 API.
type OnboardingCreateCiConfigurationRunResponse struct {
	// Id is the UUID of the created run.
	Id string `json:"id,omitempty"`
	// Status is the run status. Possible values: QUEUED, RUNNING, COMPLETED, FAILED, CANCELLED.
	Status string `json:"status,omitempty"`
}

// OnboardingCiConfigurationItem represents the CiConfigurationItem object of the
// SonarQube V2 API: the outcome of a run for one repository.
type OnboardingCiConfigurationItem struct {
	// Repository is the repository path.
	Repository string `json:"repository,omitempty"`
	// ProjectKey is the key of the bound project, if any.
	ProjectKey string `json:"projectKey,omitempty"`
	// Status is the item status.
	// Possible values: QUEUED, RUNNING, OPENED, WOULD_OPEN, SKIPPED, FAILED.
	Status string `json:"status,omitempty"`
	// SkipReason is the reason a SKIPPED item was skipped. Possible values:
	// ALREADY_CONFIGURED, OTHER_CI_DETECTED, MR_ALREADY_OPEN, STAGE_NOT_IN_CI,
	// CUSTOM_CI_CONFIG_PATH, NOT_IN_SONARQUBE, WORKFLOW_COLLISION.
	SkipReason string `json:"skipReason,omitempty"`
	// MergeRequestUrl is the URL of the opened merge or pull request.
	MergeRequestUrl string `json:"mergeRequestUrl,omitempty"`
	// Error is the error message of a FAILED item.
	Error string `json:"error,omitempty"`
}

// OnboardingCiConfigurationPage represents the CiConfigurationPage object of the
// SonarQube V2 API.
type OnboardingCiConfigurationPage struct {
	// PageIndex is the 1-based page index.
	PageIndex int32 `json:"pageIndex,omitempty"`
	// PageSize is the page size.
	PageSize int32 `json:"pageSize,omitempty"`
	// Total is the total number of items.
	Total int64 `json:"total,omitempty"`
}

// OnboardingCiConfigurationItemsResponse represents the CiConfigurationItemsResponse
// object of the SonarQube V2 API.
type OnboardingCiConfigurationItemsResponse struct {
	// Items is the page of run items.
	Items []OnboardingCiConfigurationItem `json:"items,omitempty"`
	// Page is the pagination information.
	Page OnboardingCiConfigurationPage `json:"page,omitzero"`
}

// OnboardingCiConfigurationProjectStatus represents the CiConfigurationProjectStatus
// object of the SonarQube V2 API.
type OnboardingCiConfigurationProjectStatus struct {
	// ProjectKey is the project key.
	ProjectKey string `json:"projectKey,omitempty"`
	// Provider is the CI provider of the project, if known (GITLAB, GITHUB).
	Provider string `json:"provider,omitempty"`
	// State is the state of the CI configuration merge or pull request.
	// Possible values: NONE, OPEN, MERGED, CLOSED, UNKNOWN.
	State string `json:"state,omitempty"`
	// MergeRequestUrl is the URL of the CI configuration merge or pull request.
	MergeRequestUrl string `json:"mergeRequestUrl,omitempty"`
	// StateSince is the date-time the state was last changed.
	StateSince string `json:"stateSince,omitempty"`
}

// OnboardingCiConfigurationStatusResponse represents the CiConfigurationStatusResponse
// object of the SonarQube V2 API.
type OnboardingCiConfigurationStatusResponse struct {
	// Projects is the CI configuration status of each requested project.
	Projects []OnboardingCiConfigurationProjectStatus `json:"projects,omitempty"`
}

// -----------------------------------------------------------------------------
// Validation Functions
// -----------------------------------------------------------------------------

// ValidateListCiConfigurationRunsOpt validates the options for the ListCiConfigurationRuns method.
func (s *OnboardingService) ValidateListCiConfigurationRunsOpt(opt *OnboardingListCiConfigurationRunsOptions) error {
	if opt == nil {
		return nil
	}

	if opt.PageSize < 0 || opt.PageSize > maxOnboardingCiRunsPageSize {
		return NewValidationError("PageSize", fmt.Sprintf("must be between 0 and %d", maxOnboardingCiRunsPageSize), ErrOutOfRange)
	}

	return nil
}

// ValidateCiConfigurationRunOpt validates the options for the methods acting on a single run.
func (s *OnboardingService) ValidateCiConfigurationRunOpt(opt *OnboardingCiConfigurationRunOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	return ValidateRequired(opt.Id, "Id")
}

// ValidateListCiConfigurationRunItemsOpt validates the options for the ListCiConfigurationRunItems method.
func (s *OnboardingService) ValidateListCiConfigurationRunItemsOpt(opt *OnboardingListCiConfigurationRunItemsOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	err := ValidateRequired(opt.Id, "Id")
	if err != nil {
		return err
	}

	err = AreValuesAuthorized(opt.Status, allowedOnboardingCiItemStatuses, "Status")
	if err != nil {
		return err
	}

	if opt.PageIndex < 0 {
		return NewValidationError("PageIndex", "must be greater than 0", ErrOutOfRange)
	}

	if opt.PageSize < 0 || opt.PageSize > maxOnboardingCiRunItemsPageSize {
		return NewValidationError("PageSize", fmt.Sprintf("must be between 0 and %d", maxOnboardingCiRunItemsPageSize), ErrOutOfRange)
	}

	return nil
}

// ValidateGetCiConfigurationStatusOpt validates the options for the GetCiConfigurationStatus method.
func (s *OnboardingService) ValidateGetCiConfigurationStatusOpt(opt *OnboardingGetCiConfigurationStatusOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	if len(opt.ProjectKeys) == 0 {
		return NewValidationError("ProjectKeys", "at least one project key is required", ErrMissingRequired)
	}

	return nil
}

// ValidateCreateCiConfigurationRunOpt validates the options for the CreateCiConfigurationRun method.
func (s *OnboardingService) ValidateCreateCiConfigurationRunOpt(opt *OnboardingCreateCiConfigurationRunOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	err := ValidateRequired(opt.Provider, "Provider")
	if err != nil {
		return err
	}

	err = IsValueAuthorized(opt.Provider, allowedOnboardingCiProviders, "Provider")
	if err != nil {
		return err
	}

	err = ValidateRequired(opt.Credential.Type, "Credential.Type")
	if err != nil {
		return err
	}

	err = IsValueAuthorized(opt.Credential.Type, allowedOnboardingCiCredentialTypes, "Credential.Type")
	if err != nil {
		return err
	}

	err = ValidateRequired(opt.Credential.Token, "Credential.Token")
	if err != nil {
		return err
	}

	if opt.Options != nil {
		return IsValueAuthorized(opt.Options.TriggerOn, allowedOnboardingCiTriggerOn, "Options.TriggerOn")
	}

	return nil
}

// -----------------------------------------------------------------------------
// Service Methods
// -----------------------------------------------------------------------------

// GetCiConfigurationCapabilities tells which CI configuration features are
// available and which CI providers are supported.
//
// API endpoint: GET /api/v2/onboarding/ci-configuration/capabilities.
// Available in Community Build since 26.12 and Enterprise Edition since 2026.6.
func (s *OnboardingService) GetCiConfigurationCapabilities(ctx context.Context, opt *OnboardingCiConfigurationOptions) (*OnboardingCiConfigurationCapabilities, *http.Response, error) {
	return callV2[OnboardingCiConfigurationCapabilities](ctx, s.client, http.MethodGet, onboardingCiConfigurationPath+"/capabilities", opt, nil)
}

// GetCiConfigurationStatus returns, for each project, the state of the merge or
// pull request that adds a SonarQube analysis to its CI.
//
// API endpoint: GET /api/v2/onboarding/ci-configuration/status.
// Available in Community Build since 26.12 and Enterprise Edition since 2026.6.
func (s *OnboardingService) GetCiConfigurationStatus(ctx context.Context, opt *OnboardingGetCiConfigurationStatusOptions) (*OnboardingCiConfigurationStatusResponse, *http.Response, error) {
	err := s.ValidateGetCiConfigurationStatusOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[OnboardingCiConfigurationStatusResponse](ctx, s.client, http.MethodGet, onboardingCiConfigurationPath+"/status", opt, nil)
}

// ListCiConfigurationRuns lists the most recent CI configuration runs.
// It answers 404 when CI configuration runs are not available (see
// OnboardingCiConfigurationCapabilities.Runs).
//
// API endpoint: GET /api/v2/onboarding/ci-configuration/runs.
// Available in Community Build since 26.12 and Enterprise Edition since 2026.6.
func (s *OnboardingService) ListCiConfigurationRuns(ctx context.Context, opt *OnboardingListCiConfigurationRunsOptions) (*OnboardingCiConfigurationRunsResponse, *http.Response, error) {
	err := s.ValidateListCiConfigurationRunsOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[OnboardingCiConfigurationRunsResponse](ctx, s.client, http.MethodGet, onboardingCiConfigurationRunsPath, opt, nil)
}

// CreateCiConfigurationRun starts a run that adds a SonarQube analysis to the CI
// configuration of the selected repositories, by opening merge or pull requests.
// It answers 404 when CI configuration runs are not available (see
// OnboardingCiConfigurationCapabilities.Runs).
//
// API endpoint: POST /api/v2/onboarding/ci-configuration/runs.
// Available in Community Build since 26.12 and Enterprise Edition since 2026.6.
func (s *OnboardingService) CreateCiConfigurationRun(ctx context.Context, opt *OnboardingCreateCiConfigurationRunOptions) (*OnboardingCreateCiConfigurationRunResponse, *http.Response, error) {
	err := s.ValidateCreateCiConfigurationRunOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	query := &OnboardingCiConfigurationOptions{OrganizationKey: opt.OrganizationKey}

	return callV2[OnboardingCreateCiConfigurationRunResponse](ctx, s.client, http.MethodPost, onboardingCiConfigurationRunsPath, query, opt)
}

// GetCiConfigurationRun returns a CI configuration run.
// It answers 404 when CI configuration runs are not available (see
// OnboardingCiConfigurationCapabilities.Runs).
//
// API endpoint: GET /api/v2/onboarding/ci-configuration/runs/{id}.
// Available in Community Build since 26.12 and Enterprise Edition since 2026.6.
func (s *OnboardingService) GetCiConfigurationRun(ctx context.Context, opt *OnboardingCiConfigurationRunOptions) (*OnboardingCiConfigurationRun, *http.Response, error) {
	err := s.ValidateCiConfigurationRunOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	path, err := v2PathWithID(onboardingCiConfigurationRunsPath, opt.Id, "Id")
	if err != nil {
		return nil, nil, err
	}

	return callV2[OnboardingCiConfigurationRun](ctx, s.client, http.MethodGet, path, opt, nil)
}

// CancelCiConfigurationRun cancels a queued or running CI configuration run.
// It answers 404 when CI configuration runs are not available (see
// OnboardingCiConfigurationCapabilities.Runs).
//
// API endpoint: POST /api/v2/onboarding/ci-configuration/runs/{id}/cancel.
// Available in Community Build since 26.12 and Enterprise Edition since 2026.6.
func (s *OnboardingService) CancelCiConfigurationRun(ctx context.Context, opt *OnboardingCiConfigurationRunOptions) (*http.Response, error) {
	err := s.ValidateCiConfigurationRunOpt(opt)
	if err != nil {
		return nil, err
	}

	path, err := v2PathWithID(onboardingCiConfigurationRunsPath, opt.Id, "Id")
	if err != nil {
		return nil, err
	}

	req, err := s.client.NewSonarQubeV2APIRequest(ctx, http.MethodPost, path+"/cancel", opt, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	return s.client.Do(req, nil)
}

// ListCiConfigurationRunItems lists the per-repository outcome of a CI configuration run.
// It answers 404 when CI configuration runs are not available (see
// OnboardingCiConfigurationCapabilities.Runs).
//
// API endpoint: GET /api/v2/onboarding/ci-configuration/runs/{id}/items.
// Available in Community Build since 26.12 and Enterprise Edition since 2026.6.
func (s *OnboardingService) ListCiConfigurationRunItems(ctx context.Context, opt *OnboardingListCiConfigurationRunItemsOptions) (*OnboardingCiConfigurationItemsResponse, *http.Response, error) {
	err := s.ValidateListCiConfigurationRunItemsOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	path, err := v2PathWithID(onboardingCiConfigurationRunsPath, opt.Id, "Id")
	if err != nil {
		return nil, nil, err
	}

	return callV2[OnboardingCiConfigurationItemsResponse](ctx, s.client, http.MethodGet, path+"/items", opt, nil)
}
