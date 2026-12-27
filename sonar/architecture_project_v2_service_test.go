package sonar

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The payloads below were captured from SonarQube 2026.6.0 Enterprise Edition.
const (
	architectureSummariesPayload = `{"projectSummaries":[{"coverage":{"coverage":83.33333333333334,"coveredArtifacts":5,"percentage":"83","summary":"s","totalArtifacts":6},"deviations":{"assertionDeviation":1,"relationshipDeviation":1,"structuralDeviation":1,"total":3},"flaws":{"oversizedComponent":0,"tangle":0,"total":0},"language":"py","smells":{"splitResponsibility":3,"total":3,"weakTangle":0}}]}`
	architectureFindingsPayload  = `{"findings":[
{"category":"deviation","details":{"assertionName":"core-to-app","dependencyCount":2,"fromNodeKey":"src/core/c.py","toNodeKey":"src/app/a.py"},"files":["src/core/c.py"],"language":"py","type":"assertionDeviation"},
{"category":"deviation","details":{"dependencyCount":1,"fromNodeKey":"src/core","reason":"disallowedDependency","toNodeKey":"src/app"},"files":["src/core/c.py"],"language":"py","type":"relationshipDeviation"},
{"category":"deviation","details":{"misplacedComponentCount":null,"nodeKey":"src/ghost","reason":"unimplementedComponent"},"files":[],"language":"py","type":"structuralDeviation"},
{"category":"flaw","details":{"nodeCount":3,"nodeKeys":["src/app/a.py","src/app/b.py","src/core/c.py"]},"files":[],"language":"py","type":"tangle"},
{"category":"smell","details":{"fragmentCount":2,"leafArtifactCount":null,"nodeKey":"src/app"},"files":[],"language":"py","type":"splitResponsibility"}
],"page":{"pageIndex":1,"pageSize":50,"total":5}}`
	architectureCurrentPayload  = `{"currentArchitectures":[{"edgeCount":3,"nodeCount":9,"nodes":[{"edges":[],"id":8,"kind":"folder","mappedKind":null,"name":"src","nodes":[{"edges":[{"toId":13,"weight":2}],"id":12,"kind":"file","mappedKind":null,"name":"a.py","nodes":[],"separator":"/"}],"separator":"/"}]}]}`
	architectureIntendedPayload = `{"id":"m1","perspectives":[{"constraints":[{"from":"web","to":"core"}],"description":"D","groups":[{"description":"c","groups":[{"description":null,"groups":[],"interface":true,"interfaceAccess":null,"label":"api","patternId":null,"patterns":["com.api.**"]}],"interface":false,"interfaceAccess":true,"label":"core","patternId":null,"patterns":["com.core.**"]},{"description":null,"groups":[],"interface":null,"interfaceAccess":null,"label":"web","patternId":"p1","patterns":[]}],"label":"L","language":"java","qualifiers":"namespace"}]}`
)

// newStrictClient returns a client that fails the test when a response field is not modeled.
func newStrictClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	server := newTestServer(t, handler)
	baseURL := server.URL + "/"

	client, err := NewClient(&ClientCreateOptions{URL: &baseURL}, WithSchemaObserver(func(_ string, mismatches []SchemaMismatch) {
		assert.Empty(t, mismatches)
	}))
	require.NoError(t, err)

	return client
}

func TestArchitectureService_Assertions(t *testing.T) {
	ctx := context.Background()
	assertion := json.RawMessage(`{"fromToConditions":[{"from":["com.a**"],"language":"java","to":["com.b**"]}],"id":"a1","kind":"DENY","message":"no","name":"n1","organizationId":"org"}`)
	conditions := []ArchitectureAssertionCondition{{Language: "java", From: []string{"com.a**"}, To: []string{"com.b**"}}}

	client := newStrictClient(t, mockHandlerWithParams(t, http.MethodGet, "/v2/architecture/assertions", http.StatusOK,
		map[string]string{"organizationId": "org"}, map[string]any{"assertions": []any{assertion}}))
	list, _, err := client.V2.Architecture.ListAssertions(ctx, &ArchitectureListAssertionsOptions{OrganizationId: "org"})
	require.NoError(t, err)
	require.Len(t, list.Assertions, 1)
	assert.Equal(t, conditions, list.Assertions[0].FromToConditions)

	create := &ArchitectureCreateAssertionOptions{Kind: ArchitectureAssertionKindDeny, Message: "no", Name: "n1", FromToConditions: conditions}
	client = newStrictClient(t, mockJSONBodyHandler(t, http.MethodPost, "/v2/architecture/assertions", http.StatusCreated, create, assertion))
	created, resp, err := client.V2.Architecture.CreateAssertion(ctx, create)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Equal(t, "a1", created.Id)

	client = newStrictClient(t, mockHandler(t, http.MethodGet, "/v2/architecture/assertions/a1", http.StatusOK, assertion))
	got, _, err := client.V2.Architecture.GetAssertion(ctx, "a1")
	require.NoError(t, err)
	assert.Equal(t, "n1", got.Name)

	client = newStrictClient(t, mockPatchHandler(t, "/v2/architecture/assertions/a1", http.StatusOK, map[string]any{"name": "new"}, assertion))
	_, _, err = client.V2.Architecture.UpdateAssertion(ctx, "a1", &ArchitectureUpdateAssertionOptions{Name: "new"})
	require.NoError(t, err)

	client = newStrictClient(t, mockEmptyHandler(t, http.MethodDelete, "/v2/architecture/assertions/a1", http.StatusNoContent))
	_, err = client.V2.Architecture.DeleteAssertion(ctx, "a1")
	require.NoError(t, err)
}

func TestArchitectureService_Assertions_ValidationError(t *testing.T) {
	ctx := context.Background()
	svc := newLocalhostClient(t).V2.Architecture
	valid := []ArchitectureAssertionCondition{{Language: "java", From: []string{"a"}, To: []string{"b"}}}

	for _, opt := range []*ArchitectureCreateAssertionOptions{
		nil,
		{},
		{Kind: "BOGUS", Message: "m", Name: "n", FromToConditions: valid},
		{Kind: "DENY", Name: "n", FromToConditions: valid},
		{Kind: "DENY", Message: "m", FromToConditions: valid},
		{Kind: "DENY", Message: "m", Name: "n"},
		{Kind: "DENY", Message: "m", Name: "n", FromToConditions: []ArchitectureAssertionCondition{{From: []string{"a"}, To: []string{"b"}}}},
		{Kind: "DENY", Message: "m", Name: "n", FromToConditions: []ArchitectureAssertionCondition{{Language: "cobol", From: []string{"a"}, To: []string{"b"}}}},
		{Kind: "DENY", Message: "m", Name: "n", FromToConditions: []ArchitectureAssertionCondition{{Language: "java", To: []string{"b"}}}},
		{Kind: "DENY", Message: "m", Name: "n", FromToConditions: []ArchitectureAssertionCondition{{Language: "java", From: []string{"a"}}}},
	} {
		_, _, err := svc.CreateAssertion(ctx, opt)
		require.Error(t, err)
	}

	_, _, err := svc.ListAssertions(ctx, nil)
	require.Error(t, err)
	_, _, err = svc.ListAssertions(ctx, &ArchitectureListAssertionsOptions{})
	require.Error(t, err)
	_, _, err = svc.GetAssertion(ctx, "")
	require.Error(t, err)
	_, _, err = svc.UpdateAssertion(ctx, "", &ArchitectureUpdateAssertionOptions{})
	require.Error(t, err)
	_, _, err = svc.UpdateAssertion(ctx, "a", nil)
	require.Error(t, err)
	_, _, err = svc.UpdateAssertion(ctx, "a", &ArchitectureUpdateAssertionOptions{Kind: "BOGUS"})
	require.Error(t, err)
	_, err = svc.DeleteAssertion(ctx, "")
	require.Error(t, err)
}

func TestArchitectureService_OrganizationModels(t *testing.T) {
	ctx := context.Background()
	model := json.RawMessage(`{"graph":{"components":[{"description":"d","id":"c1"},{"description":null,"id":"c2"}],"constraints":[{"from":"c1","to":"c2"}]},"id":"m1","lastUpdate":"2026-12-27T04:28:23.945Z","organizationId":"org"}`)
	graph := ArchitectureOrganizationModelGraph{
		Components:  []ArchitectureOrganizationModelComponent{{Id: "c1", Description: "d"}, {Id: "c2"}},
		Constraints: []ArchitectureConstraint{{From: "c1", To: "c2"}},
	}

	client := newStrictClient(t, mockHandlerWithParams(t, http.MethodGet, "/v2/architecture/organization-models", http.StatusOK,
		map[string]string{"organizationId": "org"}, map[string]any{"results": []any{model}}))
	list, _, err := client.V2.Architecture.ListOrganizationModels(ctx, &ArchitectureListOrganizationModelsOptions{OrganizationId: "org"})
	require.NoError(t, err)
	require.Len(t, list.Results, 1)
	assert.Equal(t, graph, list.Results[0].Graph)

	create := &ArchitectureCreateOrganizationModelOptions{OrganizationId: "org", Graph: graph}
	client = newStrictClient(t, mockJSONBodyHandler(t, http.MethodPost, "/v2/architecture/organization-models", http.StatusCreated, create, model))
	created, _, err := client.V2.Architecture.CreateOrganizationModel(ctx, create)
	require.NoError(t, err)
	assert.Equal(t, "m1", created.Id)

	client = newStrictClient(t, mockHandler(t, http.MethodGet, "/v2/architecture/organization-models/m1", http.StatusOK, model))
	_, _, err = client.V2.Architecture.GetOrganizationModel(ctx, "m1")
	require.NoError(t, err)

	client = newStrictClient(t, mockPatchHandler(t, "/v2/architecture/organization-models/m1", http.StatusOK, map[string]any{"graph": map[string]any{}}, model))
	_, _, err = client.V2.Architecture.UpdateOrganizationModel(ctx, "m1", &ArchitectureUpdateOrganizationModelOptions{})
	require.NoError(t, err)

	client = newStrictClient(t, mockEmptyHandler(t, http.MethodDelete, "/v2/architecture/organization-models/m1", http.StatusNoContent))
	_, err = client.V2.Architecture.DeleteOrganizationModel(ctx, "m1")
	require.NoError(t, err)

	svc := newLocalhostClient(t).V2.Architecture
	_, _, err = svc.ListOrganizationModels(ctx, nil)
	require.Error(t, err)
	_, _, err = svc.CreateOrganizationModel(ctx, nil)
	require.Error(t, err)
	_, _, err = svc.CreateOrganizationModel(ctx, &ArchitectureCreateOrganizationModelOptions{})
	require.Error(t, err)
	_, _, err = svc.GetOrganizationModel(ctx, "")
	require.Error(t, err)
	_, _, err = svc.UpdateOrganizationModel(ctx, "", &ArchitectureUpdateOrganizationModelOptions{})
	require.Error(t, err)
	_, _, err = svc.UpdateOrganizationModel(ctx, "m", nil)
	require.Error(t, err)
	_, err = svc.DeleteOrganizationModel(ctx, "")
	require.Error(t, err)
}

func TestArchitectureService_ProjectDirectives(t *testing.T) {
	ctx := context.Background()
	directive := json.RawMessage(`{"description":null,"ecosystem":"java","fromNodeKey":"a","graphPerspective":"p","graphType":"file_graph","id":"d1","origin":"ui","projectId":"p1","toNodeKey":"b","type":"REMOVE_EDGE"}`)

	client := newStrictClient(t, mockHandlerWithParams(t, http.MethodGet, "/v2/architecture/project-directives", http.StatusOK,
		map[string]string{"projectId": "p1", "pageSize": "1000"},
		map[string]any{"projectDirectives": []any{directive}, "page": map[string]any{"pageIndex": 1, "pageSize": 1000, "total": 1}}))
	list, _, err := client.V2.Architecture.ListProjectDirectives(ctx, &ArchitectureListProjectDirectivesOptions{ProjectId: "p1", PaginationParamsV2: PaginationParamsV2{PageSize: 1000}})
	require.NoError(t, err)
	require.Len(t, list.ProjectDirectives, 1)
	assert.Equal(t, "ui", list.ProjectDirectives[0].Origin)
	assert.EqualValues(t, 1, list.Page.Total)

	create := &ArchitectureCreateProjectDirectiveOptions{ProjectId: "p1", Type: "REMOVE_EDGE", Ecosystem: "java", GraphType: "file_graph", FromNodeKey: "a", ToNodeKey: "b"}
	client = newStrictClient(t, mockJSONBodyHandler(t, http.MethodPost, "/v2/architecture/project-directives", http.StatusCreated, create, directive))
	_, _, err = client.V2.Architecture.CreateProjectDirective(ctx, create)
	require.NoError(t, err)

	client = newStrictClient(t, mockHandler(t, http.MethodGet, "/v2/architecture/project-directives/d1", http.StatusOK, directive))
	_, _, err = client.V2.Architecture.GetProjectDirective(ctx, "d1")
	require.NoError(t, err)

	update := &ArchitectureUpdateProjectDirectiveOptions{Type: "REMOVE_EDGE", Ecosystem: "java", GraphType: "file_graph", FromNodeKey: "a", ToNodeKey: "c"}
	client = newStrictClient(t, mockPatchHandler(t, "/v2/architecture/project-directives/d1", http.StatusOK, update, directive))
	_, _, err = client.V2.Architecture.UpdateProjectDirective(ctx, "d1", update)
	require.NoError(t, err)

	client = newStrictClient(t, mockEmptyHandler(t, http.MethodDelete, "/v2/architecture/project-directives/d1", http.StatusNoContent))
	_, err = client.V2.Architecture.DeleteProjectDirective(ctx, "d1")
	require.NoError(t, err)
}

func TestArchitectureService_ProjectDirectives_ValidationError(t *testing.T) {
	ctx := context.Background()
	svc := newLocalhostClient(t).V2.Architecture

	for _, opt := range []*ArchitectureListProjectDirectivesOptions{
		nil,
		{},
		{ProjectId: "p", PaginationParamsV2: PaginationParamsV2{PageSize: 1001}},
		{ProjectId: "p", PaginationParamsV2: PaginationParamsV2{PageIndex: -1}},
	} {
		_, _, err := svc.ListProjectDirectives(ctx, opt)
		require.Error(t, err)
	}

	for _, opt := range []*ArchitectureUpdateProjectDirectiveOptions{
		nil,
		{},
		{Type: "BOGUS", Ecosystem: "java", GraphType: "file_graph", FromNodeKey: "a", ToNodeKey: "b"},
		{Type: "REMOVE_EDGE", GraphType: "file_graph", FromNodeKey: "a", ToNodeKey: "b"},
		{Type: "REMOVE_EDGE", Ecosystem: "java", GraphType: "bogus", FromNodeKey: "a", ToNodeKey: "b"},
		{Type: "REMOVE_EDGE", Ecosystem: "java", GraphType: "file_graph", ToNodeKey: "b"},
		{Type: "REMOVE_EDGE", Ecosystem: "java", GraphType: "file_graph", FromNodeKey: "a"},
	} {
		_, _, err := svc.UpdateProjectDirective(ctx, "d", opt)
		require.Error(t, err)
	}

	_, _, err := svc.CreateProjectDirective(ctx, nil)
	require.Error(t, err)
	_, _, err = svc.CreateProjectDirective(ctx, &ArchitectureCreateProjectDirectiveOptions{})
	require.Error(t, err)
	_, _, err = svc.GetProjectDirective(ctx, "")
	require.Error(t, err)
	_, _, err = svc.UpdateProjectDirective(ctx, "", nil)
	require.Error(t, err)
	_, err = svc.DeleteProjectDirective(ctx, "")
	require.Error(t, err)
}

func TestArchitectureService_ProjectIntendedArchitectures(t *testing.T) {
	ctx := context.Background()
	model := json.RawMessage(architectureIntendedPayload)
	perspectives := []ArchitectureModelPerspective{{Language: "py", Qualifiers: "file"}}

	client := newStrictClient(t, mockHandlerWithParams(t, http.MethodGet, "/v2/architecture/project-intended-architectures", http.StatusOK,
		map[string]string{"projectId": "p1"}, map[string]any{"intendedArchitectures": []any{model}}))
	list, _, err := client.V2.Architecture.ListProjectIntendedArchitectures(ctx, &ArchitectureListProjectIntendedArchitecturesOptions{ProjectId: "p1"})
	require.NoError(t, err)
	require.Len(t, list.IntendedArchitectures, 1)
	assert.Equal(t, "p1", list.IntendedArchitectures[0].Perspectives[0].Groups[1].PatternId)

	create := &ArchitectureCreateProjectIntendedArchitectureOptions{ProjectId: "p1", Perspectives: perspectives}
	client = newStrictClient(t, mockJSONBodyHandler(t, http.MethodPost, "/v2/architecture/project-intended-architectures", http.StatusCreated, create, model))
	created, _, err := client.V2.Architecture.CreateProjectIntendedArchitecture(ctx, create)
	require.NoError(t, err)
	assert.Equal(t, "m1", created.Id)

	update := &ArchitectureUpdateProjectIntendedArchitectureOptions{Perspectives: perspectives}
	client = newStrictClient(t, mockPatchHandler(t, "/v2/architecture/project-intended-architectures/m1", http.StatusOK, update, model))
	_, _, err = client.V2.Architecture.UpdateProjectIntendedArchitecture(ctx, "m1", update)
	require.NoError(t, err)

	client = newStrictClient(t, mockEmptyHandler(t, http.MethodDelete, "/v2/architecture/project-intended-architectures/m1", http.StatusNoContent))
	_, err = client.V2.Architecture.DeleteProjectIntendedArchitecture(ctx, "m1")
	require.NoError(t, err)

	svc := newLocalhostClient(t).V2.Architecture
	_, _, err = svc.ListProjectIntendedArchitectures(ctx, nil)
	require.Error(t, err)
	_, _, err = svc.CreateProjectIntendedArchitecture(ctx, nil)
	require.Error(t, err)
	_, _, err = svc.CreateProjectIntendedArchitecture(ctx, &ArchitectureCreateProjectIntendedArchitectureOptions{Perspectives: perspectives})
	require.Error(t, err)
	_, _, err = svc.UpdateProjectIntendedArchitecture(ctx, "", update)
	require.Error(t, err)
	_, err = svc.DeleteProjectIntendedArchitecture(ctx, "")
	require.Error(t, err)

	for _, opt := range []*ArchitectureUpdateProjectIntendedArchitectureOptions{
		nil,
		{},
		{Perspectives: []ArchitectureModelPerspective{{Qualifiers: "file"}}},
		{Perspectives: []ArchitectureModelPerspective{{Language: "cobol", Qualifiers: "file"}}},
		{Perspectives: []ArchitectureModelPerspective{{Language: "py"}}},
	} {
		_, _, err = svc.UpdateProjectIntendedArchitecture(ctx, "m1", opt)
		require.Error(t, err)
	}
}

func TestArchitectureService_DeprecatedIntendedArchitectures(t *testing.T) {
	ctx := context.Background()
	model := map[string]any{"id": "m1", "intendedArchitectures": []any{map[string]any{"language": "py", "qualifiers": "file", "groups": []any{}, "constraints": []any{}, "label": nil, "description": nil}}}
	perspectives := []ArchitectureModelPerspective{{Language: "py", Qualifiers: "file"}}

	client := newStrictClient(t, mockHandlerWithParams(t, http.MethodGet, "/v2/architecture/intended-architectures", http.StatusOK, map[string]string{"projectId": "p1"}, model))
	got, _, err := client.V2.Architecture.GetIntendedArchitectures(ctx, &ArchitectureGetIntendedArchitecturesOptions{ProjectId: "p1"})
	require.NoError(t, err)
	assert.Equal(t, "m1", got.Id)

	create := &ArchitectureCreateIntendedArchitecturesOptions{ProjectId: "p1", IntendedArchitectures: perspectives}
	client = newStrictClient(t, mockJSONBodyHandler(t, http.MethodPost, "/v2/architecture/intended-architectures", http.StatusCreated, create, model))
	_, _, err = client.V2.Architecture.CreateIntendedArchitectures(ctx, create)
	require.NoError(t, err)

	update := &ArchitectureUpdateIntendedArchitecturesOptions{IntendedArchitectures: perspectives}
	client = newStrictClient(t, mockPatchHandler(t, "/v2/architecture/intended-architectures/m1", http.StatusOK, update, model))
	_, _, err = client.V2.Architecture.UpdateIntendedArchitectures(ctx, "m1", update)
	require.NoError(t, err)

	client = newStrictClient(t, mockEmptyHandler(t, http.MethodDelete, "/v2/architecture/intended-architectures/m1", http.StatusNoContent))
	_, err = client.V2.Architecture.DeleteIntendedArchitectures(ctx, "m1")
	require.NoError(t, err)

	svc := newLocalhostClient(t).V2.Architecture
	_, _, err = svc.GetIntendedArchitectures(ctx, nil)
	require.Error(t, err)
	_, _, err = svc.CreateIntendedArchitectures(ctx, nil)
	require.Error(t, err)
	_, _, err = svc.CreateIntendedArchitectures(ctx, &ArchitectureCreateIntendedArchitecturesOptions{})
	require.Error(t, err)
	_, _, err = svc.UpdateIntendedArchitectures(ctx, "", update)
	require.Error(t, err)
	_, _, err = svc.UpdateIntendedArchitectures(ctx, "m1", nil)
	require.Error(t, err)
	_, err = svc.DeleteIntendedArchitectures(ctx, "")
	require.Error(t, err)
}

func TestArchitectureService_BranchResults(t *testing.T) {
	ctx := context.Background()

	client := newStrictClient(t, mockHandlerWithParams(t, http.MethodGet, "/v2/architecture/current-architectures", http.StatusOK,
		map[string]string{"organizationId": "org", "branchId": "b", "language": "py"}, json.RawMessage(architectureCurrentPayload)))
	current, _, err := client.V2.Architecture.GetCurrentArchitectures(ctx, &ArchitectureGetCurrentArchitecturesOptions{OrganizationId: "org", BranchId: "b", Language: "py"})
	require.NoError(t, err)
	require.Len(t, current.CurrentArchitectures, 1)
	assert.EqualValues(t, 9, current.CurrentArchitectures[0].NodeCount)
	assert.Equal(t, "/", current.CurrentArchitectures[0].Nodes[0].Separator)
	assert.Equal(t, 13, current.CurrentArchitectures[0].Nodes[0].Nodes[0].Edges[0].ToId)

	client = newStrictClient(t, mockHandler(t, http.MethodGet, "/v2/architecture/project-summaries", http.StatusOK, json.RawMessage(architectureSummariesPayload)))
	summaries, _, err := client.V2.Architecture.GetProjectSummaries(ctx, &ArchitectureGetProjectSummariesOptions{OrganizationId: "org", BranchId: "b"})
	require.NoError(t, err)
	require.Len(t, summaries.ProjectSummaries, 1)
	assert.EqualValues(t, 3, summaries.ProjectSummaries[0].Deviations.Total)
	assert.EqualValues(t, 6, *summaries.ProjectSummaries[0].Coverage.TotalArtifacts)

	client = newStrictClient(t, mockHandlerWithParams(t, http.MethodGet, "/v2/architecture/project-findings", http.StatusOK,
		map[string]string{"organizationId": "org", "branchId": "b", "category": "deviation"}, json.RawMessage(architectureFindingsPayload)))
	findings, _, err := client.V2.Architecture.ListProjectFindings(ctx, &ArchitectureListProjectFindingsOptions{OrganizationId: "org", BranchId: "b", Category: ArchitectureFindingCategoryDeviation})
	require.NoError(t, err)
	require.Len(t, findings.Findings, 5)
	assert.Equal(t, "core-to-app", findings.Findings[0].Details.AssertionName)
	assert.Equal(t, "disallowedDependency", findings.Findings[1].Details.Reason)
	assert.Nil(t, findings.Findings[2].Details.MisplacedComponentCount)
	assert.Len(t, findings.Findings[3].Details.NodeKeys, 3)
	assert.EqualValues(t, 2, *findings.Findings[4].Details.FragmentCount)
}

func TestArchitectureService_BranchResults_ValidationError(t *testing.T) {
	ctx := context.Background()
	svc := newLocalhostClient(t).V2.Architecture

	for _, opt := range []*ArchitectureGetCurrentArchitecturesOptions{nil, {OrganizationId: "o", BranchId: "b"}, {BranchId: "b", Language: "py"}, {OrganizationId: "o", Language: "py"}, {OrganizationId: "o", BranchId: "b", Language: "cobol"}} {
		_, _, err := svc.GetCurrentArchitectures(ctx, opt)
		require.Error(t, err)
	}

	for _, opt := range []*ArchitectureGetProjectSummariesOptions{nil, {}, {OrganizationId: "o", BranchId: "b", Language: "cobol"}} {
		_, _, err := svc.GetProjectSummaries(ctx, opt)
		require.Error(t, err)
	}

	for _, opt := range []*ArchitectureListProjectFindingsOptions{
		nil,
		{},
		{OrganizationId: "o", BranchId: "b", Type: "bogus"},
		{OrganizationId: "o", BranchId: "b", Category: "bogus"},
		{OrganizationId: "o", BranchId: "b", PaginationParamsV2: PaginationParamsV2{PageSize: 1001}},
	} {
		_, _, err := svc.ListProjectFindings(ctx, opt)
		require.Error(t, err)
	}
}
