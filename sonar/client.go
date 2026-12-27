package sonar

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/go-querystring/query"
)

// defaultHTTPTimeout is the request timeout applied to the SDK-managed HTTP
// client when the caller does not supply their own *http.Client. It bounds the
// total time of a request (connection, redirects and body read) so a stalled
// connection cannot hang a goroutine indefinitely.
const defaultHTTPTimeout = 30 * time.Second

// =============================================
// TYPES AND STRUCTS
// =============================================

// Client is the SonarQube API client.
//
// A Client is safe for concurrent use by multiple goroutines, including while
// its connection or authentication settings are reconfigured at runtime via the
// SetBaseURL, SetHTTPClient, SetBasicAuth and SetPrivateToken methods (for
// example to rotate a token). The mutable fields those methods touch are guarded
// by mu; everything else is set once at construction and not mutated afterwards.
//
//nolint:govet // fieldalignment: keeping logical field grouping for readability
type Client struct {
	// mu guards the mutable connection and authentication fields below
	// (baseURL, username, password, token, authType, httpClient) so they can be
	// reconfigured concurrently with in-flight requests.
	mu sync.RWMutex

	baseURL         *url.URL
	username        string
	password        string
	token           string
	authType        authType
	httpClient      *http.Client
	retryOptions    *RetryOptions
	transportConfig *TransportConfig
	middlewares     []Middleware
	schemaObserver  SchemaObserver
	userAgent       string
	timeout         time.Duration

	Applications        *ApplicationsService
	AuditLogs           *AuditLogsService
	AlmIntegrations     *AlmIntegrationsService
	AlmSettings         *AlmSettingsService
	AnalysisCache       *AnalysisCacheService
	AnalysisReports     *AnalysisReportsService
	Authentication      *AuthenticationService
	Batch               *BatchService
	Ce                  *CeService
	Components          *ComponentsService
	Developers          *DevelopersService
	DismissMessage      *DismissMessageService
	Duplications        *DuplicationsService
	Emails              *EmailsService
	Favorites           *FavoritesService
	Features            *FeaturesService
	GithubProvisioning  *GithubProvisioningService
	GovernanceReports   *GovernanceReportsService
	Hotspots            *HotspotsService
	Issues              *IssuesService
	L10N                *L10NService
	Editions            *EditionsService
	Languages           *LanguagesService
	Measures            *MeasuresService
	Views               *ViewsService
	Metrics             *MetricsService
	Monitoring          *MonitoringService
	Navigation          *NavigationService
	NewCodePeriods      *NewCodePeriodsService
	Notifications       *NotificationsService
	Permissions         *PermissionsService
	Plugins             *PluginsService
	ProjectAnalyses     *ProjectAnalysesService
	ProjectBadges       *ProjectBadgesService
	ProjectBranches     *ProjectBranchesService
	ProjectDump         *ProjectDumpService
	ProjectLinks        *ProjectLinksService
	ProjectPullRequests *ProjectPullRequestsService
	ProjectTags         *ProjectTagsService
	Projects            *ProjectsService
	Push                *PushService
	Qualitygates        *QualitygatesService
	Qualityprofiles     *QualityprofilesService
	RegulatoryReports   *RegulatoryReportsService
	Rules               *RulesService
	Saml                *SamlService
	SecurityReports     *SecurityReportsService
	ScimManagement      *ScimManagementService
	Server              *ServerService
	Settings            *SettingsService
	Sources             *SourcesService
	Support             *SupportService
	System              *SystemService
	UserGroups          *UserGroupsService
	UserTokens          *UserTokensService
	Users               *UsersService
	Webhooks            *WebhooksService
	Webservices         *WebservicesService

	// V2 contains all V2 API services.
	V2 *ServicesV2
}

// ServicesV2 groups all SonarQube V2 API services.
type ServicesV2 struct {
	// Analysis provides methods for the Analysis V2 API.
	Analysis *AnalysisService
	// Architecture provides methods for the Architecture V2 API.
	Architecture *ArchitectureService
	// Authorizations provides methods for the Authorizations V2 API.
	Authorizations *AuthorizationsService
	// CleanCodePolicy provides methods for the Clean Code Policy V2 API.
	CleanCodePolicy *CleanCodePolicyService
	// Components provides methods for the Components V2 API.
	Components *ComponentsServiceV2
	// DopTranslation provides methods for the Dop Translation V2 API.
	DopTranslation *DopTranslationService
	// FixSuggestions provides methods for the Fix Suggestions V2 API.
	FixSuggestions *FixSuggestionsService
	// History provides methods for the History V2 API.
	History *HistoryService
	// Marketplace provides methods for the Marketplace V2 API.
	Marketplace *MarketplaceService
	// Sca provides methods for the SCA V2 API.
	Sca *ScaService
	// System provides methods for the System V2 API.
	System *SystemServiceV2
	// UsersManagement provides methods for the Users Management V2 API.
	UsersManagement *UsersManagementService

	// Atlassian provides methods for the Atlassian V2 API.
	Atlassian *AtlassianService

	// Entitlements provides methods for the Entitlements V2 API.
	Entitlements *EntitlementsService

	// Integrations provides methods for the Integrations V2 API.
	Integrations *IntegrationsService

	// Issues provides methods for the Issues V2 API.
	Issues *IssuesV2Service

	// Jira provides methods for the Jira V2 API.
	Jira *JiraService

	// Monitoring provides methods for the Monitoring V2 API.
	Monitoring *MonitoringServiceV2

	// SoftwareQualityReports provides methods for the Software Quality Reports V2 API.
	SoftwareQualityReports *SoftwareQualityReportsService

	// A3s provides methods for the A3S V2 API.
	A3s *A3sService

	// Agentic provides methods for the Agentic V2 API.
	Agentic *AgenticService

	// Billing provides methods for the Billing V2 API.
	Billing *BillingService

	// Cag provides methods for the Context Augmentation (CAG) V2 API.
	Cag *CagService

	// Cbom provides methods for the Cryptographic Bill of Materials (CBOM) V2 API.
	Cbom *CbomService

	// Dashboards provides methods for the Dashboards V2 API.
	Dashboards *DashboardsService

	// DetectionAgent provides methods for the Detection Agent V2 API.
	DetectionAgent *DetectionAgentService

	// LlmConnectivity provides methods for the LLM Connectivity V2 API.
	LlmConnectivity *LlmConnectivityService

	// Onboarding provides methods for the Onboarding V2 API.
	Onboarding *OnboardingService

	// RemediationAgent provides methods for the Remediation Agent V2 API.
	RemediationAgent *RemediationAgentService

	// SecurityAlerts provides methods for the Security Alerts V2 API.
	SecurityAlerts *SecurityAlertsService
}

// ClientCreateOptions contains options for creating a new Client.
// Everything is optional and will not throw an error if not provided.
type ClientCreateOptions struct {
	// URL is the base API URL for the SonarQube instance.
	URL *string
	// Username is the username for basic authentication.
	Username *string
	// Password is the password for basic authentication.
	Password *string
	// Token is the token for private token authentication.
	Token *string
	// HttpClient is the HTTP client to use for API requests.
	HttpClient *http.Client
	// UserAgent is the User-Agent header to use for API requests.
	UserAgent *string
	// Timeout sets the request timeout on the SDK-managed HTTP client.
	// Ignored when HttpClient is also set. A zero value keeps the default of
	// defaultHTTPTimeout.
	Timeout *time.Duration
}

// ClientOptionFunc can be used to customize a new SonarQube API client.
type ClientOptionFunc func(*Client) error

// =============================================
// CLIENT INITIALIZATION
// =============================================

// NewClient creates a new SonarQube API client. createOpts can be used to
// provide initial configuration options. Additional functional options can be
// provided via options.
//
//nolint:exhaustruct // Fields initialized dynamically via options and initServices
func NewClient(createOpts *ClientCreateOptions, options ...ClientOptionFunc) (*Client, error) {
	client := &Client{}

	err := applyCreateOptions(client, createOpts)
	if err != nil {
		return nil, err
	}

	err = applyFunctionalOptions(client, options)
	if err != nil {
		return nil, err
	}

	err = setDefaults(client)
	if err != nil {
		return nil, err
	}

	initServices(client)

	return client, nil
}

// applyCreateOptions applies initial configuration options to the client.
func applyCreateOptions(client *Client, createOpts *ClientCreateOptions) error {
	if createOpts == nil {
		return nil
	}

	if createOpts.Token != nil {
		client.token = *createOpts.Token
		client.authType = privateToken
	}

	if createOpts.Username != nil && createOpts.Password != nil {
		client.username = *createOpts.Username
		client.password = *createOpts.Password
		client.authType = basicAuth
	}

	if createOpts.URL != nil {
		err := client.SetBaseURL(createOpts.URL)
		if err != nil {
			return err
		}
	}

	assignPtrIfNotNil(&client.httpClient, createOpts.HttpClient)
	assignIfNotNil(&client.userAgent, createOpts.UserAgent)

	if createOpts.Timeout != nil {
		err := WithTimeout(*createOpts.Timeout)(client)
		if err != nil {
			return err
		}
	}

	return nil
}

// applyFunctionalOptions applies functional options to the client.
func applyFunctionalOptions(client *Client, options []ClientOptionFunc) error {
	for _, option := range options {
		err := option(client)
		if err != nil {
			return err
		}
	}

	return nil
}

// setDefaults sets default values for the client if not provided.
func setDefaults(client *Client) error {
	if client.baseURL == nil {
		defaultURL := defaultBaseURL

		err := client.SetBaseURL(&defaultURL)
		if err != nil {
			return err
		}
	}

	if client.httpClient == nil {
		client.httpClient = newDefaultHTTPClient(client.timeout, client.transportConfig)
	}

	applyTransportWrappers(client)

	if client.userAgent == "" {
		client.userAgent = buildUserAgent()
	}

	return nil
}

// newDefaultHTTPClient builds the SDK-managed HTTP client used when the caller
// does not supply their own via WithHTTPClient. A fresh *http.Client is created
// (rather than reusing http.DefaultClient) so the timeout never leaks onto the
// shared global client. A nil Transport falls back to http.DefaultTransport at
// request time.
func newDefaultHTTPClient(timeout time.Duration, cfg *TransportConfig) *http.Client {
	if timeout == 0 {
		timeout = defaultHTTPTimeout
	}

	var transport http.RoundTripper
	if cfg != nil {
		transport = buildTransport(*cfg)
	}

	//nolint:exhaustruct // Jar and CheckRedirect intentionally left at zero values
	return &http.Client{Transport: transport, Timeout: timeout}
}

// applyTransportWrappers wraps the client transport with middleware and retry.
// Middleware is applied first so that retry sits outermost: each retry attempt
// therefore passes through the full middleware chain, letting middleware observe
// every individual attempt rather than just the first one.
func applyTransportWrappers(client *Client) {
	if len(client.middlewares) > 0 {
		clone := *client.httpClient
		clone.Transport = applyMiddlewares(baseTransport(client.httpClient), client.middlewares)
		client.httpClient = &clone
	}

	if client.retryOptions != nil {
		clone := *client.httpClient
		clone.Transport = &retryRoundTripper{base: baseTransport(client.httpClient), opts: *client.retryOptions}
		client.httpClient = &clone
	}
}

// baseTransport returns the client's transport, falling back to
// http.DefaultTransport when none is set.
func baseTransport(httpClient *http.Client) http.RoundTripper {
	if httpClient.Transport != nil {
		return httpClient.Transport
	}

	return http.DefaultTransport
}

// WithToken is a ClientOptionFunc that sets the token for private token authentication.
func WithToken(token string) ClientOptionFunc {
	return func(c *Client) error {
		c.token = token
		c.authType = privateToken

		return nil
	}
}

// WithBasicAuth is a ClientOptionFunc that sets the username and password for basic authentication.
func WithBasicAuth(username, password string) ClientOptionFunc {
	return func(c *Client) error {
		c.username = username
		c.password = password
		c.authType = basicAuth

		return nil
	}
}

// WithBaseURL is a ClientOptionFunc that sets the base URL for API requests to a custom endpoint.
// urlStr should always be specified with a trailing slash.
func WithBaseURL(urlStr string) ClientOptionFunc {
	return func(c *Client) error {
		return c.SetBaseURL(&urlStr)
	}
}

// WithHTTPClient is a ClientOptionFunc that sets the HTTP client for API requests.
func WithHTTPClient(httpClient *http.Client) ClientOptionFunc {
	return func(c *Client) error {
		c.httpClient = httpClient

		return nil
	}
}

// WithTransportConfig is a ClientOptionFunc that configures the SDK-managed HTTP
// transport. It is ignored when WithHTTPClient is also used.
func WithTransportConfig(cfg TransportConfig) ClientOptionFunc {
	return func(c *Client) error {
		c.transportConfig = &cfg

		return nil
	}
}

// WithMiddleware is a ClientOptionFunc that appends HTTP transport middleware to
// the client. Middleware is applied outermost-first: middlewares[0] wraps the
// rest of the chain. When WithHTTPClient is also used, middleware wraps that
// client's transport.
func WithMiddleware(middlewares ...Middleware) ClientOptionFunc {
	return func(client *Client) error {
		for i, mw := range middlewares {
			if mw == nil {
				return fmt.Errorf("WithMiddleware: middleware at index %d is nil", i)
			}
		}

		client.middlewares = append(client.middlewares, middlewares...)

		return nil
	}
}

// WithUserAgent is a ClientOptionFunc that sets the User-Agent header for API requests.
func WithUserAgent(userAgent string) ClientOptionFunc {
	return func(c *Client) error {
		c.userAgent = userAgent

		return nil
	}
}

// WithTimeout is a ClientOptionFunc that sets the request timeout on the
// SDK-managed HTTP client. It bounds the total duration of each request. A zero
// value keeps the default of defaultHTTPTimeout; pass a custom *http.Client via
// WithHTTPClient if you need to disable the timeout entirely. It is ignored when
// WithHTTPClient is also used.
func WithTimeout(timeout time.Duration) ClientOptionFunc {
	return func(c *Client) error {
		if timeout < 0 {
			return fmt.Errorf("WithTimeout: timeout must not be negative, got %s", timeout)
		}

		c.timeout = timeout

		return nil
	}
}

// WithSchemaObserver is a ClientOptionFunc that registers a callback invoked
// after every successfully decoded API response with any SchemaMismatch found
// between the raw response body and the destination struct. It is intended
// for test suites that want strict validation that the SDK's modeled response
// types still match what the SonarQube API actually returns; it has no effect
// on decoding itself and is nil (disabled) by default.
func WithSchemaObserver(observer SchemaObserver) ClientOptionFunc {
	return func(c *Client) error {
		if observer == nil {
			return errors.New("WithSchemaObserver: observer must not be nil")
		}

		c.schemaObserver = observer

		return nil
	}
}

// =============================================
// SETTERS
// =============================================

// SetBaseURL sets the base URL for API requests to a custom endpoint.
// urlStr should always be specified with a trailing slash.
func (c *Client) SetBaseURL(urlStr *string) error {
	if urlStr == nil {
		return errors.New("urlStr cannot be nil")
	}

	// Work on a local copy to avoid mutating the caller-provided string.
	value := *urlStr

	// Make sure the given URL ends with a slash.
	if !strings.HasSuffix(value, "/") {
		value += "/"
	}

	baseURL, err := url.Parse(value)
	if err != nil {
		return fmt.Errorf("failed to parse URL: %w", err)
	}

	c.mu.Lock()
	c.baseURL = baseURL
	c.mu.Unlock()

	return nil
}

// SetHTTPClient sets the HTTP client for API requests.
func (c *Client) SetHTTPClient(httpClient *http.Client) {
	c.mu.Lock()
	c.httpClient = httpClient
	c.mu.Unlock()
}

// SetBasicAuth sets the username and password for basic authentication.
func (c *Client) SetBasicAuth(username, password string) {
	c.mu.Lock()
	c.username = username
	c.password = password
	c.authType = basicAuth
	c.mu.Unlock()
}

// SetPrivateToken sets the token for private token authentication.
func (c *Client) SetPrivateToken(token string) {
	c.mu.Lock()
	c.token = token
	c.authType = privateToken
	c.mu.Unlock()
}

// =============================================
// GETTERS
// =============================================

// BaseURL returns a copy of the base URL.
func (c *Client) BaseURL() *url.URL {
	c.mu.RLock()
	defer c.mu.RUnlock()

	baseURLCopy := *c.baseURL

	return &baseURLCopy
}

// =============================================
// HELPER FUNCTIONS
// =============================================

// initServices initializes all service instances for the client.
//
//nolint:funlen // necessary to initialize all services
func initServices(client *Client) {
	client.Applications = &ApplicationsService{client: client}
	client.AuditLogs = &AuditLogsService{client: client}
	client.AlmIntegrations = &AlmIntegrationsService{client: client}
	client.AlmSettings = &AlmSettingsService{client: client}
	client.AnalysisCache = &AnalysisCacheService{client: client}
	client.AnalysisReports = &AnalysisReportsService{client: client}
	client.Authentication = &AuthenticationService{client: client}
	client.Batch = &BatchService{client: client}
	client.Ce = &CeService{client: client}
	client.Components = &ComponentsService{client: client}
	client.Developers = &DevelopersService{client: client}
	client.DismissMessage = &DismissMessageService{client: client}
	client.Duplications = &DuplicationsService{client: client}
	client.Emails = &EmailsService{client: client}
	client.Favorites = &FavoritesService{client: client}
	client.Features = &FeaturesService{client: client}
	client.GithubProvisioning = &GithubProvisioningService{client: client}
	client.GovernanceReports = &GovernanceReportsService{client: client}
	client.Hotspots = &HotspotsService{client: client}
	client.Issues = &IssuesService{client: client}
	client.L10N = &L10NService{client: client}
	client.Editions = &EditionsService{client: client}
	client.Languages = &LanguagesService{client: client}
	client.Measures = &MeasuresService{client: client}
	client.Views = &ViewsService{client: client}
	client.Metrics = &MetricsService{client: client}
	client.Monitoring = &MonitoringService{client: client}
	client.Navigation = &NavigationService{client: client}
	client.NewCodePeriods = &NewCodePeriodsService{client: client}
	client.Notifications = &NotificationsService{client: client}
	client.Permissions = &PermissionsService{client: client}
	client.Plugins = &PluginsService{client: client}
	client.ProjectAnalyses = &ProjectAnalysesService{client: client}
	client.ProjectBadges = &ProjectBadgesService{client: client}
	client.ProjectBranches = &ProjectBranchesService{client: client}
	client.ProjectDump = &ProjectDumpService{client: client}
	client.ProjectLinks = &ProjectLinksService{client: client}
	client.ProjectPullRequests = &ProjectPullRequestsService{client: client}
	client.ProjectTags = &ProjectTagsService{client: client}
	client.Projects = &ProjectsService{client: client}
	client.Push = &PushService{client: client}
	client.Qualitygates = &QualitygatesService{client: client}
	client.Qualityprofiles = &QualityprofilesService{client: client}
	client.RegulatoryReports = &RegulatoryReportsService{client: client}
	client.Rules = &RulesService{client: client}
	client.Saml = &SamlService{client: client}
	client.SecurityReports = &SecurityReportsService{client: client}
	client.ScimManagement = &ScimManagementService{client: client}
	client.Server = &ServerService{client: client}
	client.Settings = &SettingsService{client: client}
	client.Sources = &SourcesService{client: client}
	client.Support = &SupportService{client: client}
	client.System = &SystemService{client: client}
	client.UserGroups = &UserGroupsService{client: client}
	client.UserTokens = &UserTokensService{client: client}
	client.Users = &UsersService{client: client}
	client.Webhooks = &WebhooksService{client: client}
	client.Webservices = &WebservicesService{client: client}

	initServicesV2(client)
}

// initServicesV2 initializes all V2 service instances for the client.
func initServicesV2(client *Client) {
	client.V2 = &ServicesV2{
		Analysis:               &AnalysisService{client: client},
		Architecture:           &ArchitectureService{client: client},
		Atlassian:              &AtlassianService{client: client},
		Authorizations:         &AuthorizationsService{client: client},
		CleanCodePolicy:        &CleanCodePolicyService{client: client},
		Components:             &ComponentsServiceV2{client: client},
		DopTranslation:         &DopTranslationService{client: client},
		Entitlements:           &EntitlementsService{client: client},
		FixSuggestions:         &FixSuggestionsService{client: client},
		History:                &HistoryService{client: client},
		Integrations:           &IntegrationsService{client: client},
		Issues:                 &IssuesV2Service{client: client},
		Jira:                   &JiraService{client: client},
		Marketplace:            &MarketplaceService{client: client},
		Monitoring:             &MonitoringServiceV2{client: client},
		Sca:                    &ScaService{client: client},
		SoftwareQualityReports: &SoftwareQualityReportsService{client: client},
		System:                 &SystemServiceV2{client: client},
		UsersManagement:        &UsersManagementService{client: client},
		A3s:                    &A3sService{client: client},
		Agentic:                &AgenticService{client: client},
		Billing:                &BillingService{client: client},
		Cag:                    &CagService{client: client},
		Cbom:                   &CbomService{client: client},
		Dashboards:             &DashboardsService{client: client},
		DetectionAgent:         &DetectionAgentService{client: client},
		LlmConnectivity:        &LlmConnectivityService{client: client},
		Onboarding:             &OnboardingService{client: client},
		RemediationAgent:       &RemediationAgentService{client: client},
		SecurityAlerts:         &SecurityAlertsService{client: client},
	}
}

// SonarAPIRequestParameters contains parameters for making a SonarQube API
// request. This struct is the unified way to provide parameters to
// NewSonarQubeAPIRequest. For most use cases, prefer the version-specific
// helpers NewSonarQubeV1APIRequest and NewSonarQubeV2APIRequest which handle
// query encoding and path prefixing automatically.
//
//nolint:govet // fieldalignment: keeping logical field grouping for readability
type SonarAPIRequestParameters struct {
	// Method is the HTTP method to use for the request (e.g. http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete).
	// Defaults to http.MethodGet if empty.
	Method string
	// Path is the URL path for the API endpoint, relative to the base URL
	// (e.g. "components/search" for V1 or "v2/system/health" for V2).
	// It is read as percent-encoded: escape identifiers with url.PathEscape.
	// This field is required.
	Path string
	// RawQuery contains pre-encoded URL query parameters to include in the
	// request URL. Use the version-specific helpers which encode query structs
	// automatically based on the appropriate struct tag convention.
	RawQuery url.Values
	// Headers is a map of additional HTTP headers to include in the request.
	// Default is no additional headers beyond the standard Accept, Content-Type,
	// authentication and User-Agent headers.
	Headers map[string]string
	// Body is the request body to include in the API request. It will be
	// JSON-encoded if not nil.
	Body any
	// RootPath resolves Path against the server root instead of the client's
	// API base path (which always ends in "api/"). A handful of legacy
	// endpoints (e.g. the SAML assertion consumer service) are mounted
	// directly on the server root rather than under "api/"; this flag lets
	// those requests reach the correct URL.
	RootPath bool
}

// NewSonarQubeAPIRequest creates a new API request based on the provided
// SonarAPIRequestParameters. It applies default values for any missing
// parameters, sets authentication and standard headers, and returns an
// http.Request ready to be sent.
//
// For most use cases, prefer the version-specific helpers:
//   - NewSonarQubeV1APIRequest for V1 API endpoints (go-querystring encoding).
//   - NewSonarQubeV2APIRequest for V2 API endpoints (JSON-tag encoding, body support).
func (c *Client) NewSonarQubeAPIRequest(ctx context.Context, params SonarAPIRequestParameters) (*http.Request, error) {
	method := http.MethodGet
	if params.Method != "" {
		method = params.Method
	}

	if params.Path == "" {
		return nil, errors.New("path is required in SonarAPIRequestParameters")
	}

	requestURL := c.buildRequestURL(params)

	bodyReader, err := marshalBody(params.Body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, method, requestURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setRequestHeaders(req, method, params.Headers)

	return req, nil
}

// NewSonarQubeV1APIRequest creates a V1 API request. The path is resolved
// relative to the client base URL. If opt is non-nil, it is encoded as URL
// query parameters using go-querystring struct tags and appended to the
// request URL.
func (c *Client) NewSonarQubeV1APIRequest(ctx context.Context, method, path string, opt any) (*http.Request, error) {
	var rawQuery url.Values

	if opt != nil {
		var err error

		rawQuery, err = query.Values(opt)
		if err != nil {
			return nil, fmt.Errorf("failed to encode query values: %w", err)
		}
	}

	//nolint:exhaustruct // Headers and Body intentionally unset for V1 requests
	return c.NewSonarQubeAPIRequest(ctx, SonarAPIRequestParameters{
		Method:   method,
		Path:     path,
		RawQuery: rawQuery,
	})
}

// NewSonarQubeV2APIRequest creates a V2 API request. The path is resolved
// relative to the client base URL with the "v2/" prefix automatically
// prepended. If queryOpt is non-nil, it is encoded as URL query parameters
// using JSON struct tags. If body is non-nil, it is JSON-marshaled and used
// as the request body.
func (c *Client) NewSonarQubeV2APIRequest(ctx context.Context, method, path string, queryOpt any, body any) (*http.Request, error) {
	var rawQuery url.Values

	if queryOpt != nil {
		var err error

		rawQuery, err = jsonStructToQueryValues(queryOpt)
		if err != nil {
			return nil, err
		}
	}

	//nolint:exhaustruct // Headers intentionally unset for V2 requests
	return c.NewSonarQubeAPIRequest(ctx, SonarAPIRequestParameters{
		Method:   method,
		Path:     v2BasePath + path,
		RawQuery: rawQuery,
		Body:     body,
	})
}

// Do sends an API request and returns the API response. The API response is
// JSON decoded and stored in the value pointed to by v, or returned as an
// error if an API error has occurred. If v implements the io.Writer
// interface, the raw response body will be written to v, without attempting to
// first decode it.
func (c *Client) Do(req *http.Request, dest any) (*http.Response, error) {
	c.mu.RLock()
	httpClient := c.httpClient
	c.mu.RUnlock()

	if c.schemaObserver == nil {
		return Do(httpClient, req, dest)
	}

	endpoint := fmt.Sprintf("%s %s", req.Method, requestEndpoint(req))

	return doWithBodyObserver(httpClient, req, dest, func(data []byte) {
		mismatches, err := CheckSchema(endpoint, data, dest)
		if err != nil {
			return
		}

		c.schemaObserver(endpoint, mismatches)
	})
}

// =============================================
// UNEXPORTED HELPERS
// =============================================

// buildRequestURL constructs the full URL from the base URL, path and query
// parameters provided in the request parameters.
func (c *Client) buildRequestURL(params SonarAPIRequestParameters) string {
	c.mu.RLock()
	baseURLCopy := *c.baseURL
	c.mu.RUnlock()

	if params.RootPath {
		baseURLCopy.Path = strings.TrimSuffix(baseURLCopy.Path, "api/")
	}

	appendEscapedPath(&baseURLCopy, params.Path)

	if params.RawQuery != nil {
		baseURLCopy.RawQuery = params.RawQuery.Encode()
	}

	return baseURLCopy.String()
}

// appendEscapedPath appends a percent-encoded path to the URL. Both Path and
// RawPath are set so that escape sequences, such as those produced by
// url.PathEscape, are sent as they are instead of being escaped a second time.
// A path that is not valid percent-encoding is appended literally.
func appendEscapedPath(target *url.URL, path string) {
	escaped := target.EscapedPath() + path

	decoded, err := url.PathUnescape(escaped)
	if err != nil {
		target.Path += path
		target.RawPath = ""

		return
	}

	target.Path = decoded
	target.RawPath = escaped
}

// marshalBody encodes the request body if non-nil. Returns http.NoBody when
// body is nil. A url.Values body is encoded as
// "application/x-www-form-urlencoded" (the wire format expected by endpoints
// that mimic HTML form posts, such as SAML assertion callbacks); callers must
// pair this with a matching Content-Type header since the default set by
// setRequestHeaders is "application/json". An io.Reader body is streamed as-is,
// which lets callers pre-encode a payload (e.g. a multipart/form-data upload)
// and supply the matching Content-Type header themselves. Any other body type
// is JSON-encoded.
func marshalBody(body any) (io.Reader, error) {
	if body == nil {
		return http.NoBody, nil
	}

	if values, ok := body.(url.Values); ok {
		return strings.NewReader(values.Encode()), nil
	}

	if reader, ok := body.(io.Reader); ok {
		return reader, nil
	}

	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	return bytes.NewReader(data), nil
}

// setRequestHeaders applies Content-Type, Accept, authentication and
// User-Agent headers to the request. Custom headers are applied last so
// callers can override defaults.
func (c *Client) setRequestHeaders(req *http.Request, method string, extraHeaders map[string]string) {
	// Set Content-Type based on HTTP method.
	switch method {
	case http.MethodPatch:
		req.Header.Set("Content-Type", "application/merge-patch+json")
	case http.MethodPost, http.MethodPut:
		req.Header.Set("Content-Type", "application/json")
	}

	req.Header.Set("Accept", "application/json")

	// Snapshot the authentication fields under the read lock so concurrent
	// reconfiguration (e.g. a token rotation via SetPrivateToken) cannot race
	// with request building.
	c.mu.RLock()
	authMethod := c.authType
	username, password, token := c.username, c.password, c.token
	c.mu.RUnlock()

	// Set authentication headers.
	switch authMethod {
	case basicAuth:
		req.SetBasicAuth(username, password)
	case privateToken:
		req.SetBasicAuth(token, "")
	}

	req.Header.Set("User-Agent", c.userAgent)

	// Apply any additional custom headers.
	for key, value := range extraHeaders {
		req.Header.Set(key, value)
	}
}
