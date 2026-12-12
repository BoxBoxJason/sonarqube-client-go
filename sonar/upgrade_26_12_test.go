package sonar

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Community Build 26.12 added ORGANIZATION to the entity types of the
// entity-scoped history endpoints, and not to the flattened per-project ones.
func TestHistoryService_OrganizationEntityType(t *testing.T) {
	svc := &HistoryService{client: newLocalhostClient(t)}
	const start = "2026-06-01T00:00:00Z"

	require.NoError(t, svc.ValidateIssueCountHistoryOpt(&HistoryIssueCountHistoryOptions{
		EntityID: "id", EntityType: HistoryEntityTypeOrganization, StartDate: start,
	}))
	require.NoError(t, svc.ValidateMeasuresHistoryOpt(&HistoryMeasuresHistoryOptions{
		EntityID: "id", EntityType: HistoryEntityTypeOrganization, MetricKeys: []string{"ncloc"}, StartDate: start,
	}))
	require.NoError(t, svc.ValidateGetIssueDensityHistoryOpt(&HistoryGetIssueDensityHistoryOptions{
		EntityId: "id", EntityType: HistoryEntityTypeOrganization, StartDate: start,
	}))
	require.NoError(t, svc.ValidateGetIssueResolutionHistoryOpt(&HistoryGetIssueResolutionHistoryOptions{
		EntityId: "id", EntityType: HistoryEntityTypeOrganization, Statistic: "MTTR", StartDate: start,
	}))

	assert.Error(t, svc.ValidateProjectIssueCountsOpt(&HistoryProjectIssueCountsOptions{
		EntityType: HistoryEntityTypeOrganization, EntityID: "id",
	}))
	assert.Error(t, svc.ValidateGetScaResolutionHistoryOpt(&HistoryGetScaResolutionHistoryOptions{
		EntityId: "id", EntityType: HistoryEntityTypeOrganization, Statistic: "SCA_MTTR", StartDate: start,
	}))
}
