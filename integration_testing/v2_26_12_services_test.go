package integration_testing_test

import (
	"context"
	"errors"
	"net/http"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/boxboxjason/sonarqube-client-go/v2/integration_testing/helpers"
	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
)

// Specs for the endpoints added or changed with SonarQube Community Build 26.12:
// the enterprise-scoped onboarding rollup, the onboarding CI configuration
// endpoints, the ORGANIZATION history entity type and group notification channels.
// Servers older than 26.12 skip the specs of endpoints they do not serve.
var _ = Describe("SonarQube 26.12 services", Ordered, func() {
	var (
		client *sonar.Client
		ctx    = context.Background()
	)

	BeforeAll(func() {
		var err error
		client, err = helpers.NewDefaultClient()
		Expect(err).NotTo(HaveOccurred())
	})

	Describe("Onboarding enterprise rollup", func() {
		BeforeAll(func() {
			_, resp, err := client.V2.Onboarding.GetOrganizations(ctx, &sonar.OnboardingGetOrganizationsOptions{EnterpriseId: sonar.OnboardingDefaultEnterpriseID})
			if err != nil && resp != nil && resp.StatusCode == http.StatusNotFound {
				Skip("onboarding/organizations is not available on this SonarQube version")
			}
		})

		It("should list the single organization of the server", func() {
			result, resp, err := client.V2.Onboarding.GetOrganizations(ctx, &sonar.OnboardingGetOrganizationsOptions{
				EnterpriseId: sonar.OnboardingDefaultEnterpriseID,
				Sort:         "NAME",
				Direction:    "ASC",
				PageSize:     10,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
			Expect(result.Page.PageSize).To(Equal(int32(10)))
			Expect(result.Page.Total).To(Equal(int32(1)))
			Expect(result.Coverage.OrganizationsTotal).To(Equal(int64(1)))
			Expect(result.Organizations).To(HaveLen(1))
			Expect(result.Organizations[0].Key).To(Equal("instance"))
			Expect(result.Organizations[0].Availability).To(Equal("AVAILABLE"))
			Expect(result.Organizations[0].Projects).NotTo(BeNil())
		})

		It("should reject an unknown enterprise", func() {
			_, resp, err := client.V2.Onboarding.GetOrganizations(ctx, &sonar.OnboardingGetOrganizationsOptions{
				EnterpriseId: "00000000-0000-4000-0000-000000000000",
			})
			Expect(err).To(HaveOccurred())
			Expect(resp).NotTo(BeNil())
			Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
		})

		It("should require the enterprise id", func() {
			_, resp, err := client.V2.Onboarding.GetOrganizations(ctx, &sonar.OnboardingGetOrganizationsOptions{})
			Expect(err).To(HaveOccurred())
			Expect(resp).To(BeNil())
		})

		It("should roll the overview up for the enterprise", func() {
			result, _, err := client.V2.Onboarding.GetOverview(ctx, &sonar.OnboardingGetOverviewOptions{EnterpriseId: sonar.OnboardingDefaultEnterpriseID})
			Expect(err).NotTo(HaveOccurred())
			Expect(result.Coverage).NotTo(BeNil())
			Expect(result.Coverage.OrganizationsTotal).To(Equal(int64(1)))
			Expect(result.Steps.DevopsPlatforms.Total).To(Equal(int64(1)))
		})

		It("should not return the coverage outside the enterprise scope", func() {
			result, _, err := client.V2.Onboarding.GetOverview(ctx, &sonar.OnboardingGetOverviewOptions{})
			Expect(err).NotTo(HaveOccurred())
			Expect(result.Coverage).To(BeNil())
		})

		It("should roll the statistics up for the enterprise", func() {
			result, _, err := client.V2.Onboarding.GetStatistics(ctx, &sonar.OnboardingGetStatisticsOptions{EnterpriseId: sonar.OnboardingDefaultEnterpriseID})
			Expect(err).NotTo(HaveOccurred())
			Expect(result.Coverage).NotTo(BeNil())
			Expect(result.Coverage.OrganizationsTotal).To(Equal(int64(1)))
		})
	})

	Describe("Onboarding CI configuration", func() {
		const projectKey = "e2e-ci-configuration-project"

		var capabilities *sonar.OnboardingCiConfigurationCapabilities

		BeforeAll(func() {
			var (
				resp *http.Response
				err  error
			)

			capabilities, resp, err = client.V2.Onboarding.GetCiConfigurationCapabilities(ctx, nil)
			if err != nil && resp != nil && resp.StatusCode == http.StatusNotFound {
				Skip("onboarding/ci-configuration is not available on this SonarQube version")
			}
			Expect(err).NotTo(HaveOccurred())

			_, _, err = client.Projects.Create(ctx, &sonar.ProjectsCreateOptions{Name: "E2E CI configuration", Project: projectKey})
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(func() {
				_, _ = client.Projects.Delete(ctx, &sonar.ProjectsDeleteOptions{Project: projectKey})
			})
		})

		It("should report the capabilities", func() {
			Expect(capabilities.Providers).To(ConsistOf("GITLAB", "GITHUB"))
			Expect(capabilities.Status).To(BeTrue())
		})

		It("should report the CI configuration status of projects", func() {
			result, resp, err := client.V2.Onboarding.GetCiConfigurationStatus(ctx, &sonar.OnboardingGetCiConfigurationStatusOptions{
				ProjectKeys: []string{projectKey, "e2e-ci-configuration-missing"},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
			Expect(result.Projects).To(HaveLen(2))
			Expect(result.Projects[0].ProjectKey).To(Equal(projectKey))
			// The project is bound to no DevOps platform, so no merge request can be found.
			Expect(result.Projects[0].State).To(Equal("UNKNOWN"))
			Expect(result.Projects[0].Provider).To(BeEmpty())
		})

		It("should require at least one project key", func() {
			_, resp, err := client.V2.Onboarding.GetCiConfigurationStatus(ctx, &sonar.OnboardingGetCiConfigurationStatusOptions{})
			Expect(err).To(HaveOccurred())
			Expect(resp).To(BeNil())
		})

		It("should list runs when they are available", func() {
			result, resp, err := client.V2.Onboarding.ListCiConfigurationRuns(ctx, &sonar.OnboardingListCiConfigurationRunsOptions{PageSize: 5})
			if capabilities.Runs {
				Expect(err).NotTo(HaveOccurred())
				Expect(result).NotTo(BeNil())

				return
			}

			// SonarQube Server keeps the runs feature flag off: every runs endpoint answers 404.
			Expect(err).To(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
			Expect(err.Error()).To(ContainSubstring("CI configuration runs are not available"))
		})

		It("should answer 404 on the other runs endpoints when runs are not available", func() {
			if capabilities.Runs {
				Skip("CI configuration runs are available; creating one needs a real DevOps platform")
			}

			const runID = "00000000-0000-4000-0000-0000000000aa"

			_, resp, err := client.V2.Onboarding.GetCiConfigurationRun(ctx, &sonar.OnboardingCiConfigurationRunOptions{Id: runID})
			Expect(err).To(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusNotFound))

			_, resp, err = client.V2.Onboarding.ListCiConfigurationRunItems(ctx, &sonar.OnboardingListCiConfigurationRunItemsOptions{
				Id: runID, Status: []string{"FAILED"},
			})
			Expect(err).To(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusNotFound))

			resp, err = client.V2.Onboarding.CancelCiConfigurationRun(ctx, &sonar.OnboardingCiConfigurationRunOptions{Id: runID})
			Expect(err).To(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusNotFound))

			_, resp, err = client.V2.Onboarding.CreateCiConfigurationRun(ctx, &sonar.OnboardingCreateCiConfigurationRunOptions{
				Provider:   "GITLAB",
				Selection:  sonar.OnboardingCiRunSelection{ProjectKeys: []string{projectKey}},
				DryRun:     true,
				Credential: sonar.OnboardingCiCredential{Type: "PERSONAL_ACCESS_TOKEN", Token: "e2e"},
			})
			Expect(err).To(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
		})
	})

	Describe("History ORGANIZATION entity type", func() {
		It("should send the ORGANIZATION entity type to the server", func() {
			_, resp, err := client.V2.History.GetIssueDensityHistory(ctx, &sonar.HistoryGetIssueDensityHistoryOptions{
				EntityId:   "e2e-organization",
				EntityType: sonar.HistoryEntityTypeOrganization,
				StartDate:  "2026-06-01T00:00:00Z",
			})

			// The SDK must not reject the value itself: the request reaches the server,
			// which answers 400 as long as it does not implement organization history.
			var validationErr *sonar.ValidationError
			if err != nil {
				Expect(errors.As(err, &validationErr)).To(BeFalse())
				Expect(resp).NotTo(BeNil())
				Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))
			}
		})
	})

	Describe("Group notification channels", func() {
		It("should list the group notification types available per channel", func() {
			result, resp, err := client.Notifications.ListGroups(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusOK))

			for _, available := range result.AvailableTypes {
				Expect(available.NotificationType).NotTo(BeEmpty())
				Expect(available.ChannelKey).NotTo(BeEmpty())
			}
		})

		It("should let the server reject a type the channel does not support", func() {
			types, _, err := client.Notifications.List(ctx, &sonar.NotificationsListOptions{Filter: "groupSubscription"})
			Expect(err).NotTo(HaveOccurred())

			if len(types.GlobalTypes) > 0 {
				Skip("this server has group notification types")
			}

			groupName := helpers.UniqueResourceName("notif-channel")
			group, _, err := client.V2.Authorizations.CreateGroup(ctx, &sonar.AuthorizationsCreateGroupOptions{Name: groupName})
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(func() {
				_, _ = client.V2.Authorizations.DeleteGroup(ctx, group.Id)
			})

			// Community Build has no group notification type, on any channel.
			resp, err := client.Notifications.AddGroup(ctx, &sonar.NotificationsGroupOptions{
				GroupUuid: group.Id,
				Type:      sonar.NotificationGroupTypeSecurityAlertRaised,
				Channel:   sonar.NotificationChannelBanner,
			})
			Expect(err).To(HaveOccurred())
			Expect(resp).NotTo(BeNil())
			Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))
			Expect(err.Error()).To(ContainSubstring("Unsupported notification type"))
		})
	})
})
