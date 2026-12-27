package sonar

import (
	"context"
	"fmt"
	"net/http"
)

const (
	// ArchitectureAssertionKindDeny forbids the relationships matched by an assertion.
	ArchitectureAssertionKindDeny = "DENY"
	// ArchitectureAssertionKindExclusiveAllow only allows the relationships matched by an assertion.
	ArchitectureAssertionKindExclusiveAllow = "EXCLUSIVE_ALLOW"

	// ArchitectureFindingTypeStructuralDeviation is a component that does not match the intended architecture.
	ArchitectureFindingTypeStructuralDeviation = "structuralDeviation"
	// ArchitectureFindingTypeRelationshipDeviation is a dependency the intended architecture does not allow.
	ArchitectureFindingTypeRelationshipDeviation = "relationshipDeviation"
	// ArchitectureFindingTypeAssertionDeviation is a dependency that violates an assertion.
	ArchitectureFindingTypeAssertionDeviation = "assertionDeviation"
	// ArchitectureFindingTypeTangle is a dependency cycle.
	ArchitectureFindingTypeTangle = "tangle"
	// ArchitectureFindingTypeOversizedComponent is a component with too many artifacts.
	ArchitectureFindingTypeOversizedComponent = "oversizedComponent"
	// ArchitectureFindingTypeWeakTangle is a weak dependency cycle.
	ArchitectureFindingTypeWeakTangle = "weakTangle"
	// ArchitectureFindingTypeSplitResponsibility is a component made of independent fragments.
	ArchitectureFindingTypeSplitResponsibility = "splitResponsibility"

	// ArchitectureFindingCategoryDeviation groups the deviation finding types.
	ArchitectureFindingCategoryDeviation = "deviation"
	// ArchitectureFindingCategoryFlaw groups the tangle and oversizedComponent finding types.
	ArchitectureFindingCategoryFlaw = "flaw"
	// ArchitectureFindingCategorySmell groups the weakTangle and splitResponsibility finding types.
	ArchitectureFindingCategorySmell = "smell"

	// maxArchitecturePageSize is the largest page size accepted by the architecture endpoints.
	maxArchitecturePageSize = 1000

	architectureAssertionsPath                  = "architecture/assertions"
	architectureOrganizationModelsPath          = "architecture/organization-models"
	architectureProjectDirectivesPath           = "architecture/project-directives"
	architectureProjectIntendedPath             = "architecture/project-intended-architectures"
	architectureDeprecatedIntendedArchitectures = "architecture/intended-architectures"
)

//nolint:gochecknoglobals // constant sets of allowed values
var (
	allowedArchitectureAssertionKinds = map[string]struct{}{
		ArchitectureAssertionKindDeny:           {},
		ArchitectureAssertionKindExclusiveAllow: {},
	}
	allowedArchitectureFindingTypes = map[string]struct{}{
		ArchitectureFindingTypeStructuralDeviation:   {},
		ArchitectureFindingTypeRelationshipDeviation: {},
		ArchitectureFindingTypeAssertionDeviation:    {},
		ArchitectureFindingTypeTangle:                {},
		ArchitectureFindingTypeOversizedComponent:    {},
		ArchitectureFindingTypeWeakTangle:            {},
		ArchitectureFindingTypeSplitResponsibility:   {},
	}
	allowedArchitectureFindingCategories = map[string]struct{}{
		ArchitectureFindingCategoryDeviation: {},
		ArchitectureFindingCategoryFlaw:      {},
		ArchitectureFindingCategorySmell:     {},
	}
)

// -----------------------------------------------------------------------------
// Assertion Types
// -----------------------------------------------------------------------------

// ArchitectureAssertionCondition describes the sources and targets an assertion relates.
type ArchitectureAssertionCondition struct {
	// Language is the language the condition applies to. Allowed values: java, js, ts, py, cs.
	Language string `json:"language,omitempty"`
	// From is the list of qualifier patterns identifying the source.
	From []string `json:"from,omitempty"`
	// To is the list of qualifier patterns identifying the target.
	To []string `json:"to,omitempty"`
}

// ArchitectureAssertion represents an organization-wide architecture assertion.
type ArchitectureAssertion struct {
	// Id is the assertion identifier.
	Id string `json:"id,omitempty"`
	// Kind is the assertion kind. Possible values: DENY, EXCLUSIVE_ALLOW.
	Kind string `json:"kind,omitempty"`
	// Message is the message of the raised issues.
	Message string `json:"message,omitempty"`
	// Name is the display name.
	Name string `json:"name,omitempty"`
	// OrganizationId is the UUID of the organization.
	OrganizationId string `json:"organizationId,omitempty"`
	// FromToConditions is the list of relationships the assertion applies to.
	FromToConditions []ArchitectureAssertionCondition `json:"fromToConditions,omitempty"`
}

// ArchitectureAssertionsList represents the response from the ListAssertions method.
type ArchitectureAssertionsList struct {
	// Assertions is the list of assertions of the organization.
	Assertions []ArchitectureAssertion `json:"assertions,omitempty"`
}

// ArchitectureListAssertionsOptions contains parameters for the ListAssertions method.
type ArchitectureListAssertionsOptions struct {
	// OrganizationId is the UUID of the organization. This field is required.
	OrganizationId string `json:"organizationId"`
}

// ArchitectureCreateAssertionOptions contains the request body for the CreateAssertion method.
type ArchitectureCreateAssertionOptions struct {
	// Kind is the assertion kind. This field is required. Allowed values: DENY, EXCLUSIVE_ALLOW.
	Kind string `json:"kind"`
	// Message is the message of the raised issues, up to 4000 characters. This field is required.
	Message string `json:"message"`
	// Name is the display name, up to 255 characters. This field is required.
	Name string `json:"name"`
	// OrganizationId is the UUID of the organization. Defaults to the default organization.
	OrganizationId string `json:"organizationId,omitempty"`
	// FromToConditions is the list of relationships the assertion applies to. At least one is required.
	FromToConditions []ArchitectureAssertionCondition `json:"fromToConditions"`
}

// ArchitectureUpdateAssertionOptions contains the merge-patch request body for the UpdateAssertion method.
// Omitted fields are left unchanged.
type ArchitectureUpdateAssertionOptions struct {
	// Kind is the assertion kind. Allowed values: DENY, EXCLUSIVE_ALLOW.
	Kind string `json:"kind,omitempty"`
	// Message is the message of the raised issues, up to 4000 characters.
	Message string `json:"message,omitempty"`
	// Name is the display name, up to 255 characters.
	Name string `json:"name,omitempty"`
	// FromToConditions replaces the list of relationships the assertion applies to.
	FromToConditions []ArchitectureAssertionCondition `json:"fromToConditions,omitempty"`
}

// -----------------------------------------------------------------------------
// Organization Model Types
// -----------------------------------------------------------------------------

// ArchitectureOrganizationModelComponent is a component placed in an organization model.
type ArchitectureOrganizationModelComponent struct {
	// Id is the identifier of an organization component (project or placeholder).
	Id string `json:"id,omitempty"`
	// Description is the component description, up to 1000 characters.
	Description string `json:"description,omitempty"`
}

// ArchitectureOrganizationModelGraph is the intended architecture of an organization.
type ArchitectureOrganizationModelGraph struct {
	// Components is the list of components, with unique ids.
	Components []ArchitectureOrganizationModelComponent `json:"components,omitempty"`
	// Constraints is the list of allowed relationships between the components, by component id.
	Constraints []ArchitectureConstraint `json:"constraints,omitempty"`
}

// ArchitectureOrganizationModel represents a stored organization model.
type ArchitectureOrganizationModel struct {
	// Id is the model identifier.
	Id string `json:"id,omitempty"`
	// OrganizationId is the UUID of the organization.
	OrganizationId string `json:"organizationId,omitempty"`
	// LastUpdate is the date of the last update (ISO 8601).
	LastUpdate string `json:"lastUpdate,omitempty"`
	// Graph is the intended architecture of the organization.
	Graph ArchitectureOrganizationModelGraph `json:"graph,omitzero"`
}

// ArchitectureOrganizationModelsList represents the response from the ListOrganizationModels method.
type ArchitectureOrganizationModelsList struct {
	// Results is the list of organization models. An organization has at most one.
	Results []ArchitectureOrganizationModel `json:"results,omitempty"`
}

// ArchitectureListOrganizationModelsOptions contains parameters for the ListOrganizationModels method.
type ArchitectureListOrganizationModelsOptions struct {
	// OrganizationId is the UUID of the organization. This field is required.
	OrganizationId string `json:"organizationId"`
}

// ArchitectureCreateOrganizationModelOptions contains the request body for the CreateOrganizationModel method.
type ArchitectureCreateOrganizationModelOptions struct {
	// OrganizationId is the UUID of the organization. This field is required.
	OrganizationId string `json:"organizationId"`
	// Graph is the intended architecture of the organization.
	Graph ArchitectureOrganizationModelGraph `json:"graph"`
}

// ArchitectureUpdateOrganizationModelOptions contains the merge-patch request body for the
// UpdateOrganizationModel method.
type ArchitectureUpdateOrganizationModelOptions struct {
	// Graph replaces the intended architecture of the organization.
	Graph ArchitectureOrganizationModelGraph `json:"graph"`
}

// -----------------------------------------------------------------------------
// Project Directive Types
// -----------------------------------------------------------------------------

// ArchitectureProjectDirective represents a directive stored for a project.
type ArchitectureProjectDirective struct {
	// Id is the directive identifier.
	Id string `json:"id,omitempty"`
	// ProjectId is the project UUID.
	ProjectId string `json:"projectId,omitempty"`
	// Type is the directive type. Possible values: REMOVE_EDGE, RENAME_NODE, MOVE_NODE.
	Type string `json:"type,omitempty"`
	// Ecosystem is the language. Possible values: java, js, ts, py, cs.
	Ecosystem string `json:"ecosystem,omitempty"`
	// GraphType is the graph type. Possible values: file_graph, namespace_graph.
	GraphType string `json:"graphType,omitempty"`
	// FromNodeKey is the key of the dependency source node.
	FromNodeKey string `json:"fromNodeKey,omitempty"`
	// ToNodeKey is the key of the dependency target node.
	ToNodeKey string `json:"toNodeKey,omitempty"`
	// GraphPerspective is the key of the graph perspective the node keys refer to.
	GraphPerspective string `json:"graphPerspective,omitempty"`
	// Description is the directive description.
	Description string `json:"description,omitempty"`
	// Origin is the provenance tag of the directive.
	Origin string `json:"origin,omitempty"`
}

// ArchitectureProjectDirectivesList represents the response from the ListProjectDirectives method.
type ArchitectureProjectDirectivesList struct {
	// ProjectDirectives is the current page of directives, oldest first.
	ProjectDirectives []ArchitectureProjectDirective `json:"projectDirectives,omitempty"`
	// Page contains pagination information.
	Page PageResponseV2 `json:"page,omitzero"`
}

// ArchitectureListProjectDirectivesOptions contains parameters for the ListProjectDirectives method.
//
//nolint:govet // fieldalignment: embedded pagination is kept first for readability
type ArchitectureListProjectDirectivesOptions struct {
	PaginationParamsV2

	// ProjectId is the project UUID. This field is required.
	ProjectId string `json:"projectId"`
}

// ArchitectureCreateProjectDirectiveOptions contains the request body for the CreateProjectDirective method.
type ArchitectureCreateProjectDirectiveOptions struct {
	// ProjectId is the project UUID. This field is required.
	ProjectId string `json:"projectId"`
	// Type is the directive type. This field is required.
	// Allowed values: REMOVE_EDGE, RENAME_NODE, MOVE_NODE.
	Type string `json:"type"`
	// Ecosystem is the language. This field is required. Allowed values: java, js, ts, py, cs.
	Ecosystem string `json:"ecosystem"`
	// GraphType is the graph type. This field is required. Allowed values: file_graph, namespace_graph.
	GraphType string `json:"graphType"`
	// FromNodeKey is the key of the dependency source node, up to 1000 characters. This field is required.
	FromNodeKey string `json:"fromNodeKey"`
	// ToNodeKey is the key of the dependency target node, up to 1000 characters. This field is required.
	ToNodeKey string `json:"toNodeKey"`
	// GraphPerspective is the key of the graph perspective the node keys refer to.
	GraphPerspective string `json:"graphPerspective,omitempty"`
	// Description is the directive description, up to 10000 characters.
	Description string `json:"description,omitempty"`
	// Origin is the provenance tag of the directive.
	Origin string `json:"origin,omitempty"`
}

// ArchitectureUpdateProjectDirectiveOptions contains the merge-patch request body for the
// UpdateProjectDirective method. GraphPerspective, Description and Origin keep their current value when
// empty.
type ArchitectureUpdateProjectDirectiveOptions struct {
	// Type is the directive type. This field is required.
	// Allowed values: REMOVE_EDGE, RENAME_NODE, MOVE_NODE.
	Type string `json:"type"`
	// Ecosystem is the language. This field is required. Allowed values: java, js, ts, py, cs.
	Ecosystem string `json:"ecosystem"`
	// GraphType is the graph type. This field is required. Allowed values: file_graph, namespace_graph.
	GraphType string `json:"graphType"`
	// FromNodeKey is the key of the dependency source node, up to 1000 characters. This field is required.
	FromNodeKey string `json:"fromNodeKey"`
	// ToNodeKey is the key of the dependency target node, up to 1000 characters. This field is required.
	ToNodeKey string `json:"toNodeKey"`
	// GraphPerspective is the key of the graph perspective the node keys refer to.
	GraphPerspective string `json:"graphPerspective,omitempty"`
	// Description is the directive description, up to 10000 characters.
	Description string `json:"description,omitempty"`
	// Origin is the provenance tag of the directive.
	Origin string `json:"origin,omitempty"`
}

// -----------------------------------------------------------------------------
// Project Intended Architecture Types
// -----------------------------------------------------------------------------

// ArchitectureProjectIntendedArchitecture represents the intended architecture model of a project.
type ArchitectureProjectIntendedArchitecture struct {
	// Id is the model identifier.
	Id string `json:"id,omitempty"`
	// Perspectives is the list of perspectives, one per language.
	Perspectives []ArchitectureModelPerspective `json:"perspectives,omitempty"`
}

// ArchitectureProjectIntendedArchitecturesList represents the response from the
// ListProjectIntendedArchitectures method.
type ArchitectureProjectIntendedArchitecturesList struct {
	// IntendedArchitectures is the list of intended architecture models of the project.
	IntendedArchitectures []ArchitectureProjectIntendedArchitecture `json:"intendedArchitectures,omitempty"`
}

// ArchitectureListProjectIntendedArchitecturesOptions contains parameters for the
// ListProjectIntendedArchitectures method.
type ArchitectureListProjectIntendedArchitecturesOptions struct {
	// ProjectId is the project UUID. This field is required.
	ProjectId string `json:"projectId"`
}

// ArchitectureCreateProjectIntendedArchitectureOptions contains the request body for the
// CreateProjectIntendedArchitecture method.
type ArchitectureCreateProjectIntendedArchitectureOptions struct {
	// ProjectId is the project UUID. This field is required.
	ProjectId string `json:"projectId"`
	// Perspectives is the full set of perspectives, at most one per language. This field is required.
	Perspectives []ArchitectureModelPerspective `json:"perspectives"`
}

// ArchitectureUpdateProjectIntendedArchitectureOptions contains the merge-patch request body for the
// UpdateProjectIntendedArchitecture method.
type ArchitectureUpdateProjectIntendedArchitectureOptions struct {
	// Perspectives replaces the full set of perspectives. This field is required.
	Perspectives []ArchitectureModelPerspective `json:"perspectives"`
}

// ArchitectureIntendedArchitectures represents the response from the deprecated
// intended-architectures endpoints.
type ArchitectureIntendedArchitectures struct {
	// Id is the model identifier, empty when the project has no model.
	Id string `json:"id,omitempty"`
	// IntendedArchitectures is the list of perspectives, one per language.
	IntendedArchitectures []ArchitectureModelPerspective `json:"intendedArchitectures,omitempty"`
}

// ArchitectureGetIntendedArchitecturesOptions contains parameters for the GetIntendedArchitectures method.
type ArchitectureGetIntendedArchitecturesOptions struct {
	// ProjectId is the project UUID. This field is required.
	ProjectId string `json:"projectId"`
}

// ArchitectureCreateIntendedArchitecturesOptions contains the request body for the
// CreateIntendedArchitectures method.
type ArchitectureCreateIntendedArchitecturesOptions struct {
	// ProjectId is the project UUID. This field is required.
	ProjectId string `json:"projectId"`
	// IntendedArchitectures is the full set of perspectives. This field is required.
	IntendedArchitectures []ArchitectureModelPerspective `json:"intendedArchitectures"`
}

// ArchitectureUpdateIntendedArchitecturesOptions contains the merge-patch request body for the
// UpdateIntendedArchitectures method.
type ArchitectureUpdateIntendedArchitecturesOptions struct {
	// IntendedArchitectures replaces the full set of perspectives. This field is required.
	IntendedArchitectures []ArchitectureModelPerspective `json:"intendedArchitectures"`
}

// -----------------------------------------------------------------------------
// Current Architecture, Summary and Finding Types
// -----------------------------------------------------------------------------

// ArchitectureCurrentGraph is the as-scanned architecture graph of a branch.
type ArchitectureCurrentGraph struct {
	// Nodes is the list of top-level nodes.
	Nodes []ArchitectureStructureNode `json:"nodes,omitempty"`
	// NodeCount is the total number of nodes in the graph.
	NodeCount int32 `json:"nodeCount,omitempty"`
	// EdgeCount is the total number of edges in the graph.
	EdgeCount int32 `json:"edgeCount,omitempty"`
}

// ArchitectureCurrentArchitectures represents the response from the GetCurrentArchitectures method.
type ArchitectureCurrentArchitectures struct {
	// CurrentArchitectures is the list of graphs, empty when the branch has no data for the language.
	CurrentArchitectures []ArchitectureCurrentGraph `json:"currentArchitectures,omitempty"`
}

// ArchitectureGetCurrentArchitecturesOptions contains parameters for the GetCurrentArchitectures method.
type ArchitectureGetCurrentArchitecturesOptions struct {
	// OrganizationId is the UUID of the organization. This field is required.
	OrganizationId string `json:"organizationId"`
	// BranchId is the branch identifier. This field is required.
	BranchId string `json:"branchId"`
	// Language is the graph language. This field is required. Allowed values: java, js, ts, py, cs.
	Language string `json:"language"`
}

// ArchitectureLanguageCoverage is the share of the code covered by the architecture models.
type ArchitectureLanguageCoverage struct {
	// Coverage is the coverage percentage, between 0 and 100. Nil when not recorded.
	Coverage *float64 `json:"coverage,omitempty"`
	// CoveredArtifacts is the number of covered artifacts. Nil when not recorded.
	CoveredArtifacts *int32 `json:"coveredArtifacts,omitempty"`
	// TotalArtifacts is the number of analyzed artifacts. Nil when not recorded.
	TotalArtifacts *int32 `json:"totalArtifacts,omitempty"`
	// Percentage is the raw coverage supplied by the analyzer.
	//
	// Deprecated: Use Coverage.
	Percentage string `json:"percentage,omitempty"`
	// Summary is the explanation of the coverage supplied by the analyzer.
	//
	// Deprecated: The server deprecates this field without a replacement.
	Summary string `json:"summary,omitempty"`
}

// ArchitectureDeviationSummary counts the deviations from the intended architecture and assertions.
type ArchitectureDeviationSummary struct {
	// Total is the sum of the other counts.
	Total int32 `json:"total,omitempty"`
	// StructuralDeviation is the number of structural deviations.
	StructuralDeviation int32 `json:"structuralDeviation,omitempty"`
	// RelationshipDeviation is the number of relationship deviations.
	RelationshipDeviation int32 `json:"relationshipDeviation,omitempty"`
	// AssertionDeviation is the number of assertion violations. A dependency can count as both a
	// relationship and an assertion deviation.
	AssertionDeviation int32 `json:"assertionDeviation,omitempty"`
}

// ArchitectureFlawSummary counts the architecture flaws.
type ArchitectureFlawSummary struct {
	// Total is the sum of the other counts.
	Total int32 `json:"total,omitempty"`
	// Tangle is the number of tangles.
	Tangle int32 `json:"tangle,omitempty"`
	// OversizedComponent is the number of oversized components.
	OversizedComponent int32 `json:"oversizedComponent,omitempty"`
}

// ArchitectureSmellSummary counts the architecture smells.
type ArchitectureSmellSummary struct {
	// Total is the sum of the other counts.
	Total int32 `json:"total,omitempty"`
	// WeakTangle is the number of weak tangles.
	WeakTangle int32 `json:"weakTangle,omitempty"`
	// SplitResponsibility is the number of components with split responsibilities.
	SplitResponsibility int32 `json:"splitResponsibility,omitempty"`
}

// ArchitectureProjectSummary is the architecture summary of a branch for one language.
type ArchitectureProjectSummary struct {
	// Coverage is the coverage by architecture models.
	Coverage *ArchitectureLanguageCoverage `json:"coverage,omitempty"`
	// Language is the summarized language. Possible values: java, js, ts, py, cs.
	Language string `json:"language,omitempty"`
	// Deviations counts the deviations.
	Deviations ArchitectureDeviationSummary `json:"deviations,omitzero"`
	// Flaws counts the flaws.
	Flaws ArchitectureFlawSummary `json:"flaws,omitzero"`
	// Smells counts the smells.
	Smells ArchitectureSmellSummary `json:"smells,omitzero"`
}

// ArchitectureProjectSummaries represents the response from the GetProjectSummaries method.
type ArchitectureProjectSummaries struct {
	// ProjectSummaries is the list of summaries, one per language.
	ProjectSummaries []ArchitectureProjectSummary `json:"projectSummaries,omitempty"`
}

// ArchitectureGetProjectSummariesOptions contains parameters for the GetProjectSummaries method.
type ArchitectureGetProjectSummariesOptions struct {
	// OrganizationId is the UUID of the organization. This field is required.
	OrganizationId string `json:"organizationId"`
	// BranchId is the branch identifier. This field is required.
	BranchId string `json:"branchId"`
	// Language filters by language. Allowed values: java, js, ts, py, cs.
	Language string `json:"language,omitempty"`
}

// ArchitectureFindingDetails holds the details of a finding. The populated fields depend on the
// finding type.
type ArchitectureFindingDetails struct {
	// LeafArtifactCount is the number of descendant leaves. Set for oversizedComponent when recorded.
	LeafArtifactCount *int32 `json:"leafArtifactCount,omitempty"`
	// FragmentCount is the number of independent fragments. Set for splitResponsibility when recorded.
	FragmentCount *int32 `json:"fragmentCount,omitempty"`
	// MisplacedComponentCount is the number of misplaced components. Set for structuralDeviation when recorded.
	MisplacedComponentCount *int32 `json:"misplacedComponentCount,omitempty"`
	// DependencyCount is the number of dependencies involved. Set for relationshipDeviation and
	// assertionDeviation.
	DependencyCount *int32 `json:"dependencyCount,omitempty"`
	// AssertionName is the name of the violated assertion. Set for assertionDeviation.
	AssertionName string `json:"assertionName,omitempty"`
	// Reason is the deviation reason. Possible values: misplacedComponent and unimplementedComponent for
	// structuralDeviation, disallowedDependency and interfaceViolation for relationshipDeviation.
	Reason string `json:"reason,omitempty"`
	// NodeKey is the component key. Set for structuralDeviation, oversizedComponent and splitResponsibility.
	NodeKey string `json:"nodeKey,omitempty"`
	// FromNodeKey is the dependency source. Set for relationshipDeviation and assertionDeviation.
	FromNodeKey string `json:"fromNodeKey,omitempty"`
	// ToNodeKey is the dependency target. Set for relationshipDeviation and assertionDeviation.
	ToNodeKey string `json:"toNodeKey,omitempty"`
	// NodeKeys is the list of components of the cycle. Set for tangle and weakTangle.
	NodeKeys []string `json:"nodeKeys,omitempty"`
	// NodeCount is the number of components of the cycle. Set for tangle and weakTangle.
	NodeCount int32 `json:"nodeCount,omitempty"`
}

// ArchitectureProjectFinding is an architecture finding on a branch.
type ArchitectureProjectFinding struct {
	// Type is the finding type, one of the ArchitectureFindingType constants.
	Type string `json:"type,omitempty"`
	// Category is the finding category. Possible values: deviation, flaw, smell.
	Category string `json:"category,omitempty"`
	// Language is the language. Possible values: java, js, ts, py, cs.
	Language string `json:"language,omitempty"`
	// Files is the list of recorded file paths.
	Files []string `json:"files,omitempty"`
	// Details holds the type-specific details.
	Details ArchitectureFindingDetails `json:"details,omitzero"`
}

// ArchitectureProjectFindings represents the response from the ListProjectFindings method.
type ArchitectureProjectFindings struct {
	// Findings is the current page of findings.
	Findings []ArchitectureProjectFinding `json:"findings,omitempty"`
	// Page contains pagination information.
	Page PageResponseV2 `json:"page,omitzero"`
}

// ArchitectureListProjectFindingsOptions contains parameters for the ListProjectFindings method.
//
//nolint:govet // fieldalignment: embedded pagination is kept first for readability
type ArchitectureListProjectFindingsOptions struct {
	PaginationParamsV2

	// OrganizationId is the UUID of the organization. This field is required.
	OrganizationId string `json:"organizationId"`
	// BranchId is the branch identifier. This field is required.
	BranchId string `json:"branchId"`
	// Language filters by language. Allowed values: java, js, ts, py, cs.
	Language string `json:"language,omitempty"`
	// Type filters by finding type, one of the ArchitectureFindingType constants.
	Type string `json:"type,omitempty"`
	// Category filters by finding category. Allowed values: deviation, flaw, smell.
	Category string `json:"category,omitempty"`
}

// -----------------------------------------------------------------------------
// Validation Functions
// -----------------------------------------------------------------------------

// validateArchitecturePagination validates the pagination of the architecture endpoints.
func validateArchitecturePagination(page PaginationParamsV2) error {
	if page.PageIndex < 0 {
		return NewValidationError("PageIndex", "must be greater than 0", ErrOutOfRange)
	}

	if page.PageSize < 0 || page.PageSize > maxArchitecturePageSize {
		return NewValidationError("PageSize", fmt.Sprintf("must be between 0 and %d", maxArchitecturePageSize), ErrOutOfRange)
	}

	return nil
}

// validateArchitectureBranchScope validates the parameters identifying a branch and an optional language.
func validateArchitectureBranchScope(organizationID, branchID, language string) error {
	err := ValidateRequired(organizationID, "OrganizationId")
	if err != nil {
		return err
	}

	err = ValidateRequired(branchID, "BranchId")
	if err != nil {
		return err
	}

	return IsValueAuthorized(language, allowedArchitectureEcosystems, "Language")
}

// validateArchitecturePerspectives validates the perspectives of an intended architecture.
func validateArchitecturePerspectives(perspectives []ArchitectureModelPerspective, fieldName string) error {
	if len(perspectives) == 0 {
		return NewValidationError(fieldName, "is required", ErrMissingRequired)
	}

	for index, perspective := range perspectives {
		prefix := fmt.Sprintf("%s[%d].", fieldName, index)

		err := ValidateRequired(perspective.Language, prefix+"Language")
		if err != nil {
			return err
		}

		err = IsValueAuthorized(perspective.Language, allowedArchitectureEcosystems, prefix+"Language")
		if err != nil {
			return err
		}

		err = ValidateRequired(perspective.Qualifiers, prefix+"Qualifiers")
		if err != nil {
			return err
		}
	}

	return nil
}

// validateArchitectureAssertionConditions validates the conditions of an assertion.
func validateArchitectureAssertionConditions(conditions []ArchitectureAssertionCondition) error {
	for index, condition := range conditions {
		prefix := fmt.Sprintf("FromToConditions[%d].", index)

		err := ValidateRequired(condition.Language, prefix+"Language")
		if err != nil {
			return err
		}

		err = IsValueAuthorized(condition.Language, allowedArchitectureEcosystems, prefix+"Language")
		if err != nil {
			return err
		}

		if len(condition.From) == 0 {
			return NewValidationError(prefix+"From", "is required", ErrMissingRequired)
		}

		if len(condition.To) == 0 {
			return NewValidationError(prefix+"To", "is required", ErrMissingRequired)
		}
	}

	return nil
}

// validateArchitectureDirectiveFields validates the structural identity of a project directive.
func validateArchitectureDirectiveFields(directive *ArchitectureUpdateProjectDirectiveOptions) error {
	required := []struct {
		allowed map[string]struct{}
		value   string
		name    string
	}{
		{allowed: allowedArchitectureDirectiveTypes, value: directive.Type, name: "Type"},
		{allowed: allowedArchitectureEcosystems, value: directive.Ecosystem, name: "Ecosystem"},
		{allowed: allowedArchitectureGraphTypes, value: directive.GraphType, name: "GraphType"},
	}

	for _, field := range required {
		err := ValidateRequired(field.value, field.name)
		if err != nil {
			return err
		}

		err = IsValueAuthorized(field.value, field.allowed, field.name)
		if err != nil {
			return err
		}
	}

	err := ValidateRequired(directive.FromNodeKey, "FromNodeKey")
	if err != nil {
		return err
	}

	return ValidateRequired(directive.ToNodeKey, "ToNodeKey")
}

// ValidateListAssertionsOpt validates the options for the ListAssertions method.
func (s *ArchitectureService) ValidateListAssertionsOpt(opt *ArchitectureListAssertionsOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	return ValidateRequired(opt.OrganizationId, "OrganizationId")
}

// ValidateCreateAssertionOpt validates the options for the CreateAssertion method.
func (s *ArchitectureService) ValidateCreateAssertionOpt(opt *ArchitectureCreateAssertionOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	err := ValidateRequired(opt.Kind, "Kind")
	if err != nil {
		return err
	}

	err = IsValueAuthorized(opt.Kind, allowedArchitectureAssertionKinds, "Kind")
	if err != nil {
		return err
	}

	err = ValidateRequired(opt.Message, "Message")
	if err != nil {
		return err
	}

	err = ValidateRequired(opt.Name, "Name")
	if err != nil {
		return err
	}

	if len(opt.FromToConditions) == 0 {
		return NewValidationError("FromToConditions", "is required", ErrMissingRequired)
	}

	return validateArchitectureAssertionConditions(opt.FromToConditions)
}

// ValidateUpdateAssertionOpt validates the options for the UpdateAssertion method.
func (s *ArchitectureService) ValidateUpdateAssertionOpt(opt *ArchitectureUpdateAssertionOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	err := IsValueAuthorized(opt.Kind, allowedArchitectureAssertionKinds, "Kind")
	if err != nil {
		return err
	}

	return validateArchitectureAssertionConditions(opt.FromToConditions)
}

// ValidateListOrganizationModelsOpt validates the options for the ListOrganizationModels method.
func (s *ArchitectureService) ValidateListOrganizationModelsOpt(opt *ArchitectureListOrganizationModelsOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	return ValidateRequired(opt.OrganizationId, "OrganizationId")
}

// ValidateCreateOrganizationModelOpt validates the options for the CreateOrganizationModel method.
func (s *ArchitectureService) ValidateCreateOrganizationModelOpt(opt *ArchitectureCreateOrganizationModelOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	return ValidateRequired(opt.OrganizationId, "OrganizationId")
}

// ValidateUpdateOrganizationModelOpt validates the options for the UpdateOrganizationModel method.
func (s *ArchitectureService) ValidateUpdateOrganizationModelOpt(opt *ArchitectureUpdateOrganizationModelOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	return nil
}

// ValidateListProjectDirectivesOpt validates the options for the ListProjectDirectives method.
func (s *ArchitectureService) ValidateListProjectDirectivesOpt(opt *ArchitectureListProjectDirectivesOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	err := ValidateRequired(opt.ProjectId, "ProjectId")
	if err != nil {
		return err
	}

	return validateArchitecturePagination(opt.PaginationParamsV2)
}

// ValidateCreateProjectDirectiveOpt validates the options for the CreateProjectDirective method.
func (s *ArchitectureService) ValidateCreateProjectDirectiveOpt(opt *ArchitectureCreateProjectDirectiveOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	err := ValidateRequired(opt.ProjectId, "ProjectId")
	if err != nil {
		return err
	}

	return validateArchitectureDirectiveFields(&ArchitectureUpdateProjectDirectiveOptions{
		Type:             opt.Type,
		Ecosystem:        opt.Ecosystem,
		GraphType:        opt.GraphType,
		FromNodeKey:      opt.FromNodeKey,
		ToNodeKey:        opt.ToNodeKey,
		GraphPerspective: opt.GraphPerspective,
		Description:      opt.Description,
		Origin:           opt.Origin,
	})
}

// ValidateUpdateProjectDirectiveOpt validates the options for the UpdateProjectDirective method.
func (s *ArchitectureService) ValidateUpdateProjectDirectiveOpt(opt *ArchitectureUpdateProjectDirectiveOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	return validateArchitectureDirectiveFields(opt)
}

// ValidateListProjectIntendedArchitecturesOpt validates the options for the
// ListProjectIntendedArchitectures method.
func (s *ArchitectureService) ValidateListProjectIntendedArchitecturesOpt(opt *ArchitectureListProjectIntendedArchitecturesOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	return ValidateRequired(opt.ProjectId, "ProjectId")
}

// ValidateCreateProjectIntendedArchitectureOpt validates the options for the
// CreateProjectIntendedArchitecture method.
func (s *ArchitectureService) ValidateCreateProjectIntendedArchitectureOpt(opt *ArchitectureCreateProjectIntendedArchitectureOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	err := ValidateRequired(opt.ProjectId, "ProjectId")
	if err != nil {
		return err
	}

	return validateArchitecturePerspectives(opt.Perspectives, "Perspectives")
}

// ValidateUpdateProjectIntendedArchitectureOpt validates the options for the
// UpdateProjectIntendedArchitecture method.
func (s *ArchitectureService) ValidateUpdateProjectIntendedArchitectureOpt(opt *ArchitectureUpdateProjectIntendedArchitectureOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	return validateArchitecturePerspectives(opt.Perspectives, "Perspectives")
}

// ValidateGetIntendedArchitecturesOpt validates the options for the GetIntendedArchitectures method.
func (s *ArchitectureService) ValidateGetIntendedArchitecturesOpt(opt *ArchitectureGetIntendedArchitecturesOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	return ValidateRequired(opt.ProjectId, "ProjectId")
}

// ValidateCreateIntendedArchitecturesOpt validates the options for the CreateIntendedArchitectures method.
func (s *ArchitectureService) ValidateCreateIntendedArchitecturesOpt(opt *ArchitectureCreateIntendedArchitecturesOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	err := ValidateRequired(opt.ProjectId, "ProjectId")
	if err != nil {
		return err
	}

	return validateArchitecturePerspectives(opt.IntendedArchitectures, "IntendedArchitectures")
}

// ValidateUpdateIntendedArchitecturesOpt validates the options for the UpdateIntendedArchitectures method.
func (s *ArchitectureService) ValidateUpdateIntendedArchitecturesOpt(opt *ArchitectureUpdateIntendedArchitecturesOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	return validateArchitecturePerspectives(opt.IntendedArchitectures, "IntendedArchitectures")
}

// ValidateGetCurrentArchitecturesOpt validates the options for the GetCurrentArchitectures method.
func (s *ArchitectureService) ValidateGetCurrentArchitecturesOpt(opt *ArchitectureGetCurrentArchitecturesOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	err := ValidateRequired(opt.Language, "Language")
	if err != nil {
		return err
	}

	return validateArchitectureBranchScope(opt.OrganizationId, opt.BranchId, opt.Language)
}

// ValidateGetProjectSummariesOpt validates the options for the GetProjectSummaries method.
func (s *ArchitectureService) ValidateGetProjectSummariesOpt(opt *ArchitectureGetProjectSummariesOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	return validateArchitectureBranchScope(opt.OrganizationId, opt.BranchId, opt.Language)
}

// ValidateListProjectFindingsOpt validates the options for the ListProjectFindings method.
func (s *ArchitectureService) ValidateListProjectFindingsOpt(opt *ArchitectureListProjectFindingsOptions) error {
	if opt == nil {
		return NewValidationError("opt", "option struct is required", ErrMissingRequired)
	}

	err := validateArchitectureBranchScope(opt.OrganizationId, opt.BranchId, opt.Language)
	if err != nil {
		return err
	}

	err = IsValueAuthorized(opt.Type, allowedArchitectureFindingTypes, "Type")
	if err != nil {
		return err
	}

	err = IsValueAuthorized(opt.Category, allowedArchitectureFindingCategories, "Category")
	if err != nil {
		return err
	}

	return validateArchitecturePagination(opt.PaginationParamsV2)
}

// -----------------------------------------------------------------------------
// Assertion Methods
// -----------------------------------------------------------------------------

// ListAssertions returns the architecture assertions of an organization.
//
// API endpoint: GET /api/v2/architecture/assertions.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) ListAssertions(ctx context.Context, opt *ArchitectureListAssertionsOptions) (*ArchitectureAssertionsList, *http.Response, error) {
	err := s.ValidateListAssertionsOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureAssertionsList](ctx, s.client, http.MethodGet, architectureAssertionsPath, opt, nil)
}

// CreateAssertion creates an architecture assertion for an organization.
//
// API endpoint: POST /api/v2/architecture/assertions.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) CreateAssertion(ctx context.Context, opt *ArchitectureCreateAssertionOptions) (*ArchitectureAssertion, *http.Response, error) {
	err := s.ValidateCreateAssertionOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureAssertion](ctx, s.client, http.MethodPost, architectureAssertionsPath, nil, opt)
}

// GetAssertion returns an architecture assertion by id.
//
// API endpoint: GET /api/v2/architecture/assertions/{id}.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) GetAssertion(ctx context.Context, assertionID string) (*ArchitectureAssertion, *http.Response, error) {
	path, err := v2PathWithID(architectureAssertionsPath, assertionID, "assertionID")
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureAssertion](ctx, s.client, http.MethodGet, path, nil, nil)
}

// UpdateAssertion updates the provided fields of an architecture assertion.
//
// API endpoint: PATCH /api/v2/architecture/assertions/{id}.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) UpdateAssertion(ctx context.Context, assertionID string, opt *ArchitectureUpdateAssertionOptions) (*ArchitectureAssertion, *http.Response, error) {
	path, err := v2PathWithID(architectureAssertionsPath, assertionID, "assertionID")
	if err != nil {
		return nil, nil, err
	}

	err = s.ValidateUpdateAssertionOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureAssertion](ctx, s.client, http.MethodPatch, path, nil, opt)
}

// DeleteAssertion deletes an architecture assertion.
//
// API endpoint: DELETE /api/v2/architecture/assertions/{id}.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) DeleteAssertion(ctx context.Context, assertionID string) (*http.Response, error) {
	path, err := v2PathWithID(architectureAssertionsPath, assertionID, "assertionID")
	if err != nil {
		return nil, err
	}

	return deleteV2(ctx, s.client, path)
}

// -----------------------------------------------------------------------------
// Organization Model Methods
// -----------------------------------------------------------------------------

// ListOrganizationModels returns the organization model of an organization, if any.
//
// API endpoint: GET /api/v2/architecture/organization-models.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) ListOrganizationModels(ctx context.Context, opt *ArchitectureListOrganizationModelsOptions) (*ArchitectureOrganizationModelsList, *http.Response, error) {
	err := s.ValidateListOrganizationModelsOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureOrganizationModelsList](ctx, s.client, http.MethodGet, architectureOrganizationModelsPath, opt, nil)
}

// CreateOrganizationModel creates the organization model of an organization. It fails if the
// organization already has one.
//
// API endpoint: POST /api/v2/architecture/organization-models.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) CreateOrganizationModel(ctx context.Context, opt *ArchitectureCreateOrganizationModelOptions) (*ArchitectureOrganizationModel, *http.Response, error) {
	err := s.ValidateCreateOrganizationModelOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureOrganizationModel](ctx, s.client, http.MethodPost, architectureOrganizationModelsPath, nil, opt)
}

// GetOrganizationModel returns an organization model by id.
//
// API endpoint: GET /api/v2/architecture/organization-models/{id}.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) GetOrganizationModel(ctx context.Context, organizationModelID string) (*ArchitectureOrganizationModel, *http.Response, error) {
	path, err := v2PathWithID(architectureOrganizationModelsPath, organizationModelID, "organizationModelID")
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureOrganizationModel](ctx, s.client, http.MethodGet, path, nil, nil)
}

// UpdateOrganizationModel replaces the graph of an organization model.
//
// API endpoint: PATCH /api/v2/architecture/organization-models/{id}.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) UpdateOrganizationModel(ctx context.Context, organizationModelID string, opt *ArchitectureUpdateOrganizationModelOptions) (*ArchitectureOrganizationModel, *http.Response, error) {
	path, err := v2PathWithID(architectureOrganizationModelsPath, organizationModelID, "organizationModelID")
	if err != nil {
		return nil, nil, err
	}

	err = s.ValidateUpdateOrganizationModelOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureOrganizationModel](ctx, s.client, http.MethodPatch, path, nil, opt)
}

// DeleteOrganizationModel deletes an organization model.
//
// API endpoint: DELETE /api/v2/architecture/organization-models/{id}.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) DeleteOrganizationModel(ctx context.Context, organizationModelID string) (*http.Response, error) {
	path, err := v2PathWithID(architectureOrganizationModelsPath, organizationModelID, "organizationModelID")
	if err != nil {
		return nil, err
	}

	return deleteV2(ctx, s.client, path)
}

// -----------------------------------------------------------------------------
// Project Directive Methods
// -----------------------------------------------------------------------------

// ListProjectDirectives returns the directives stored for a project, oldest first. The page is empty
// when the caller cannot view the code of the project.
//
// API endpoint: GET /api/v2/architecture/project-directives.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) ListProjectDirectives(ctx context.Context, opt *ArchitectureListProjectDirectivesOptions) (*ArchitectureProjectDirectivesList, *http.Response, error) {
	err := s.ValidateListProjectDirectivesOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureProjectDirectivesList](ctx, s.client, http.MethodGet, architectureProjectDirectivesPath, opt, nil)
}

// CreateProjectDirective creates a directive for a project.
// Requires the Architecture Admin permission on the project.
//
// API endpoint: POST /api/v2/architecture/project-directives.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) CreateProjectDirective(ctx context.Context, opt *ArchitectureCreateProjectDirectiveOptions) (*ArchitectureProjectDirective, *http.Response, error) {
	err := s.ValidateCreateProjectDirectiveOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureProjectDirective](ctx, s.client, http.MethodPost, architectureProjectDirectivesPath, nil, opt)
}

// GetProjectDirective returns a project directive by id.
//
// API endpoint: GET /api/v2/architecture/project-directives/{id}.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) GetProjectDirective(ctx context.Context, directiveID string) (*ArchitectureProjectDirective, *http.Response, error) {
	path, err := v2PathWithID(architectureProjectDirectivesPath, directiveID, "directiveID")
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureProjectDirective](ctx, s.client, http.MethodGet, path, nil, nil)
}

// UpdateProjectDirective updates a project directive.
// Requires the Architecture Admin permission on the project.
//
// API endpoint: PATCH /api/v2/architecture/project-directives/{id}.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) UpdateProjectDirective(ctx context.Context, directiveID string, opt *ArchitectureUpdateProjectDirectiveOptions) (*ArchitectureProjectDirective, *http.Response, error) {
	path, err := v2PathWithID(architectureProjectDirectivesPath, directiveID, "directiveID")
	if err != nil {
		return nil, nil, err
	}

	err = s.ValidateUpdateProjectDirectiveOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureProjectDirective](ctx, s.client, http.MethodPatch, path, nil, opt)
}

// DeleteProjectDirective deletes a project directive.
// Requires the Architecture Admin permission on the project.
//
// API endpoint: DELETE /api/v2/architecture/project-directives/{id}.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) DeleteProjectDirective(ctx context.Context, directiveID string) (*http.Response, error) {
	path, err := v2PathWithID(architectureProjectDirectivesPath, directiveID, "directiveID")
	if err != nil {
		return nil, err
	}

	return deleteV2(ctx, s.client, path)
}

// -----------------------------------------------------------------------------
// Project Intended Architecture Methods
// -----------------------------------------------------------------------------

// ListProjectIntendedArchitectures returns the intended architecture models of a project.
//
// API endpoint: GET /api/v2/architecture/project-intended-architectures.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) ListProjectIntendedArchitectures(ctx context.Context, opt *ArchitectureListProjectIntendedArchitecturesOptions) (*ArchitectureProjectIntendedArchitecturesList, *http.Response, error) {
	err := s.ValidateListProjectIntendedArchitecturesOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureProjectIntendedArchitecturesList](ctx, s.client, http.MethodGet, architectureProjectIntendedPath, opt, nil)
}

// CreateProjectIntendedArchitecture creates the intended architecture model of a project. It fails if
// the project already has one.
//
// API endpoint: POST /api/v2/architecture/project-intended-architectures.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) CreateProjectIntendedArchitecture(ctx context.Context, opt *ArchitectureCreateProjectIntendedArchitectureOptions) (*ArchitectureProjectIntendedArchitecture, *http.Response, error) {
	err := s.ValidateCreateProjectIntendedArchitectureOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureProjectIntendedArchitecture](ctx, s.client, http.MethodPost, architectureProjectIntendedPath, nil, opt)
}

// UpdateProjectIntendedArchitecture replaces every perspective of an intended architecture model.
//
// API endpoint: PATCH /api/v2/architecture/project-intended-architectures/{id}.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) UpdateProjectIntendedArchitecture(ctx context.Context, intendedArchitectureID string, opt *ArchitectureUpdateProjectIntendedArchitectureOptions) (*ArchitectureProjectIntendedArchitecture, *http.Response, error) {
	path, err := v2PathWithID(architectureProjectIntendedPath, intendedArchitectureID, "intendedArchitectureID")
	if err != nil {
		return nil, nil, err
	}

	err = s.ValidateUpdateProjectIntendedArchitectureOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureProjectIntendedArchitecture](ctx, s.client, http.MethodPatch, path, nil, opt)
}

// DeleteProjectIntendedArchitecture deletes an intended architecture model and all its perspectives.
//
// API endpoint: DELETE /api/v2/architecture/project-intended-architectures/{id}.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) DeleteProjectIntendedArchitecture(ctx context.Context, intendedArchitectureID string) (*http.Response, error) {
	path, err := v2PathWithID(architectureProjectIntendedPath, intendedArchitectureID, "intendedArchitectureID")
	if err != nil {
		return nil, err
	}

	return deleteV2(ctx, s.client, path)
}

// GetIntendedArchitectures returns the intended architecture of a project.
//
// Deprecated: Use ListProjectIntendedArchitectures.
//
// API endpoint: GET /api/v2/architecture/intended-architectures.
// Enterprise Edition only. Since 2026.6. Marked internal by SonarQube.
func (s *ArchitectureService) GetIntendedArchitectures(ctx context.Context, opt *ArchitectureGetIntendedArchitecturesOptions) (*ArchitectureIntendedArchitectures, *http.Response, error) {
	err := s.ValidateGetIntendedArchitecturesOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureIntendedArchitectures](ctx, s.client, http.MethodGet, architectureDeprecatedIntendedArchitectures, opt, nil)
}

// CreateIntendedArchitectures creates the intended architecture of a project.
//
// Deprecated: Use CreateProjectIntendedArchitecture.
//
// API endpoint: POST /api/v2/architecture/intended-architectures.
// Enterprise Edition only. Since 2026.6. Marked internal by SonarQube.
func (s *ArchitectureService) CreateIntendedArchitectures(ctx context.Context, opt *ArchitectureCreateIntendedArchitecturesOptions) (*ArchitectureIntendedArchitectures, *http.Response, error) {
	err := s.ValidateCreateIntendedArchitecturesOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureIntendedArchitectures](ctx, s.client, http.MethodPost, architectureDeprecatedIntendedArchitectures, nil, opt)
}

// UpdateIntendedArchitectures replaces every perspective of an intended architecture.
//
// Deprecated: Use UpdateProjectIntendedArchitecture.
//
// API endpoint: PATCH /api/v2/architecture/intended-architectures/{id}.
// Enterprise Edition only. Since 2026.6. Marked internal by SonarQube.
func (s *ArchitectureService) UpdateIntendedArchitectures(ctx context.Context, intendedArchitectureID string, opt *ArchitectureUpdateIntendedArchitecturesOptions) (*ArchitectureIntendedArchitectures, *http.Response, error) {
	path, err := v2PathWithID(architectureDeprecatedIntendedArchitectures, intendedArchitectureID, "intendedArchitectureID")
	if err != nil {
		return nil, nil, err
	}

	err = s.ValidateUpdateIntendedArchitecturesOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureIntendedArchitectures](ctx, s.client, http.MethodPatch, path, nil, opt)
}

// DeleteIntendedArchitectures deletes an intended architecture and all its perspectives.
//
// Deprecated: Use DeleteProjectIntendedArchitecture.
//
// API endpoint: DELETE /api/v2/architecture/intended-architectures/{id}.
// Enterprise Edition only. Since 2026.6. Marked internal by SonarQube.
func (s *ArchitectureService) DeleteIntendedArchitectures(ctx context.Context, intendedArchitectureID string) (*http.Response, error) {
	path, err := v2PathWithID(architectureDeprecatedIntendedArchitectures, intendedArchitectureID, "intendedArchitectureID")
	if err != nil {
		return nil, err
	}

	return deleteV2(ctx, s.client, path)
}

// -----------------------------------------------------------------------------
// Current Architecture, Summary and Finding Methods
// -----------------------------------------------------------------------------

// GetCurrentArchitectures returns the as-scanned architecture graphs of a branch for a language.
//
// API endpoint: GET /api/v2/architecture/current-architectures.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) GetCurrentArchitectures(ctx context.Context, opt *ArchitectureGetCurrentArchitecturesOptions) (*ArchitectureCurrentArchitectures, *http.Response, error) {
	err := s.ValidateGetCurrentArchitecturesOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureCurrentArchitectures](ctx, s.client, http.MethodGet, "architecture/current-architectures", opt, nil)
}

// GetProjectSummaries returns the architecture summaries of a branch, one per language. The list is
// empty when the branch has no data or is not accessible.
//
// API endpoint: GET /api/v2/architecture/project-summaries.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) GetProjectSummaries(ctx context.Context, opt *ArchitectureGetProjectSummariesOptions) (*ArchitectureProjectSummaries, *http.Response, error) {
	err := s.ValidateGetProjectSummariesOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureProjectSummaries](ctx, s.client, http.MethodGet, "architecture/project-summaries", opt, nil)
}

// ListProjectFindings returns the current architecture findings of a branch. The page is empty when
// the branch has no data or is not accessible.
//
// API endpoint: GET /api/v2/architecture/project-findings.
// Enterprise Edition only. Since 2026.6.
func (s *ArchitectureService) ListProjectFindings(ctx context.Context, opt *ArchitectureListProjectFindingsOptions) (*ArchitectureProjectFindings, *http.Response, error) {
	err := s.ValidateListProjectFindingsOpt(opt)
	if err != nil {
		return nil, nil, err
	}

	return callV2[ArchitectureProjectFindings](ctx, s.client, http.MethodGet, "architecture/project-findings", opt, nil)
}
