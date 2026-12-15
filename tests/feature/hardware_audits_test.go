package feature_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestHardwareAuditEndpointsRequireBearerAndSuperadmin(t *testing.T) {
	client := tests.New(t)
	getPaths := []string{
		"/api/hardware/1/audits",
		"/api/hardware/1/audits/export",
		"/api/hardware/1/audits/1",
	}
	postPaths := []string{"/api/hardware/1/audits/1/rollback", "/api/hardware/audits/1/restore-record"}
	for _, path := range getPaths {
		client.GetJSON(path).AssertUnauthorized()
	}
	for _, path := range postPaths {
		client.PostJSON(path, map[string]any{}).AssertUnauthorized()
	}
	user, password := createAPITokenUser(t, client)
	token := issueAPIToken(t, client, user, password)
	for _, path := range getPaths {
		client.WithToken(token).GetJSON(path).AssertForbidden()
	}
	for _, path := range postPaths {
		client.WithToken(token).PostJSON(path, map[string]any{}).AssertForbidden()
	}
}

func TestHardwareMutationsWriteAuditRowsAndDeleteKeepsHistory(t *testing.T) {
	client := tests.New(t)
	_, token := superAdminAPIToken(t, client)
	unit := client.Create(factories.Unit)
	person := client.Create(factories.Person.State(factories.PersonInUnit(unit.ID)))
	client.WithToken(token).PostJSON("/api/hardware", map[string]any{"n_code": person.NCode, "pc_name": "audit-created", "cpu": "old"}).AssertCreated()
	hardware := findHardwareForTest(t, client, "audit-created")
	created := findAudit(t, client, hardware.ID, "created")
	if created.Changes == nil || len(created.Changes.V) == 0 {
		t.Fatal("created audit must preserve a restore snapshot")
	}

	client.WithToken(token).PutJSON("/api/hardware/"+strconv.FormatInt(hardware.ID, 10), map[string]any{"cpu": "new"}).AssertOK()
	updated, err := model.Query[models.HardwareAudit]().WhereEq("hardware_id", hardware.ID).WhereEq("action", "updated").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if updated.Changes == nil || len(updated.Changes.V) != 1 || updated.Changes.V[0].Field != "cpu" || updated.Changes.V[0].Old != "old" || updated.Changes.V[0].New != "new" {
		t.Fatalf("unexpected update diff: %#v", updated.Changes)
	}

	client.WithToken(token).Delete("/api/hardware/" + strconv.FormatInt(hardware.ID, 10)).AssertOK()
	client.AssertDatabaseMissing("hardwares", db.Values{"id": hardware.ID})
	client.AssertDatabaseHas("hardware_audits", db.Values{"id": created.ID, "hardware_id": hardware.ID, "action": "created"})
	client.AssertDatabaseHas("hardware_audits", db.Values{"hardware_id": hardware.ID, "action": "deleted"})
}

func TestHardwareAuditFiltersPaginationExportAndNestedOwnership(t *testing.T) {
	client := tests.New(t)
	admin, token := superAdminAPIToken(t, client)
	client.TravelTo(time.Date(2025, time.February, 3, 12, 0, 0, 0, time.UTC))
	unit := client.Create(factories.Unit)
	person := client.Create(factories.Person.State(factories.PersonInUnit(unit.ID)))
	client.WithToken(token).PostJSON("/api/hardware", map[string]any{"n_code": person.NCode, "pc_name": "audit-filtered"}).AssertCreated()
	hardware := findHardwareForTest(t, client, "audit-filtered")
	id := strconv.FormatInt(hardware.ID, 10)
	client.WithToken(token).PutJSON("/api/hardware/"+id, map[string]any{"cpu": "i5"}).AssertOK()
	client.WithToken(token).PutJSON("/api/hardware/"+id, map[string]any{"cpu": "i7"}).AssertOK()

	client.WithToken(token).GetJSON("/api/hardware/"+id+"/audits?action=updated&field=cpu&user_id="+strconv.FormatInt(admin.ID, 10)+"&per_page=1").
		AssertOK().AssertJSONCount("data", 1).AssertJSONPath("meta.total", 2).AssertJSONPath("meta.per_page", 1)
	client.WithToken(token).GetJSON("/api/hardware/"+id+"/audits?action=updated&field=cpu&user_id="+strconv.FormatInt(admin.ID, 10)+"&per_page=1&page=2").
		AssertOK().AssertJSONCount("data", 1).AssertJSONPath("meta.current_page", 2)
	client.WithToken(token).GetJSON("/api/hardware/"+id+"/audits?date_from=2025-02-03&date_to=2025-02-03").
		AssertOK().AssertJSONCount("data", 3).AssertJSONPath("meta.total", 3)
	createdAudit := findAudit(t, client, hardware.ID, "created")
	client.WithToken(token).GetJSON("/api/hardware/"+id+"/audits/"+strconv.FormatInt(createdAudit.ID, 10)).AssertOK().AssertJSONPath("data.id", createdAudit.ID)
	exportTimestamp := client.Now().Format("20060102-150405")
	client.WithToken(token).GetJSON("/api/hardware/"+id+"/audits/export?format=csv").AssertOK().AssertHeader("Content-Disposition", `attachment; filename="hardware-audit-filtered-audits-`+exportTimestamp+`.csv"`).AssertHeader("Content-Type", "text/csv; charset=utf-8")
	client.WithToken(token).GetJSON("/api/hardware/"+id+"/audits/export?format=xlsx").AssertOK().AssertHeader("Content-Disposition", `attachment; filename="hardware-audit-filtered-audits-`+exportTimestamp+`.xlsx"`).AssertHeader("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	client.WithToken(token).GetJSON("/api/hardware/" + id + "/audits/export?format=bad").AssertStatus(422)
	client.WithToken(token).GetJSON("/api/hardware/" + id + "/audits/export?user_id=oops").AssertStatus(422)

	otherPerson := client.Create(factories.Person.State(factories.PersonInUnit(unit.ID)))
	client.WithToken(token).PostJSON("/api/hardware", map[string]any{"n_code": otherPerson.NCode, "pc_name": "audit-other"}).AssertCreated()
	other := findHardwareForTest(t, client, "audit-other")
	otherAudit := findAudit(t, client, other.ID, "created")
	client.WithToken(token).GetJSON("/api/hardware/" + id + "/audits/" + strconv.FormatInt(otherAudit.ID, 10)).AssertNotFound()
}

func TestHardwareAuditRollbackAndRestoreGuards(t *testing.T) {
	client := tests.New(t)
	_, token := superAdminAPIToken(t, client)
	unit := client.Create(factories.Unit)
	person := client.Create(factories.Person.State(factories.PersonInUnit(unit.ID)))
	client.WithToken(token).PostJSON("/api/hardware", map[string]any{"n_code": person.NCode, "pc_name": "audit-restore", "cpu": "i5"}).AssertCreated()
	hardware := findHardwareForTest(t, client, "audit-restore")
	created := findAudit(t, client, hardware.ID, "created")
	client.WithToken(token).PostJSON("/api/hardware/"+strconv.FormatInt(hardware.ID, 10)+"/audits/"+strconv.FormatInt(created.ID, 10)+"/rollback", map[string]any{"field": "pc_name"}).AssertStatus(422)
	client.WithToken(token).PostJSON("/api/hardware/audits/"+strconv.FormatInt(created.ID, 10)+"/restore-record", map[string]any{}).AssertStatus(422)

	client.WithToken(token).PutJSON("/api/hardware/"+strconv.FormatInt(hardware.ID, 10), map[string]any{"cpu": "i7"}).AssertOK()
	updated, err := model.Query[models.HardwareAudit]().WhereEq("hardware_id", hardware.ID).WhereEq("action", "updated").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.WithToken(token).PutJSON("/api/hardware/"+strconv.FormatInt(hardware.ID, 10), map[string]any{"cpu": "i9"}).AssertOK()
	client.WithToken(token).PostJSON("/api/hardware/"+strconv.FormatInt(hardware.ID, 10)+"/audits/"+strconv.FormatInt(updated.ID, 10)+"/rollback", map[string]any{"field": "cpu"}).AssertStatus(422)
	latest, err := model.Query[models.HardwareAudit]().WhereEq("hardware_id", hardware.ID).WhereEq("action", "updated").OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.WithToken(token).PostJSON("/api/hardware/"+strconv.FormatInt(hardware.ID, 10)+"/audits/"+strconv.FormatInt(latest.ID, 10)+"/rollback", map[string]any{"field": "cpu"}).AssertOK()
	client.AssertDatabaseHas("hardwares", db.Values{"id": hardware.ID, "cpu": "i7"})

	client.WithToken(token).Delete("/api/hardware/" + strconv.FormatInt(hardware.ID, 10)).AssertOK()
	client.WithToken(token).PostJSON("/api/hardware/audits/"+strconv.FormatInt(updated.ID, 10)+"/restore-record", map[string]any{}).AssertStatus(422)
	client.WithToken(token).PostJSON("/api/hardware/audits/"+strconv.FormatInt(created.ID, 10)+"/restore-record", map[string]any{}).AssertOK().AssertJSONPath("data.hardware_id", hardware.ID)
	client.AssertDatabaseHas("hardwares", db.Values{"id": hardware.ID, "cpu": "i5"})
	client.WithToken(token).PostJSON("/api/hardware/audits/"+strconv.FormatInt(created.ID, 10)+"/restore-record", map[string]any{}).AssertStatus(422)
}

func TestHardwareAuditRollbackAndRestoreRejectDeletedPerson(t *testing.T) {
	client := tests.New(t)
	_, token := superAdminAPIToken(t, client)
	unit := client.Create(factories.Unit)
	oldPerson := client.Create(factories.Person.State(factories.PersonInUnit(unit.ID)))
	newPerson := client.Create(factories.Person.State(factories.PersonInUnit(unit.ID)))
	client.WithToken(token).PostJSON("/api/hardware", map[string]any{"n_code": oldPerson.NCode, "pc_name": "audit-person-guard"}).AssertCreated()
	hardware := findHardwareForTest(t, client, "audit-person-guard")
	created := findAudit(t, client, hardware.ID, "created")
	client.WithToken(token).PutJSON("/api/hardware/"+strconv.FormatInt(hardware.ID, 10), map[string]any{"n_code": newPerson.NCode}).AssertOK()
	updated := findAudit(t, client, hardware.ID, "updated")
	client.WithToken(token).Delete("/api/persons/" + oldPerson.NCode).AssertOK()
	client.WithToken(token).PostJSON("/api/hardware/"+strconv.FormatInt(hardware.ID, 10)+"/audits/"+strconv.FormatInt(updated.ID, 10)+"/rollback", map[string]any{"field": "n_code"}).AssertStatus(422)
	client.AssertDatabaseHas("hardwares", db.Values{"id": hardware.ID, "n_code": newPerson.NCode})
	client.WithToken(token).Delete("/api/hardware/" + strconv.FormatInt(hardware.ID, 10)).AssertOK()
	client.WithToken(token).PostJSON("/api/hardware/audits/"+strconv.FormatInt(created.ID, 10)+"/restore-record", map[string]any{}).AssertStatus(422)
}

func findAudit(t *testing.T, client interface{ Context() context.Context }, hardwareID int64, action string) models.HardwareAudit {
	t.Helper()
	audit, err := model.Query[models.HardwareAudit]().WhereEq("hardware_id", hardwareID).WhereEq("action", action).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return audit
}
