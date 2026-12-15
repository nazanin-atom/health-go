package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestNotificationRoutesRequireBearerAndSeparatedAbilities(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/notifications").AssertUnauthorized()
	client.GetJSON("/api/notifications/unread-count").AssertUnauthorized()
	client.PostJSON("/api/notifications/invalid/read", map[string]any{}).AssertUnauthorized()
	client.PostJSON("/api/notifications/read-all", map[string]any{}).AssertUnauthorized()

	user, password := createAPITokenUser(t, client)
	withoutAbilities := issueAPIToken(t, client, user, password)
	client.WithToken(withoutAbilities).GetJSON("/api/notifications").AssertForbidden()

	readToken := issueAPIToken(t, client, user, password, models.APITokenAbilityNotificationsRead)
	client.WithToken(readToken).GetJSON("/api/notifications").AssertOK().AssertJSONCount("data", 0)
	client.WithToken(readToken).GetJSON("/api/notifications/unread-count").AssertOK()
	client.WithToken(readToken).PostJSON("/api/notifications/read-all", map[string]any{}).AssertForbidden()

	writeToken := issueAPIToken(t, client, user, password, models.APITokenAbilityNotificationsWrite)
	client.WithToken(writeToken).GetJSON("/api/notifications").AssertForbidden()
	client.WithToken(writeToken).PostJSON("/api/notifications/read-all", map[string]any{}).
		AssertOK().AssertJSONPath("success", true)
}

func TestNotificationRoutesShareLegacyUserThrottle(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityNotificationsRead)

	for i := 0; i < 60; i++ {
		client.WithToken(token).GetJSON("/api/notifications").AssertOK()
	}
	client.WithToken(token).GetJSON("/api/notifications/unread-count").AssertStatus(429)
}

func TestNotificationReadsAreScopedToSignedInUser(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	otherUser, _ := createAPITokenUserWithNationalID(t, client, "0499370899")
	readToken := issueAPIToken(t, client, user, password, models.APITokenAbilityNotificationsRead)
	writeToken := issueAPIToken(t, client, user, password, models.APITokenAbilityNotificationsWrite)

	older := client.Create(factories.Notification.For("user", user))
	newer := client.Create(factories.Notification.For("user", user))
	alreadyRead := client.Create(factories.Notification.For("user", user).State(factories.ReadNotification))
	foreign := client.Create(factories.Notification.For("user", otherUser))

	createdAt := time.Now().UTC()
	if _, err := db.Table("notifications").WhereEq("id", older.ID).Update(client.Context(), db.Values{"created_at": createdAt.Add(-2 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("notifications").WhereEq("id", alreadyRead.ID).Update(client.Context(), db.Values{"created_at": createdAt.Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	payload := db.NewJSON[any](map[string]any{"ticket_code": "T-123"})
	if _, err := db.Table("notifications").WhereEq("id", newer.ID).Update(client.Context(), db.Values{"data": payload, "created_at": createdAt}); err != nil {
		t.Fatal(err)
	}

	client.WithToken(readToken).GetJSON("/api/notifications").
		AssertOK().AssertJSONCount("data", 3).
		AssertJSONPath("data.0.id", newer.ID.String()).
		AssertJSONPath("data.0.data.ticket_code", "T-123").
		AssertJSONPath("meta.per_page", 20).
		AssertJSONPath("meta.total", 3)
	client.WithToken(readToken).GetJSON("/api/notifications/unread-count").
		AssertOK().AssertJSONPath("count", 2)

	client.WithToken(writeToken).PostJSON("/api/notifications/"+foreign.ID.String()+"/read", map[string]any{}).AssertNotFound()
	client.AssertDatabaseHas("notifications", db.Values{"id": foreign.ID, "is_read": false})
	client.WithToken(writeToken).PostJSON("/api/notifications/not-a-uuid/read", map[string]any{}).AssertNotFound()

	client.WithToken(writeToken).PostJSON("/api/notifications/"+older.ID.String()+"/read", map[string]any{}).
		AssertOK().AssertJSONPath("success", true)
	client.AssertDatabaseHas("notifications", db.Values{"id": older.ID, "is_read": true})
	marked, err := model.Query[models.Notification]().WhereEq("id", older.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if marked.ReadAt == nil {
		t.Fatal("expected mark-as-read to set read_at")
	}
	client.AssertDatabaseHas("notifications", db.Values{"id": alreadyRead.ID, "is_read": true})
}

func TestMarkAllNotificationsReadOnlyUpdatesSignedInUsersRows(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	otherUser, _ := createAPITokenUserWithNationalID(t, client, "0499370899")
	writeToken := issueAPIToken(t, client, user, password, models.APITokenAbilityNotificationsWrite)

	first := client.Create(factories.Notification.For("user", user))
	second := client.Create(factories.Notification.For("user", user))
	foreign := client.Create(factories.Notification.For("user", otherUser))

	client.WithToken(writeToken).PostJSON("/api/notifications/read-all", map[string]any{}).
		AssertOK().AssertJSONPath("success", true)
	client.AssertDatabaseHas("notifications", db.Values{"id": first.ID, "is_read": true})
	client.AssertDatabaseHas("notifications", db.Values{"id": second.ID, "is_read": true})
	client.AssertDatabaseHas("notifications", db.Values{"id": foreign.ID, "is_read": false})

	unread, err := db.Table("notifications").WhereEq("user_id", user.ID).WhereEq("is_read", false).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if unread != 0 {
		t.Fatalf("expected no unread notifications for the signed-in user, got %d", unread)
	}
}

func TestNotificationListUsesTwentyItemResourcePagination(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityNotificationsRead)
	client.CreateMany(21, factories.Notification.For("user", user))

	response := client.WithToken(token).GetJSON("/api/notifications").
		AssertOK().AssertJSONCount("data", 20).
		AssertJSONPath("meta.current_page", 1).
		AssertJSONPath("meta.from", 1).
		AssertJSONPath("meta.to", 20).
		AssertJSONPath("meta.last_page", 2).
		AssertJSONPath("meta.per_page", 20).
		AssertJSONPath("meta.total", 21)
	page := response.JSON[struct {
		Links struct {
			Next *string `json:"next"`
		} `json:"links"`
	}]()
	if page.Links.Next == nil || *page.Links.Next == "" {
		t.Fatal("expected the legacy collection response to include a next-page link")
	}

	secondPage := client.WithToken(token).GetJSON("/api/notifications?page=2").
		AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("meta.current_page", 2).
		AssertJSONPath("meta.from", 21).
		AssertJSONPath("meta.to", 21).
		AssertJSONPath("meta.last_page", 2).
		AssertJSONPath("meta.total", 21)
	links := secondPage.JSON[struct {
		Links struct {
			Prev *string `json:"prev"`
			Next *string `json:"next"`
		} `json:"links"`
	}]().Links
	if links.Prev == nil || *links.Prev == "" {
		t.Fatal("expected page two to include a previous-page link")
	}
	if links.Next != nil {
		t.Fatalf("expected page two to have no next link, got %q", *links.Next)
	}
}
