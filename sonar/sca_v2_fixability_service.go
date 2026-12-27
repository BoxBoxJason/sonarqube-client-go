package sonar

import (
	"context"
	"fmt"
	"net/http"
)

// maxScaBulkFixabilityKeys is the largest number of keys accepted by BulkCheckFixability.
const maxScaBulkFixabilityKeys = 100

// allowedScaFixLevels is the set of allowed values for the FixLevels option.
//
//nolint:gochecknoglobals // constant set of allowed values
var allowedScaFixLevels = map[string]struct{}{
	"SAME_PATCH": {},
	"PATCH":      {},
	"MINOR":      {},
	"MAJOR":      {},
	"NO_FIX":     {},
}

// ScaBulkFixabilityOptions contains the request body for the BulkCheckFixability method.
type ScaBulkFixabilityOptions struct {
	// IssueReleaseKeys is the list of dependency risk keys, between 1 and 100. This field is required.
	IssueReleaseKeys []string `json:"issueReleaseKeys"`
}

// ScaBulkFixability represents the response from the BulkCheckFixability method.
type ScaBulkFixability struct {
	// FixableIssueReleaseKeys is the list of risks with a stable complete or partial fix.
	FixableIssueReleaseKeys []string `json:"fixableIssueReleaseKeys,omitempty"`
	// Enabled tells whether the fixability check is enabled.
	Enabled bool `json:"enabled"`
}

// ScaReachabilityLanguagesOptions contains parameters for the GetReachabilityLanguages method.
type ScaReachabilityLanguagesOptions struct {
	// ProjectKey is the project key. This field is required.
	ProjectKey string `json:"projectKey"`
}

// ScaReachabilityLanguages represents the response from the GetReachabilityLanguages method.
type ScaReachabilityLanguages struct {
	// Languages is the list of language keys.
	Languages []string `json:"languages,omitempty"`
}

// ValidateBulkFixabilityOpt validates the options for the BulkCheckFixability method.
func (s *ScaService) ValidateBulkFixabilityOpt(opt *ScaBulkFixabilityOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	if len(opt.IssueReleaseKeys) == 0 {
		return NewValidationError("IssueReleaseKeys", "is required", ErrMissingRequired)
	}

	if len(opt.IssueReleaseKeys) > maxScaBulkFixabilityKeys {
		return NewValidationError("IssueReleaseKeys", fmt.Sprintf("must have at most %d items", maxScaBulkFixabilityKeys), ErrOutOfRange)
	}

	return nil
}

// ValidateReachabilityLanguagesOpt validates the options for the GetReachabilityLanguages method.
func (s *ScaService) ValidateReachabilityLanguagesOpt(opt *ScaReachabilityLanguagesOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	return ValidateRequired(opt.ProjectKey, "ProjectKey")
}

// BulkCheckFixability returns which of the given dependency risks have a stable complete or partial fix.
//
// API endpoint: POST /api/v2/sca/issues-releases/bulk-fixability.
// Enterprise Edition only. Since 2026.6. Marked internal by SonarQube.
func (s *ScaService) BulkCheckFixability(ctx context.Context, opt *ScaBulkFixabilityOptions) (*ScaBulkFixability, *http.Response, error) {
	err := s.ValidateBulkFixabilityOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ScaBulkFixability](ctx, s.client, http.MethodPost, "sca/issues-releases/bulk-fixability", nil, opt)
}

// GetReachabilityLanguages returns the languages supported by the reachability analysis of a project.
//
// API endpoint: GET /api/v2/sca/reachability/supported-languages.
// Enterprise Edition only. Since 2026.6. Marked internal by SonarQube.
func (s *ScaService) GetReachabilityLanguages(ctx context.Context, opt *ScaReachabilityLanguagesOptions) (*ScaReachabilityLanguages, *http.Response, error) {
	err := s.ValidateReachabilityLanguagesOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ScaReachabilityLanguages](ctx, s.client, http.MethodGet, "sca/reachability/supported-languages", opt, nil)
}
