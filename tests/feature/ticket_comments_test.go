package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTicketCommentRoutesRequireAbilitiesAndDirectTicketScope(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/tickets/1/comments").AssertUnauthorized()

	user, _ := createAPITokenUser(t, client)
	inside := client.Create(factories.Unit)
	outside := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, inside.ID)
	insideTicket := createTicketRecord(t, client, inside.ID, user.ID, "Comments in scope")
	outsideTicket := createTicketRecord(t, client, outside.ID, user.ID, "Comments outside scope")
	comment := createTicketComment(t, client, insideTicket.ID, user.ID, nil, "Visible comment")
	foreignComment := createTicketComment(t, client, outsideTicket.ID, user.ID, nil, "Hidden comment")

	readToken := issueTicketTestToken(t, client, user, models.APITokenAbilityTicketsRead)
	client.WithToken(readToken).GetJSON("/api/tickets/"+itoa(insideTicket.ID)+"/comments").AssertOK().AssertJSONCount("data", 1)
	client.WithToken(readToken).GetJSON("/api/tickets/" + itoa(outsideTicket.ID) + "/comments").AssertForbidden()
	client.WithToken(readToken).GetJSON(fmt.Sprintf("/api/tickets/%d/comments/%d", insideTicket.ID, foreignComment.ID)).AssertForbidden()
	client.WithToken(readToken).PostJSON("/api/tickets/"+itoa(insideTicket.ID)+"/comments", map[string]any{"body": "No write ability"}).AssertForbidden()
	client.WithToken(readToken).GetJSON(fmt.Sprintf("/api/tickets/%d/comments/%d", insideTicket.ID, comment.ID)).AssertOK()

	writeToken := issueTicketTestToken(t, client, user, models.APITokenAbilityTicketsWrite)
	client.WithToken(writeToken).GetJSON("/api/tickets/" + itoa(insideTicket.ID) + "/comments").AssertForbidden()
	client.WithToken(writeToken).PostJSON("/api/tickets/"+itoa(insideTicket.ID)+"/comments", map[string]any{"body": "Created with write ability"}).AssertCreated()
}

func TestTicketCommentCreateValidatesPlainTextAndEnforcesThreadLimits(t *testing.T) {
	client := tests.New(t)
	user, _ := createAPITokenUser(t, client)
	unit := client.Create(factories.Unit)
	foreignUnit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	ticket := createTicketRecord(t, client, unit.ID, user.ID, "Comment contract")
	foreignTicket := createTicketRecord(t, client, foreignUnit.ID, user.ID, "Foreign parent")
	token := issueTicketTestToken(t, client, user, models.APITokenAbilityTicketsRead, models.APITokenAbilityTicketsWrite)
	path := "/api/tickets/" + itoa(ticket.ID) + "/comments"

	rawBody := `<script>alert("raw & untrusted")</script>`
	created := client.WithToken(token).PostJSON(path, map[string]any{"body": rawBody}).AssertCreated().
		AssertJSONPath("success", true).
		AssertJSONPath("data.body", rawBody).
		AssertJSONMissingPath("data.body_html")
	rootID := int64(created.JSON[struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}]().Data.ID)

	client.WithToken(token).PostJSON(path, map[string]any{"body": ""}).AssertUnprocessable().AssertInvalid("body")
	client.WithToken(token).PostJSON(path, map[string]any{"body": strings.Repeat("x", 10001)}).AssertUnprocessable().AssertInvalid("body")
	foreignParent := createTicketComment(t, client, foreignTicket.ID, user.ID, nil, "Parent in another ticket")
	client.WithToken(token).PostJSON(path, map[string]any{"body": "cross-ticket", "parent_id": foreignParent.ID}).AssertUnprocessable().AssertInvalid("parent_id")

	for i := 0; i < 12; i++ {
		client.WithToken(token).PostJSON(path, map[string]any{
			"body":      fmt.Sprintf("reply-%02d", i),
			"parent_id": rootID,
		}).AssertCreated()
	}
	threaded := client.WithToken(token).GetJSON(path+"?threaded=1&per_page=1").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONCount("data.0.children", 10).
		AssertJSONPath("meta.per_page", 1).
		AssertJSONPath("meta.total", 1)
	_ = threaded
	client.WithToken(token).GetJSON(path + "?per_page=101").AssertUnprocessable().AssertInvalid("per_page")

	secondRoot := client.WithToken(token).PostJSON(path, map[string]any{"body": "second root"}).AssertCreated()
	_ = secondRoot
	client.WithToken(token).GetJSON(path+"?per_page=1").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("meta.total", 2)

	parentID := rootID
	for depth := 0; depth < 3; depth++ {
		response := client.WithToken(token).PostJSON(path, map[string]any{"body": fmt.Sprintf("depth-%d", depth+1), "parent_id": parentID}).AssertCreated()
		parentID = response.JSON[struct {
			Data struct {
				ID int64 `json:"id"`
			} `json:"data"`
		}]().Data.ID
	}
	client.WithToken(token).PostJSON(path, map[string]any{"body": "too deep", "parent_id": parentID}).AssertUnprocessable().AssertInvalid("parent_id")
}

func TestTicketCommentEditWindowAndDeleteSoftDeletesEntireSubtree(t *testing.T) {
	client := tests.New(t)
	author, _ := createAPITokenUser(t, client)
	other := client.Create(factories.User)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, author.ID, unit.ID)
	assignUserToUnit(t, client, other.ID, unit.ID)
	ticket := createTicketRecord(t, client, unit.ID, author.ID, "Comment permissions")
	authorWrite := issueTicketTestToken(t, client, author, models.APITokenAbilityTicketsRead, models.APITokenAbilityTicketsWrite)
	otherWrite := issueTicketTestToken(t, client, other, models.APITokenAbilityTicketsWrite)

	editable := createTicketComment(t, client, ticket.ID, author.ID, nil, "Before edit")
	client.WithToken(authorWrite).PatchJSON(fmt.Sprintf("/api/tickets/%d/comments/%d", ticket.ID, editable.ID), map[string]any{"body": "Edited <b>as text</b>"}).
		AssertOK().AssertJSONPath("data.body", "Edited <b>as text</b>").AssertJSONMissingPath("data.body_html")
	client.WithToken(otherWrite).PutJSON(fmt.Sprintf("/api/tickets/%d/comments/%d", ticket.ID, editable.ID), map[string]any{"body": "Not the author"}).AssertForbidden()

	oldComment := createTicketComment(t, client, ticket.ID, author.ID, nil, "Outside edit window")
	oldTimestamp := time.Now().Add(-16 * time.Minute)
	if _, err := db.Table("ticket_comments").WhereEq("id", oldComment.ID).Update(client.Context(), db.Values{"created_at": oldTimestamp, "updated_at": oldTimestamp}); err != nil {
		t.Fatal(err)
	}
	client.WithToken(authorWrite).PutJSON(fmt.Sprintf("/api/tickets/%d/comments/%d", ticket.ID, oldComment.ID), map[string]any{"body": "Too late"}).AssertForbidden()

	root := createTicketComment(t, client, ticket.ID, author.ID, nil, "Delete tree root")
	child := createTicketComment(t, client, ticket.ID, author.ID, &root.ID, "Delete tree child")
	grandchild := createTicketComment(t, client, ticket.ID, author.ID, &child.ID, "Delete tree grandchild")
	if err := model.Create(client.Context(), &models.TicketCommentReaction{CommentID: child.ID, UserID: other.ID, Reaction: "heart"}); err != nil {
		t.Fatal(err)
	}
	client.WithToken(authorWrite).Delete(fmt.Sprintf("/api/tickets/%d/comments/%d", ticket.ID, root.ID)).AssertOK().AssertJSONPath("success", true)
	for _, id := range []int64{root.ID, child.ID, grandchild.ID} {
		deleted, err := model.Query[models.TicketComment]().WhereEq("id", id).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if deleted.DeletedAt == nil {
			t.Fatalf("expected comment %d to be soft-deleted", id)
		}
	}
	client.AssertDatabaseCount("ticket_comment_reactions", 1)
	client.WithToken(authorWrite).GetJSON(fmt.Sprintf("/api/tickets/%d/comments/%d", ticket.ID, root.ID)).AssertNotFound()
	client.WithToken(authorWrite).GetJSON("/api/tickets/" + itoa(ticket.ID) + "/comments").AssertOK().AssertJSONMissing(map[string]any{"body": "Delete tree root"})
}

func TestTicketCommentReactionsAreGroupedUniqueAndIdempotentlyRemoved(t *testing.T) {
	client := tests.New(t)
	author, _ := createAPITokenUser(t, client)
	reactor := client.Create(factories.User)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, author.ID, unit.ID)
	assignUserToUnit(t, client, reactor.ID, unit.ID)
	ticket := createTicketRecord(t, client, unit.ID, author.ID, "Comment reactions")
	comment := createTicketComment(t, client, ticket.ID, author.ID, nil, "React to this")
	readToken := issueTicketTestToken(t, client, reactor, models.APITokenAbilityTicketsRead)
	writeToken := issueTicketTestToken(t, client, reactor, models.APITokenAbilityTicketsWrite)
	base := fmt.Sprintf("/api/tickets/%d/comments/%d", ticket.ID, comment.ID)

	client.WithToken(writeToken).PostJSON(base+"/react", map[string]any{"reaction": "heart"}).AssertOK().AssertJSONPath("success", true)
	client.WithToken(writeToken).PostJSON(base+"/react", map[string]any{"reaction": "heart"}).AssertOK().AssertJSONPath("success", true)
	client.WithToken(writeToken).PostJSON(base+"/react", map[string]any{"reaction": "+1"}).AssertOK()
	client.AssertDatabaseCount("ticket_comment_reactions", 2)
	client.WithToken(writeToken).PostJSON(base+"/react", map[string]any{"reaction": "smile"}).AssertUnprocessable().AssertInvalid("reaction")

	client.WithToken(readToken).GetJSON(base+"/reactions").AssertOK().
		AssertJSONPath("data.heart.count", 1).
		AssertJSONPath("data.heart.users.0.id", reactor.ID).
		AssertJSONPath("data.+1.count", 1)
	client.WithToken(writeToken).DeleteJSON(base+"/react", map[string]any{"reaction": "heart"}).AssertOK().AssertJSONPath("success", true)
	client.WithToken(writeToken).DeleteJSON(base+"/react", map[string]any{"reaction": "heart"}).AssertOK().AssertJSONPath("success", true)
	client.AssertDatabaseCount("ticket_comment_reactions", 1)
}

func createTicketComment(t *testing.T, client *laraveltest.Client, ticketID, userID int64, parentID *int64, body string) models.TicketComment {
	t.Helper()
	comment := models.TicketComment{TicketID: ticketID, UserID: userID, ParentID: parentID, Body: body}
	if err := model.Create(client.Context(), &comment); err != nil {
		t.Fatal(err)
	}
	return comment
}
