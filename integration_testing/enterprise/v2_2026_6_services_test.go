package enterprise_test

import (
	"context"
	"net/http"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/boxboxjason/sonarqube-client-go/v2/integration_testing/helpers"
	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
)

// Specs for the endpoints introduced with SonarQube 2026.6. They run against an
// unlicensed Enterprise Edition instance without any analysis, so endpoints that
// need a license are only exercised up to the error they return.
var _ = Describe("SonarQube 2026.6 V2 services", Ordered, func() {
	var (
		client     *sonar.Client
		cleanup    *helpers.CleanupManager
		projectKey string
		projectID  string
		branchID   string
		ctx        = context.Background()
	)

	BeforeAll(func() {
		var err error
		client, err = helpers.NewDefaultClient()
		Expect(err).NotTo(HaveOccurred())
		cleanup = helpers.NewCleanupManager(client)

		_, err = client.Settings.Set(ctx, &sonar.SettingsSetOptions{Key: architectureEnterpriseSetting, Value: "true"})
		Expect(err).NotTo(HaveOccurred())
		cleanup.RegisterCleanup("setting", architectureEnterpriseSetting, func() error {
			_, err := client.Settings.Reset(ctx, &sonar.SettingsResetOptions{Keys: []string{architectureEnterpriseSetting}})
			return err
		})

		projectKey = helpers.UniqueResourceName("v2-2026-6")
		_, _, err = client.Projects.Create(ctx, &sonar.ProjectsCreateOptions{Name: projectKey, Project: projectKey})
		Expect(err).NotTo(HaveOccurred())
		cleanup.RegisterCleanup("project", projectKey, func() error {
			_, err := client.Projects.Delete(ctx, &sonar.ProjectsDeleteOptions{Project: projectKey})
			return err
		})
		projectID = projectUUID(client, projectKey)

		branches, _, err := client.ProjectBranches.List(ctx, &sonar.ProjectBranchesListOptions{Project: projectKey})
		Expect(err).NotTo(HaveOccurred())
		Expect(branches.Branches).NotTo(BeEmpty())
		branchID = branches.Branches[0].BranchID
	})

	AfterAll(func() {
		for _, err := range cleanup.Cleanup() {
			GinkgoWriter.Printf("Cleanup error: %v\n", err)
		}
	})

	// =========================================================================
	// Architecture
	// =========================================================================
	Describe("Architecture assertions", func() {
		It("should create, get, list, update and delete an assertion", func() {
			name := helpers.UniqueResourceName("assertion")
			conditions := []sonar.ArchitectureAssertionCondition{{Language: "java", From: []string{"com.core.**"}, To: []string{"com.web.**"}}}

			created, resp, err := client.V2.Architecture.CreateAssertion(ctx, &sonar.ArchitectureCreateAssertionOptions{
				Kind:             sonar.ArchitectureAssertionKindDeny,
				Message:          "core must not depend on web",
				Name:             name,
				OrganizationId:   defaultOrganizationID,
				FromToConditions: conditions,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusCreated))
			DeferCleanup(func() { _, _ = client.V2.Architecture.DeleteAssertion(ctx, created.Id) })
			Expect(created.OrganizationId).To(Equal(defaultOrganizationID))
			Expect(created.FromToConditions).To(Equal(conditions))

			got, _, err := client.V2.Architecture.GetAssertion(ctx, created.Id)
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(Equal(created))

			list, _, err := client.V2.Architecture.ListAssertions(ctx, &sonar.ArchitectureListAssertionsOptions{OrganizationId: defaultOrganizationID})
			Expect(err).NotTo(HaveOccurred())
			Expect(list.Assertions).To(ContainElement(*created))

			updated, _, err := client.V2.Architecture.UpdateAssertion(ctx, created.Id, &sonar.ArchitectureUpdateAssertionOptions{Message: "updated"})
			Expect(err).NotTo(HaveOccurred())
			Expect(updated.Message).To(Equal("updated"))
			Expect(updated.Name).To(Equal(name))
			Expect(updated.FromToConditions).To(Equal(conditions))

			resp, err = client.V2.Architecture.DeleteAssertion(ctx, created.Id)
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusNoContent))

			_, resp, err = client.V2.Architecture.GetAssertion(ctx, created.Id)
			Expect(err).To(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
		})
	})

	Describe("Architecture organization models", func() {
		It("should create, get, list, update and delete a model", func() {
			created, resp, err := client.V2.Architecture.CreateOrganizationModel(ctx, &sonar.ArchitectureCreateOrganizationModelOptions{OrganizationId: defaultOrganizationID})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusCreated))
			DeferCleanup(func() { _, _ = client.V2.Architecture.DeleteOrganizationModel(ctx, created.Id) })
			Expect(created.LastUpdate).NotTo(BeEmpty())

			got, _, err := client.V2.Architecture.GetOrganizationModel(ctx, created.Id)
			Expect(err).NotTo(HaveOccurred())
			Expect(got.OrganizationId).To(Equal(defaultOrganizationID))

			list, _, err := client.V2.Architecture.ListOrganizationModels(ctx, &sonar.ArchitectureListOrganizationModelsOptions{OrganizationId: defaultOrganizationID})
			Expect(err).NotTo(HaveOccurred())
			Expect(list.Results).To(HaveLen(1))

			updated, _, err := client.V2.Architecture.UpdateOrganizationModel(ctx, created.Id, &sonar.ArchitectureUpdateOrganizationModelOptions{})
			Expect(err).NotTo(HaveOccurred())
			Expect(updated.Id).To(Equal(created.Id))

			resp, err = client.V2.Architecture.DeleteOrganizationModel(ctx, created.Id)
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusNoContent))
		})
	})

	Describe("Architecture project directives", func() {
		It("should create, get, list, update and delete a directive", func() {
			created, resp, err := client.V2.Architecture.CreateProjectDirective(ctx, &sonar.ArchitectureCreateProjectDirectiveOptions{
				ProjectId: projectID, Type: "REMOVE_EDGE", Ecosystem: "java", GraphType: "file_graph",
				FromNodeKey: "src/a", ToNodeKey: "src/b", Description: "e2e",
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusCreated))
			Expect(created.ProjectId).To(Equal(projectID))

			got, _, err := client.V2.Architecture.GetProjectDirective(ctx, created.Id)
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(Equal(created))

			list, _, err := client.V2.Architecture.ListProjectDirectives(ctx, &sonar.ArchitectureListProjectDirectivesOptions{
				ProjectId: projectID, PaginationParamsV2: sonar.PaginationParamsV2{PageSize: 1000},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(list.ProjectDirectives).To(ConsistOf(*created))
			Expect(list.Page.Total).To(BeEquivalentTo(1))

			updated, _, err := client.V2.Architecture.UpdateProjectDirective(ctx, created.Id, &sonar.ArchitectureUpdateProjectDirectiveOptions{
				Type: "REMOVE_EDGE", Ecosystem: "java", GraphType: "file_graph", FromNodeKey: "src/a", ToNodeKey: "src/c",
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(updated.ToNodeKey).To(Equal("src/c"))
			Expect(updated.Description).To(Equal("e2e"))

			resp, err = client.V2.Architecture.DeleteProjectDirective(ctx, created.Id)
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusNoContent))
		})
	})

	Describe("Architecture intended architectures", func() {
		perspectives := []sonar.ArchitectureModelPerspective{{
			Language:    "java",
			Qualifiers:  "namespace",
			Label:       "backend",
			Groups:      []sonar.ArchitectureModelGroup{{Label: "core", Patterns: []string{"com.core.**"}}, {Label: "web", Patterns: []string{"com.web.**"}}},
			Constraints: []sonar.ArchitectureConstraint{{From: "web", To: "core"}},
		}}

		It("should create, list, update and delete a project model", func() {
			created, resp, err := client.V2.Architecture.CreateProjectIntendedArchitecture(ctx, &sonar.ArchitectureCreateProjectIntendedArchitectureOptions{
				ProjectId: projectID, Perspectives: perspectives,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusCreated))
			Expect(created.Perspectives).To(HaveLen(1))
			Expect(created.Perspectives[0].Groups).To(HaveLen(2))

			list, _, err := client.V2.Architecture.ListProjectIntendedArchitectures(ctx, &sonar.ArchitectureListProjectIntendedArchitecturesOptions{ProjectId: projectID})
			Expect(err).NotTo(HaveOccurred())
			Expect(list.IntendedArchitectures).To(ConsistOf(*created))

			updated, _, err := client.V2.Architecture.UpdateProjectIntendedArchitecture(ctx, created.Id, &sonar.ArchitectureUpdateProjectIntendedArchitectureOptions{
				Perspectives: []sonar.ArchitectureModelPerspective{{Language: "py", Qualifiers: "file"}},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(updated.Perspectives).To(HaveLen(1))
			Expect(updated.Perspectives[0].Language).To(Equal("py"))

			resp, err = client.V2.Architecture.DeleteProjectIntendedArchitecture(ctx, created.Id)
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusNoContent))
		})

		It("should manage a project model through the deprecated endpoints", func() {
			created, resp, err := client.V2.Architecture.CreateIntendedArchitectures(ctx, &sonar.ArchitectureCreateIntendedArchitecturesOptions{
				ProjectId: projectID, IntendedArchitectures: perspectives,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusCreated))

			got, _, err := client.V2.Architecture.GetIntendedArchitectures(ctx, &sonar.ArchitectureGetIntendedArchitecturesOptions{ProjectId: projectID})
			Expect(err).NotTo(HaveOccurred())
			Expect(got.Id).To(Equal(created.Id))

			updated, _, err := client.V2.Architecture.UpdateIntendedArchitectures(ctx, created.Id, &sonar.ArchitectureUpdateIntendedArchitecturesOptions{IntendedArchitectures: perspectives})
			Expect(err).NotTo(HaveOccurred())
			Expect(updated.IntendedArchitectures).To(HaveLen(1))

			resp, err = client.V2.Architecture.DeleteIntendedArchitectures(ctx, created.Id)
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusNoContent))
		})
	})

	Describe("Architecture results of a branch without analysis", func() {
		It("should return empty current architectures, summaries and findings", func() {
			current, resp, err := client.V2.Architecture.GetCurrentArchitectures(ctx, &sonar.ArchitectureGetCurrentArchitecturesOptions{
				OrganizationId: defaultOrganizationID, BranchId: branchID, Language: "java",
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
			Expect(current.CurrentArchitectures).To(BeEmpty())

			summaries, _, err := client.V2.Architecture.GetProjectSummaries(ctx, &sonar.ArchitectureGetProjectSummariesOptions{
				OrganizationId: defaultOrganizationID, BranchId: branchID,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(summaries.ProjectSummaries).To(BeEmpty())

			findings, _, err := client.V2.Architecture.ListProjectFindings(ctx, &sonar.ArchitectureListProjectFindingsOptions{
				OrganizationId: defaultOrganizationID, BranchId: branchID, Language: "java",
				Type: sonar.ArchitectureFindingTypeTangle, Category: sonar.ArchitectureFindingCategoryFlaw,
				PaginationParamsV2: sonar.PaginationParamsV2{PageIndex: 1, PageSize: 1000},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(findings.Findings).To(BeEmpty())
			Expect(findings.Page.PageSize).To(BeEquivalentTo(1000))
		})
	})

	// =========================================================================
	// CBOM
	// =========================================================================
	Describe("CBOM", func() {
		It("should report CBOM as disabled without a license", func() {
			enablement, resp, err := client.V2.Cbom.GetEnablement(ctx, &sonar.CbomGetEnablementOptions{OrganizationId: defaultOrganizationID})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
			Expect(enablement.Enabled).To(BeFalse())
		})

		It("should return no report for several branches", func() {
			opt := &sonar.CbomReportsOptions{BranchIds: []string{branchID, newUUID()}}

			reports, resp, err := client.V2.Cbom.ListReports(ctx, opt)
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
			Expect(reports.Reports).To(BeEmpty())

			availability, _, err := client.V2.Cbom.GetReportAvailability(ctx, opt)
			Expect(err).NotTo(HaveOccurred())
			Expect(availability.AvailableBranchIds).To(BeEmpty())
		})

		It("should not submit a report for an unknown Compute Engine task", func() {
			_, resp, err := client.V2.Cbom.SubmitReport(ctx, &sonar.CbomSubmitReportOptions{CeTaskId: newUUID(), Report: map[string]any{"bomFormat": "CycloneDX"}})
			Expect(err).To(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
		})
	})

	// =========================================================================
	// SCA
	// =========================================================================
	Describe("SCA", func() {
		It("should check the fixability of unknown risks", func() {
			result, resp, err := client.V2.Sca.BulkCheckFixability(ctx, &sonar.ScaBulkFixabilityOptions{IssueReleaseKeys: []string{newUUID()}})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
			Expect(result.FixableIssueReleaseKeys).To(BeEmpty())
		})

		It("should list the languages supported by reachability", func() {
			result, resp, err := client.V2.Sca.GetReachabilityLanguages(ctx, &sonar.ScaReachabilityLanguagesOptions{ProjectKey: projectKey})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
			Expect(result.Languages).To(ContainElement("java"))
		})
	})

	// =========================================================================
	// Context augmentation
	// =========================================================================
	Describe("Context augmentation", func() {
		It("should record an architecture constraints event sent over ASC", func() {
			resp, err := client.V2.Cag.RecordImpactEvent(ctx, &sonar.CagRecordImpactEventOptions{
				OrganizationId: defaultOrganizationID,
				ProjectId:      projectID,
				InvocationId:   newUUID(),
				CagInstanceId:  "e2e",
				EventType:      "ARCHITECTURE_CONSTRAINTS",
				EventVersion:   1,
				Success:        true,
				Transport:      "ASC",
				Payload:        map[string]any{"constraintCount": 2},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusAccepted))
		})
	})

	// =========================================================================
	// GitLab synchronization
	// =========================================================================
	Describe("GitLab synchronization status", func() {
		It("should report the auto-provisioning as disabled without a configuration", func() {
			status, resp, err := client.V2.DopTranslation.GetGitlabSynchronizationStatus(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
			Expect(status.Enabled).To(BeFalse())
			Expect(status.LastSync).To(BeNil())
		})
	})

	// =========================================================================
	// Security reports
	// =========================================================================
	Describe("Security reports", func() {
		It("should show and download the standards added in 2026.6", func() {
			_, resp, err := client.SecurityReports.Show(ctx, &sonar.SecurityReportsShowOptions{Project: projectKey, Standard: "cra"})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			_, resp, err = client.SecurityReports.Download(ctx, &sonar.SecurityReportsDownloadOptions{Project: projectKey, Standards: []string{"cra", "owaspLlmTop10-2026"}})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
		})
	})
})
