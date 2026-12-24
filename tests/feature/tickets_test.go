package feature_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTicketEndpointsRequireBearerTokenAndTicketAbilities(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/tickets").AssertUnauthorized()
	client.GetJSON("/api/tickets/1").AssertUnauthorized()
	client.PostJSON("/api/tickets", map[string]any{}).AssertUnauthorized()
	client.PutJSON("/api/tickets/1", map[string]any{}).AssertUnauthorized()
	client.Delete("/api/tickets/1").AssertUnauthorized()
	client.PostJSON("/api/tickets/1/assign", map[string]any{}).AssertUnauthorized()
	client.PostJSON("/api/tickets/1/accept", map[string]any{}).AssertUnauthorized()
	client.PostJSON("/api/tickets/1/complete", map[string]any{}).AssertUnauthorized()
}

func TestTicketAbilitiesAreNotIssuedToUsersWithoutMigratedTicketGrants(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	for _, ability := range []string{models.APITokenAbilityTicketsRead, models.APITokenAbilityTicketsWrite} {
		client.PostJSON("/api/tokens", map[string]any{
			"national_id": *user.NationalID,
			"password":    password,
			"abilities":   []string{ability},
		}).AssertForbidden()
	}
	client.AssertDatabaseEmpty("api_tokens")
}

func TestTicketTokenAbilitiesAreSeparatedAndSuperadminCanIssueThem(t *testing.T) {
	client := tests.New(t)
	admin, password := createAPITokenUser(t, client)
	admin.IsSuperAdmin = true
	if err := model.Save(client.Context(), &admin); err != nil {
		t.Fatal(err)
	}
	unit := client.Create(factories.Unit)
	setUnitCanReceiveTickets(t, client, unit.ID, true)
	ticket := createTicketRecord(t, client, unit.ID, admin.ID, "Ability separation")

	readToken := issueAPIToken(t, client, admin, password, models.APITokenAbilityTicketsRead)
	client.WithToken(readToken).GetJSON("/api/tickets").AssertOK()
	client.WithToken(readToken).PutJSON("/api/tickets/"+itoa(ticket.ID), map[string]any{"subject": "blocked"}).AssertForbidden()
	writeToken := issueAPIToken(t, client, admin, password, models.APITokenAbilityTicketsWrite)
	client.WithToken(writeToken).GetJSON("/api/tickets").AssertForbidden()
	client.WithToken(writeToken).PutJSON("/api/tickets/"+itoa(ticket.ID), map[string]any{"subject": "updated"}).AssertOK()
}

func TestTicketCreateValidatesPayloadAndFailClosedUnitEligibility(t *testing.T) {
	client := tests.New(t)
	admin, password := createAPITokenUser(t, client)
	admin.IsSuperAdmin = true
	if err := model.Save(client.Context(), &admin); err != nil {
		t.Fatal(err)
	}
	token := issueAPIToken(t, client, admin, password, models.APITokenAbilityTicketsWrite)
	unit := client.Create(factories.Unit)
	payload := map[string]any{"subject": "Requested ticket", "content": "A detailed request", "priority": "normal", "unit_id": unit.ID, "deadline": "2026-12-31"}
	client.WithToken(token).PostJSON("/api/tickets", payload).AssertUnprocessable().AssertInvalid("unit_id")
	setUnitCanReceiveTickets(t, client, unit.ID, true)
	client.WithToken(token).PostJSON("/api/tickets", map[string]any{"subject": "", "content": "body", "priority": "normal", "unit_id": unit.ID}).AssertUnprocessable().AssertInvalid("subject")
	client.WithToken(token).PostJSON("/api/tickets", map[string]any{"subject": "Valid", "content": "body", "priority": "normal", "unit_id": unit.ID, "deadline": "not-a-date"}).AssertUnprocessable().AssertInvalid("deadline")
	client.WithToken(token).PostJSON("/api/tickets", map[string]any{"subject": "Valid", "content": "body", "priority": "critical", "unit_id": unit.ID}).AssertUnprocessable().AssertInvalid("priority")

	client.WithToken(token).PostJSON("/api/tickets", payload).
		AssertCreated().AssertJSONPath("success", true).
		AssertJSONPath("data.subject", "Requested ticket").
		AssertJSONPath("data.status", models.TicketStatusCreated).
		AssertJSONPath("data.status_name", "جدید").
		AssertJSONPath("data.content", "A detailed request").
		AssertJSONPath("data.unit.id", unit.ID).
		AssertJSONPath("data.deadline", "2026-12-31")
	client.AssertDatabaseCount("tickets", 1)
}

func TestTicketIndexAndShowRespectDirectUnitScopeAndListProjection(t *testing.T) {
	client := tests.New(t)
	user, _ := createAPITokenUser(t, client)
	inside := client.Create(factories.Unit)
	outside := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, inside.ID)
	insideTicket := createTicketRecord(t, client, inside.ID, user.ID, "Visible ticket")
	outsideTicket := createTicketRecord(t, client, outside.ID, user.ID, "Hidden ticket")
	token := issueTicketTestToken(t, client, user, models.APITokenAbilityTicketsRead)

	client.WithToken(token).GetJSON("/api/tickets?priority=normal&assigned_to_me=false").
		AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", insideTicket.ID).
		AssertJSONMissing(map[string]any{"subject": "Hidden ticket"}).
		AssertDontSee("Sensitive body").
		AssertJSONPath("meta.per_page", 20)
	client.WithToken(token).GetJSON("/api/tickets?status=invalid").AssertUnprocessable()
	client.WithToken(token).GetJSON("/api/tickets?priority=critical").AssertUnprocessable()
	client.WithToken(token).GetJSON("/api/tickets?assigned_to_me=maybe").AssertUnprocessable()
	client.WithToken(token).GetJSON("/api/tickets/" + itoa(outsideTicket.ID)).AssertForbidden()
	client.WithToken(token).GetJSON("/api/tickets/999999999").AssertNotFound()
	client.WithToken(token).GetJSON("/api/tickets/"+itoa(insideTicket.ID)).
		AssertOK().AssertJSONPath("data.content", "Sensitive body").
		AssertJSONPath("data.unit.id", inside.ID).
		AssertJSONPath("data.user.id", user.ID)
}

func TestTicketAssigneeScopeAndLifecycleTransitions(t *testing.T) {
	client := tests.New(t)
	actor, _ := createAPITokenUser(t, client)
	assignee := client.Create(factories.User)
	outsider := client.Create(factories.User)
	unit := client.Create(factories.Unit)
	outside := client.Create(factories.Unit)
	assignUserToUnit(t, client, actor.ID, unit.ID)
	assignUserToUnit(t, client, assignee.ID, unit.ID)
	assignUserToUnit(t, client, outsider.ID, outside.ID)
	ticket := createTicketRecord(t, client, unit.ID, actor.ID, "Lifecycle")
	writeToken := issueTicketTestToken(t, client, actor, models.APITokenAbilityTicketsWrite)
	readWriteAssigneeToken := issueTicketTestToken(t, client, assignee, models.APITokenAbilityTicketsWrite)

	client.WithToken(writeToken).PostJSON("/api/tickets/"+itoa(ticket.ID)+"/assign", map[string]any{"assignee_id": outsider.ID}).AssertForbidden()
	client.WithToken(writeToken).PostJSON("/api/tickets/"+itoa(ticket.ID)+"/assign", map[string]any{"assignee_id": assignee.ID}).
		AssertOK().AssertJSONPath("data.status", models.TicketStatusForwarded).
		AssertJSONPath("data.current_assignee_id", assignee.ID)
	client.WithToken(writeToken).PostJSON("/api/tickets/"+itoa(ticket.ID)+"/accept", map[string]any{}).AssertForbidden()
	client.WithToken(readWriteAssigneeToken).PostJSON("/api/tickets/"+itoa(ticket.ID)+"/accept", map[string]any{}).
		AssertOK().AssertJSONPath("data.status", models.TicketStatusAccepted)
	client.AssertDatabaseHas("tickets", db.Values{"id": ticket.ID, "status": models.TicketStatusAccepted, "current_assignee_id": assignee.ID})
	client.WithToken(readWriteAssigneeToken).PostJSON("/api/tickets/"+itoa(ticket.ID)+"/complete", map[string]any{}).
		AssertOK().AssertJSONPath("data.status", models.TicketStatusCompleted)
	client.AssertDatabaseHas("tickets", db.Values{"id": ticket.ID, "status": models.TicketStatusCompleted})
	client.WithToken(writeToken).PutJSON("/api/tickets/"+itoa(ticket.ID), map[string]any{"subject": "closed"}).AssertUnprocessable()
	client.WithToken(writeToken).Delete("/api/tickets/" + itoa(ticket.ID)).AssertUnprocessable()
	client.WithToken(writeToken).PostJSON("/api/tickets/"+itoa(ticket.ID)+"/assign", map[string]any{"assignee_id": actor.ID}).AssertUnprocessable()
}

func TestTicketAssignClearsAcceptedAtAndSkipsRepeatedForwardedWrite(t *testing.T) {
	client := tests.New(t)
	actor, _ := createAPITokenUser(t, client)
	assignee := client.Create(factories.User)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, actor.ID, unit.ID)
	assignUserToUnit(t, client, assignee.ID, unit.ID)
	ticket := createTicketRecord(t, client, unit.ID, actor.ID, "Reassign accepted ticket")
	acceptedAt := time.Date(2026, time.December, 23, 9, 0, 0, 0, time.UTC)
	if _, err := db.Table("tickets").WhereEq("id", ticket.ID).Update(client.Context(), db.Values{
		"status":              models.TicketStatusAccepted,
		"current_assignee_id": assignee.ID,
		"accepted_at":         acceptedAt,
	}); err != nil {
		t.Fatal(err)
	}
	token := issueTicketTestToken(t, client, actor, models.APITokenAbilityTicketsWrite)
	path := "/api/tickets/" + itoa(ticket.ID) + "/assign"

	client.WithToken(token).PostJSON(path, map[string]any{"assignee_id": assignee.ID}).
		AssertOK().AssertJSONPath("data.status", models.TicketStatusForwarded)
	afterReassign, err := model.Query[models.Ticket]().Find(client.Context(), ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterReassign.AcceptedAt != nil {
		t.Fatalf("assign should clear accepted_at, got %v", *afterReassign.AcceptedAt)
	}

	if _, err := db.Table("tickets").WhereEq("id", ticket.ID).Update(client.Context(), db.Values{
		"updated_at": time.Date(2020, time.January, 2, 3, 4, 5, 0, time.UTC),
	}); err != nil {
		t.Fatal(err)
	}
	beforeNoop, err := model.Query[models.Ticket]().Find(client.Context(), ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.WithToken(token).PostJSON(path, map[string]any{"assignee_id": assignee.ID}).
		AssertOK().AssertJSONPath("data.status", models.TicketStatusForwarded)
	afterNoop, err := model.Query[models.Ticket]().Find(client.Context(), ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !afterNoop.UpdatedAt.Equal(beforeNoop.UpdatedAt) {
		t.Fatalf("repeating the same forwarded assignment must not write: updated_at changed from %v to %v", beforeNoop.UpdatedAt, afterNoop.UpdatedAt)
	}
}

func TestTicketAcceptAndCompleteRequireValidPriorStates(t *testing.T) {
	client := tests.New(t)
	assignee, _ := createAPITokenUser(t, client)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, assignee.ID, unit.ID)
	token := issueTicketTestToken(t, client, assignee, models.APITokenAbilityTicketsWrite)
	created := createTicketRecord(t, client, unit.ID, assignee.ID, "Created")
	created.CurrentAssigneeID = &assignee.ID
	if err := model.Save(client.Context(), &created); err != nil {
		t.Fatal(err)
	}
	client.WithToken(token).PostJSON("/api/tickets/"+itoa(created.ID)+"/complete", map[string]any{}).AssertUnprocessable()
	client.WithToken(token).PostJSON("/api/tickets/"+itoa(created.ID)+"/accept", map[string]any{}).AssertOK()
	client.AssertDatabaseHas("tickets", db.Values{"id": created.ID, "status": models.TicketStatusAccepted, "current_assignee_id": assignee.ID})
	client.WithToken(token).PostJSON("/api/tickets/"+itoa(created.ID)+"/accept", map[string]any{}).AssertUnprocessable()
	client.WithToken(token).PostJSON("/api/tickets/"+itoa(created.ID)+"/complete", map[string]any{}).AssertOK()
}

func TestTicketDeleteIsTransactionalAndRejectsRejectedOrArchivedRows(t *testing.T) {
	client := tests.New(t)
	user, _ := createAPITokenUser(t, client)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	token := issueTicketTestToken(t, client, user, models.APITokenAbilityTicketsWrite)
	open := createTicketRecord(t, client, unit.ID, user.ID, "Delete open")
	client.WithToken(token).Delete("/api/tickets/"+itoa(open.ID)).AssertOK().AssertJSONPath("success", true)
	client.AssertDatabaseMissing("tickets", db.Values{"id": open.ID})

	rejected := createTicketRecord(t, client, unit.ID, user.ID, "Rejected")
	rejected.Status = models.TicketStatusRejected
	if err := model.Save(client.Context(), &rejected); err != nil {
		t.Fatal(err)
	}
	archived := createTicketRecord(t, client, unit.ID, user.ID, "Archived")
	now := date.Now(client.Context())
	archived.ArchivedAt = &now
	if err := model.Save(client.Context(), &archived); err != nil {
		t.Fatal(err)
	}
	client.WithToken(token).Delete("/api/tickets/" + itoa(rejected.ID)).AssertUnprocessable()
	client.WithToken(token).Delete("/api/tickets/" + itoa(archived.ID)).AssertUnprocessable()
	client.AssertDatabaseHas("tickets", db.Values{"id": rejected.ID, "status": models.TicketStatusRejected})
	client.AssertDatabaseHas("tickets", db.Values{"id": archived.ID})
}

func TestTicketUpdatePreservesUnsentFieldsAndAllowsExplicitDeadlineClear(t *testing.T) {
	client := tests.New(t)
	user, _ := createAPITokenUser(t, client)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	ticket := createTicketRecord(t, client, unit.ID, user.ID, "Before update")
	deadline, err := date.Parse("2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	ticket.Deadline = &deadline
	if err := model.Save(client.Context(), &ticket); err != nil {
		t.Fatal(err)
	}
	token := issueTicketTestToken(t, client, user, models.APITokenAbilityTicketsWrite)
	client.WithToken(token).PutJSON("/api/tickets/"+itoa(ticket.ID), map[string]any{"subject": "After update"}).
		AssertOK().AssertJSONPath("data.subject", "After update").AssertJSONPath("data.content", "Sensitive body")
	client.WithToken(token).PutJSON("/api/tickets/"+itoa(ticket.ID), map[string]any{"deadline": nil}).
		AssertOK().AssertJSONPath("data.deadline", nil)
}

func createTicketRecord(t *testing.T, client *laraveltest.Client, unitID, userID int64, subject string) models.Ticket {
	t.Helper()
	code := fmt.Sprintf("T-TEST%04d", time.Now().UnixNano()%10000)
	ticket := models.Ticket{
		TicketCode: code, Subject: subject, Content: "Sensitive body", Priority: models.TicketPriorityNormal,
		Status: models.TicketStatusCreated, UnitID: unitID, UserID: &userID,
	}
	if err := model.Create(client.Context(), &ticket); err != nil {
		t.Fatal(err)
	}
	return ticket
}

func setUnitCanReceiveTickets(t *testing.T, client *laraveltest.Client, unitID int64, allowed bool) {
	t.Helper()
	if _, err := db.Table("units").WhereEq("id", unitID).Update(client.Context(), db.Values{"can_receive_tickets": allowed}); err != nil {
		t.Fatal(err)
	}
}

func issueTicketTestToken(t *testing.T, client *laraveltest.Client, user models.User, abilities ...string) string {
	t.Helper()
	raw := "ticket-test-" + strconv.FormatInt(user.ID, 10) + "-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	hash := sha256.Sum256([]byte(raw))
	familyID, err := uuid.NewRandom()
	if err != nil {
		t.Fatal(err)
	}
	token := models.APIToken{UserID: user.ID, TokenHash: hex.EncodeToString(hash[:]), FamilyID: familyID.String(), Abilities: db.NewJSON(abilities), ExpiresAt: date.Now(client.Context()).Add(24 * time.Hour)}
	if err := model.Create(client.Context(), &token); err != nil {
		t.Fatal(err)
	}
	return raw
}
