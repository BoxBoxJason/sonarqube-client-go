package sonar

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNotifications_Add(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/notifications/add", r.URL.Path)
		assert.Equal(t, "NewIssues", r.URL.Query().Get("type"))
		w.WriteHeader(http.StatusNoContent)
	})

	client := newTestClient(t, server.URL)

	opt := &NotificationsAddOptions{
		Type: "NewIssues",
	}

	resp, err := client.Notifications.Add(context.Background(), opt)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestNotifications_Add_WithAllOptions(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "NewIssues", r.URL.Query().Get("type"))
		assert.Equal(t, "email", r.URL.Query().Get("channel"))
		assert.Equal(t, "my-project", r.URL.Query().Get("project"))
		assert.Equal(t, "admin", r.URL.Query().Get("login"))
		w.WriteHeader(http.StatusNoContent)
	})

	client := newTestClient(t, server.URL)

	opt := &NotificationsAddOptions{
		Type:    "NewIssues",
		Channel: "email",
		Project: "my-project",
		Login:   "admin",
	}

	resp, err := client.Notifications.Add(context.Background(), opt)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestNotifications_Add_ValidationError(t *testing.T) {
	client := newLocalhostClient(t)

	// Nil option should fail validation.
	_, err := client.Notifications.Add(context.Background(), nil)
	assert.Error(t, err)

	// Missing Type should fail validation.
	_, err = client.Notifications.Add(context.Background(), &NotificationsAddOptions{})
	assert.Error(t, err)
}

func TestNotifications_List(t *testing.T) {
	server := newTestServer(t, mockHandler(t, http.MethodGet, "/notifications/list", http.StatusOK, &NotificationsList{
		Channels:        []string{"email"},
		GlobalTypes:     []string{"NewIssues", "NewAlerts"},
		PerProjectTypes: []string{"NewIssues"},
		Notifications: []Notification{
			{
				Type:        "NewIssues",
				Channel:     "email",
				Project:     "my-project",
				ProjectName: "My Project",
			},
		},
	}))

	client := newTestClient(t, server.URL)

	result, resp, err := client.Notifications.List(context.Background(), nil)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	require.NotNil(t, result)
	assert.Len(t, result.Channels, 1)
	assert.Equal(t, "email", result.Channels[0])
	assert.Len(t, result.GlobalTypes, 2)
	assert.Len(t, result.Notifications, 1)
	assert.Equal(t, "NewIssues", result.Notifications[0].Type)
}

func TestNotifications_List_WithLogin(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "admin", r.URL.Query().Get("login"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"channels": [], "globalTypes": [], "perProjectTypes": [], "notifications": []}`))
	})

	client := newTestClient(t, server.URL)

	opt := &NotificationsListOptions{
		Login: "admin",
	}

	_, resp, err := client.Notifications.List(context.Background(), opt)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestNotifications_Remove(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/notifications/remove", r.URL.Path)
		assert.Equal(t, "NewIssues", r.URL.Query().Get("type"))
		w.WriteHeader(http.StatusNoContent)
	})

	client := newTestClient(t, server.URL)

	opt := &NotificationsRemoveOptions{
		Type: "NewIssues",
	}

	resp, err := client.Notifications.Remove(context.Background(), opt)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestNotifications_Remove_ValidationError(t *testing.T) {
	client := newLocalhostClient(t)

	// Nil option should fail validation.
	_, err := client.Notifications.Remove(context.Background(), nil)
	assert.Error(t, err)

	// Missing Type should fail validation.
	_, err = client.Notifications.Remove(context.Background(), &NotificationsRemoveOptions{})
	assert.Error(t, err)
}

func TestNotifications_ValidateAddOpt(t *testing.T) {
	client := newLocalhostClient(t)

	// Valid option should pass.
	err := client.Notifications.ValidateAddOpt(&NotificationsAddOptions{
		Type: "NewIssues",
	})
	assert.NoError(t, err)

	// Nil option should fail.
	err = client.Notifications.ValidateAddOpt(nil)
	assert.Error(t, err)

	// Missing Type should fail.
	err = client.Notifications.ValidateAddOpt(&NotificationsAddOptions{})
	assert.Error(t, err)
}

func TestNotifications_ValidateListOpt(t *testing.T) {
	client := newLocalhostClient(t)

	// Nil option should be valid.
	err := client.Notifications.ValidateListOpt(nil)
	assert.NoError(t, err)

	// Empty option should be valid.
	err = client.Notifications.ValidateListOpt(&NotificationsListOptions{})
	assert.NoError(t, err)
}

func TestNotifications_ValidateRemoveOpt(t *testing.T) {
	client := newLocalhostClient(t)

	// Valid option should pass.
	err := client.Notifications.ValidateRemoveOpt(&NotificationsRemoveOptions{
		Type: "NewIssues",
	})
	assert.NoError(t, err)

	// Nil option should fail.
	err = client.Notifications.ValidateRemoveOpt(nil)
	assert.Error(t, err)

	// Missing Type should fail.
	err = client.Notifications.ValidateRemoveOpt(&NotificationsRemoveOptions{})
	assert.Error(t, err)
}

func TestNotifications_AddGroup(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/notifications/add_group", r.URL.Path)
		assert.Equal(t, "grp-1", r.URL.Query().Get("groupUuid"))
		assert.Equal(t, "security-alert-raised", r.URL.Query().Get("type"))
		w.WriteHeader(http.StatusNoContent)
	})

	client := newTestClient(t, server.URL)

	resp, err := client.Notifications.AddGroup(context.Background(), &NotificationsGroupOptions{
		GroupUuid: "grp-1",
		Type:      "security-alert-raised",
	})
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestNotifications_RemoveGroup(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/notifications/remove_group", r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	})

	client := newTestClient(t, server.URL)

	resp, err := client.Notifications.RemoveGroup(context.Background(), &NotificationsGroupOptions{
		GroupUuid: "grp-1",
		Type:      "security-alert-raised",
	})
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestNotifications_Group_ValidationError(t *testing.T) {
	client := newLocalhostClient(t)

	_, err := client.Notifications.AddGroup(context.Background(), nil)
	require.Error(t, err)

	_, err = client.Notifications.AddGroup(context.Background(), &NotificationsGroupOptions{Type: "security-alert-raised"})
	require.Error(t, err)

	_, err = client.Notifications.RemoveGroup(context.Background(), &NotificationsGroupOptions{GroupUuid: "g"})
	require.Error(t, err)
}

func TestNotifications_Group_AnyTypeAndChannel(t *testing.T) {
	// Since 2026.6 the allowed types depend on the channel, so the server is the only judge of the type.
	for _, call := range []struct {
		path string
		fn   func(*Client, *NotificationsGroupOptions) (*http.Response, error)
	}{
		{"/notifications/add_group", func(c *Client, o *NotificationsGroupOptions) (*http.Response, error) {
			return c.Notifications.AddGroup(context.Background(), o)
		}},
		{"/notifications/remove_group", func(c *Client, o *NotificationsGroupOptions) (*http.Response, error) {
			return c.Notifications.RemoveGroup(context.Background(), o)
		}},
	} {
		t.Run(call.path, func(t *testing.T) {
			server := newTestServer(t, mockEmptyHandlerWithParams(t, http.MethodPost, call.path, http.StatusNoContent, map[string]string{
				"groupUuid": "grp-1", "type": "custom-type", "channel": NotificationChannelBanner,
			}))
			client := newTestClient(t, server.URL)

			resp, err := call.fn(client, &NotificationsGroupOptions{GroupUuid: "grp-1", Type: "custom-type", Channel: NotificationChannelBanner})
			require.NoError(t, err)
			assert.Equal(t, http.StatusNoContent, resp.StatusCode)
		})
	}
}

func TestNotifications_ListGroups_AvailableTypes(t *testing.T) {
	// Response example served by a live SonarQube Community Build 26.12 instance
	// (api/webservices/response_example); its field names match the
	// GroupNotificationType protobuf message of that version.
	response := `{"availableTypes":[{"notificationType":"security-alert-raised","channelKey":"EmailNotificationChannel"},` +
		`{"notificationType":"security-alert-raised","channelKey":"BannerChannel"}],` +
		`"subscriptions":[{"groupUuid":"AU-TpxcA-iU5OvuD2FL7","groupName":"sonar-administrators",` +
		`"notificationType":"security-alert-raised","channelKey":"BannerChannel"}]}`
	server := newTestServer(t, mockHandler(t, http.MethodGet, "/notifications/list_groups", http.StatusOK, response))
	client := newTestClient(t, server.URL)

	result, _, err := client.Notifications.ListGroups(context.Background())
	require.NoError(t, err)
	assert.Equal(t, []NotificationsGroupNotificationType{
		{NotificationType: NotificationGroupTypeSecurityAlertRaised, ChannelKey: NotificationChannelEmail},
		{NotificationType: NotificationGroupTypeSecurityAlertRaised, ChannelKey: NotificationChannelBanner},
	}, result.AvailableTypes)
	require.Len(t, result.Subscriptions, 1)
	assert.Equal(t, NotificationChannelBanner, result.Subscriptions[0].ChannelKey)
}

func TestNotifications_ListGroupSubscriptions_ChannelKey(t *testing.T) {
	// Response example served by a live SonarQube Community Build 26.12 instance.
	response := `{"groupSubscriptions":[{"groupName":"security-team","notificationType":"security-alert-raised","channelKey":"BannerChannel"}]}`
	server := newTestServer(t, mockHandler(t, http.MethodGet, "/notifications/list_group_subscriptions", http.StatusOK, response))
	client := newTestClient(t, server.URL)

	result, _, err := client.Notifications.ListGroupSubscriptions(context.Background())
	require.NoError(t, err)
	assert.Equal(t, []NotificationsUserGroupSubscription{
		{GroupName: "security-team", NotificationType: NotificationGroupTypeSecurityAlertRaised, ChannelKey: NotificationChannelBanner},
	}, result.GroupSubscriptions)
}

func TestNotifications_ListGroups(t *testing.T) {
	// Payload captured from a live SonarQube 2026.5 Enterprise instance.
	response := `{"subscriptions":[{"groupUuid":"2eaac77e-c62e-4295-873f-d281fec20337","groupName":"sonar-users",` +
		`"notificationType":"security-alert-raised","channelKey":"EmailNotificationChannel"}]}`
	server := newTestServer(t, mockHandler(t, http.MethodGet, "/notifications/list_groups", http.StatusOK, response))
	client := newTestClient(t, server.URL)

	result, resp, err := client.Notifications.ListGroups(context.Background())
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, &NotificationsListGroups{
		Subscriptions: []NotificationsGroupSubscription{{
			GroupUuid:        "2eaac77e-c62e-4295-873f-d281fec20337",
			GroupName:        "sonar-users",
			NotificationType: "security-alert-raised",
			ChannelKey:       "EmailNotificationChannel",
		}},
	}, result)
}

func TestNotifications_ListGroupSubscriptions(t *testing.T) {
	// Payload captured from a live SonarQube 2026.5 Enterprise instance.
	response := `{"groupSubscriptions":[{"groupName":"sonar-users","notificationType":"security-alert-raised"}]}`
	server := newTestServer(t, mockHandler(t, http.MethodGet, "/notifications/list_group_subscriptions", http.StatusOK, response))
	client := newTestClient(t, server.URL)

	result, _, err := client.Notifications.ListGroupSubscriptions(context.Background())
	require.NoError(t, err)
	assert.Equal(t, &NotificationsListGroupSubscriptions{
		GroupSubscriptions: []NotificationsUserGroupSubscription{{GroupName: "sonar-users", NotificationType: "security-alert-raised"}},
	}, result)
}

func TestNotifications_List_InvalidFilter(t *testing.T) {
	client := newLocalhostClient(t)

	_, _, err := client.Notifications.List(context.Background(), &NotificationsListOptions{Filter: "bogus"})
	require.Error(t, err)
}
