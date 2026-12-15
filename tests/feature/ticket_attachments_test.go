package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/storage"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTicketAttachmentDownloadRequiresBearerAndReadAbility(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	client.GetJSON("/api/tickets/1/attachments/1").AssertUnauthorized()

	user := client.Create(factories.User)
	unit := client.Create(factories.Unit)
	ticket := createTicketRecord(t, client, unit.ID, user.ID, "Attachment authorization")
	attachment := createTestAttachment(t, client, ticket, user, "attachments/report.pdf", "report.pdf")
	token := issueTicketTestToken(t, client, user, "units:read")

	client.WithToken(token).
		GetJSON(ticketAttachmentURL(ticket, attachment)).
		AssertForbidden()
}

func TestTicketAttachmentDownloadUsesTicketScopeAndNestedOwnership(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	unit := client.Create(factories.Unit)
	outsideUnit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	ticket := createTicketRecord(t, client, unit.ID, user.ID, "Scoped attachment")
	otherTicket := createTicketRecord(t, client, unit.ID, user.ID, "Other ticket")
	foreignAttachment := createTestAttachment(t, client, otherTicket, user, "attachments/other.pdf", "other.pdf")
	token := issueTicketTestToken(t, client, user, models.APITokenAbilityTicketsRead)

	client.WithToken(token).
		GetJSON(ticketAttachmentURL(ticket, foreignAttachment)).
		AssertNotFound()

	outsideTicket := createTicketRecord(t, client, outsideUnit.ID, user.ID, "Out-of-scope attachment")
	outsideAttachment := createTestAttachment(t, client, outsideTicket, user, "attachments/outside.pdf", "outside.pdf")
	client.WithToken(token).
		GetJSON(ticketAttachmentURL(outsideTicket, outsideAttachment)).
		AssertForbidden()
}

func TestTicketAttachmentDownloadServesPrivateFilesWithSafeHeaders(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	ticket := createTicketRecord(t, client, unit.ID, user.ID, "Download attachment")
	filePath := "attachments/report.pdf"
	const contents = "%PDF-1.4\nprivate attachment bytes"
	if err := storage.Use("local").Put(client.Context(), filePath, []byte(contents)); err != nil {
		t.Fatal(err)
	}
	attachment := createTestAttachment(t, client, ticket, user, filePath, "report.pdf")
	token := issueTicketTestToken(t, client, user, models.APITokenAbilityTicketsRead)

	response := client.WithToken(token).GetJSON(ticketAttachmentURL(ticket, attachment))
	response.AssertOK().AssertSee("private attachment bytes")
	if got := response.Header.Get("Content-Disposition"); !strings.Contains(got, "inline") || !strings.Contains(got, "report.pdf") {
		t.Errorf("Content-Disposition = %q, want inline report.pdf", got)
	}
	if got := response.Header.Get("Cache-Control"); got != "private, no-store, max-age=0" {
		t.Errorf("Cache-Control = %q", got)
	}
	response.AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeader("X-Frame-Options", "DENY")
}

func TestTicketAttachmentDownloadForcesUnknownTypesToDownload(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	ticket := createTicketRecord(t, client, unit.ID, user.ID, "Archive attachment")
	filePath := "attachments/archive.zip"
	if err := storage.Use("local").Put(client.Context(), filePath, []byte("zip bytes")); err != nil {
		t.Fatal(err)
	}
	attachment := createTestAttachment(t, client, ticket, user, filePath, "archive.zip")
	token := issueTicketTestToken(t, client, user, models.APITokenAbilityTicketsRead)

	response := client.WithToken(token).GetJSON(ticketAttachmentURL(ticket, attachment))
	response.AssertOK().AssertSee("zip bytes")
	if got := response.Header.Get("Content-Disposition"); !strings.Contains(got, "attachment") || !strings.Contains(got, "archive.zip") {
		t.Errorf("Content-Disposition = %q, want attachment archive.zip", got)
	}
}

func TestTicketAttachmentDownloadRejectsTraversalAndMissingFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	unit := client.Create(factories.Unit)
	assignUserToUnit(t, client, user.ID, unit.ID)
	ticket := createTicketRecord(t, client, unit.ID, user.ID, "Unsafe attachment")
	token := issueTicketTestToken(t, client, user, models.APITokenAbilityTicketsRead)

	traversal := createTestAttachment(t, client, ticket, user, "attachments/../secret.pdf", "secret.pdf")
	client.WithToken(token).GetJSON(ticketAttachmentURL(ticket, traversal)).AssertNotFound()

	missing := createTestAttachment(t, client, ticket, user, "attachments/missing.pdf", "missing.pdf")
	response := client.WithToken(token).GetJSON(ticketAttachmentURL(ticket, missing))
	if response.Status != http.StatusNotFound {
		t.Errorf("missing file status = %d, want %d", response.Status, http.StatusNotFound)
	}
}

func createTestAttachment(t *testing.T, client *laraveltest.Client, ticket models.Ticket, user models.User, filePath, fileName string) models.Attachment {
	t.Helper()
	return client.Create(factories.Attachment, func(attachment *models.Attachment) {
		attachment.TicketID = ticket.ID
		attachment.UserID = user.ID
		attachment.FilePath = filePath
		attachment.FileName = fileName
		attachment.FileSize = 12
	})
}

func ticketAttachmentURL(ticket models.Ticket, attachment models.Attachment) string {
	return fmt.Sprintf("/api/tickets/%d/attachments/%d", ticket.ID, attachment.ID)
}

func TestTicketAttachmentFilePathIsNotSerialized(t *testing.T) {
	attachment := models.Attachment{FilePath: "attachments/private.pdf"}
	body, err := json.Marshal(attachment)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "attachments/private.pdf") || strings.Contains(string(body), "file_path") {
		t.Fatalf("attachment path was serialized: %s", body)
	}
}
