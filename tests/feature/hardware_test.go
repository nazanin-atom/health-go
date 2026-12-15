package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestHardwareEndpointsRequireBearerToken(t *testing.T) {
	client := tests.New(t)
	payload := map[string]any{"n_code": "0123456789", "pc_name": "pc-a"}
	bulk := map[string]any{"ids": []int64{1}, "mark": true}

	client.GetJSON("/api/hardware").AssertUnauthorized()
	client.GetJSON("/api/hardware/stats").AssertUnauthorized()
	client.GetJSON("/api/hardware/1").AssertUnauthorized()
	client.PostJSON("/api/hardware", payload).AssertUnauthorized()
	client.PutJSON("/api/hardware/1", map[string]any{"pc_name": "pc-b"}).AssertUnauthorized()
	client.PatchJSON("/api/hardware/1", map[string]any{"pc_name": "pc-b"}).AssertUnauthorized()
	client.Delete("/api/hardware/1").AssertUnauthorized()
	client.PostJSON("/api/hardware/bulk-mark", bulk).AssertUnauthorized()
	client.PostJSON("/api/hardware/bulk-delete", map[string]any{"ids": []int64{1}}).AssertUnauthorized()
}

func TestHardwareAPIIsRestrictedToSuperadmins(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	unit := client.Create(factories.Unit)
	person := client.Create(factories.Person.State(factories.PersonInUnit(unit.ID)))
	hardware := createHardwareForTest(t, client, person.NCode, "ordinary-user-pc")
	token := issueAPIToken(t, client, user, password)

	client.WithToken(token).GetJSON("/api/hardware").AssertForbidden()
	client.WithToken(token).GetJSON("/api/hardware/stats").AssertForbidden()
	client.WithToken(token).GetJSON("/api/hardware/" + strconv.FormatInt(hardware.ID, 10)).AssertForbidden()
	client.WithToken(token).PostJSON("/api/hardware", map[string]any{"n_code": person.NCode, "pc_name": "blocked"}).AssertForbidden()
	client.WithToken(token).PutJSON("/api/hardware/"+strconv.FormatInt(hardware.ID, 10), map[string]any{"pc_name": "blocked"}).AssertForbidden()
	client.WithToken(token).Delete("/api/hardware/" + strconv.FormatInt(hardware.ID, 10)).AssertForbidden()
	client.WithToken(token).PostJSON("/api/hardware/bulk-mark", map[string]any{"ids": []int64{hardware.ID}, "mark": true}).AssertForbidden()
	client.WithToken(token).PostJSON("/api/hardware/bulk-delete", map[string]any{"ids": []int64{hardware.ID}}).AssertForbidden()
}

func TestSuperadminCanCreateListShowUpdateAndDeleteHardware(t *testing.T) {
	client := tests.New(t)
	_, token := superAdminAPIToken(t, client)
	unit := client.Create(factories.Unit)
	person := client.Create(factories.Person.State(factories.PersonInUnit(unit.ID)))
	path := "/api/hardware"

	client.WithToken(token).PostJSON(path, map[string]any{
		"n_code":   person.NCode,
		"pc_name":  "api-created-pc",
		"type":     "desktop",
		"os":       "Linux",
		"comments": "pilot record",
	}).AssertCreated().
		AssertJSONPath("success", true).
		AssertJSONPath("data.pc_name", "api-created-pc").
		AssertJSONPath("data.shutdown", true).
		AssertJSONPath("data.person.n_code", person.NCode).
		AssertJSONPath("data.person.unit.id", unit.ID)

	hardware := findHardwareForTest(t, client, "api-created-pc")
	client.WithToken(token).GetJSON(path+"/"+strconv.FormatInt(hardware.ID, 10)).
		AssertOK().AssertJSONPath("data.pc_name", "api-created-pc").
		AssertJSONPath("data.person.f_name", person.FName)

	client.WithToken(token).GetJSON(path+"?search=api-created-pc&person="+person.NCode+"&unit="+url.QueryEscape(unit.Name)+"&per_page=1").
		AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", hardware.ID).
		AssertJSONPath("data.0.person.n_code", person.NCode).
		AssertJSONPath("current_page", 1).
		AssertJSONPath("per_page", 1).
		AssertJSONPath("total", 1)

	client.WithToken(token).PutJSON(path+"/"+strconv.FormatInt(hardware.ID, 10), map[string]any{
		"pc_name":  "renamed-pc",
		"mark":     true,
		"shutdown": false,
		"id":       99999,
	}).AssertOK().
		AssertJSONPath("success", true).
		AssertJSONPath("data.pc_name", "renamed-pc").
		AssertJSONPath("data.mark", true).
		AssertJSONPath("data.shutdown", false)
	client.AssertDatabaseHas("hardwares", db.Values{"id": hardware.ID, "pc_name": "renamed-pc", "mark": true, "shutdown": false})
	client.AssertDatabaseMissing("hardwares", db.Values{"id": 99999})

	client.WithToken(token).PatchJSON(path+"/"+strconv.FormatInt(hardware.ID, 10), map[string]any{"comments": nil}).
		AssertOK().AssertJSONPath("data.comments", nil)
	client.AssertDatabaseHas("hardwares", db.Values{"id": hardware.ID, "comments": nil})

	client.WithToken(token).GetJSON(path+"/stats").AssertOK().
		AssertJSONPath("data.total", 1).
		AssertJSONPath("data.shutdown", 0)

	client.WithToken(token).Delete(path+"/"+strconv.FormatInt(hardware.ID, 10)).
		AssertOK().AssertJSONPath("success", true)
	client.AssertDatabaseMissing("hardwares", db.Values{"id": hardware.ID})
	client.WithToken(token).GetJSON(path + "/" + strconv.FormatInt(hardware.ID, 10)).AssertNotFound()
}

func TestHardwareStoreAndListRejectInvalidInputsAndUnsupportedSematFilter(t *testing.T) {
	client := tests.New(t)
	_, token := superAdminAPIToken(t, client)
	unit := client.Create(factories.Unit)
	person := client.Create(factories.Person.State(factories.PersonInUnit(unit.ID)))

	client.WithToken(token).PostJSON("/api/hardware", map[string]any{"n_code": "not-a-code", "pc_name": "pc"}).AssertStatus(422)
	client.WithToken(token).PostJSON("/api/hardware", map[string]any{"n_code": person.NCode, "pc_name": ""}).AssertStatus(422)
	client.WithToken(token).PostJSON("/api/hardware", map[string]any{"n_code": person.NCode, "pc_name": "pc", "clean_at": "not-a-date"}).AssertStatus(422)
	client.WithToken(token).PostJSON("/api/hardware", map[string]any{"n_code": "9876543210", "pc_name": "orphan"}).AssertStatus(422)
	client.WithToken(token).GetJSON("/api/hardware?per_page=101").AssertStatus(422)
	client.WithToken(token).GetJSON("/api/hardware?shutdown=perhaps").AssertStatus(422)
	client.WithToken(token).GetJSON("/api/hardware?semat=director").AssertStatus(422)
	client.AssertDatabaseCount("hardwares", 0)
}

func TestHardwarePersonDeletionIsRestrictedWhileHardwareExists(t *testing.T) {
	client := tests.New(t)
	_, token := superAdminAPIToken(t, client)
	unit := client.Create(factories.Unit)
	person := client.Create(factories.Person.State(factories.PersonInUnit(unit.ID)))
	createHardwareForTest(t, client, person.NCode, "fk-protected-pc")

	client.WithToken(token).Delete("/api/persons/"+person.NCode).
		AssertStatus(422).
		AssertJSONPath("message", "Cannot delete person while related records exist.")
	client.AssertDatabaseHas("persons", db.Values{"n_code": person.NCode})
	client.AssertDatabaseHas("hardwares", db.Values{"n_code": person.NCode})
}

func TestHardwareBulkOperationsValidateWholeSelectionAndLimit(t *testing.T) {
	client := tests.New(t)
	_, token := superAdminAPIToken(t, client)
	unit := client.Create(factories.Unit)
	person := client.Create(factories.Person.State(factories.PersonInUnit(unit.ID)))
	first := createHardwareForTest(t, client, person.NCode, "bulk-first")
	second := createHardwareForTest(t, client, person.NCode, "bulk-second")
	base := "/api/hardware"

	client.WithToken(token).PostJSON(base+"/bulk-mark", map[string]any{"ids": []int64{first.ID, second.ID}, "mark": true}).
		AssertOK().AssertJSONPath("count", 2)
	client.AssertDatabaseCount("hardware_audits", 2)
	client.AssertDatabaseHas("hardwares", db.Values{"id": first.ID, "mark": true})
	client.AssertDatabaseHas("hardwares", db.Values{"id": second.ID, "mark": true})

	client.WithToken(token).PostJSON(base+"/bulk-mark", map[string]any{"ids": []int64{first.ID, 999999}, "mark": false}).AssertStatus(422)
	client.AssertDatabaseHas("hardwares", db.Values{"id": first.ID, "mark": true})

	client.WithToken(token).PostJSON(base+"/bulk-delete", map[string]any{"ids": []int64{first.ID, 999999}}).AssertStatus(422)
	client.AssertDatabaseHas("hardwares", db.Values{"id": first.ID})
	client.AssertDatabaseHas("hardwares", db.Values{"id": second.ID})

	tooMany := make([]int64, 501)
	for i := range tooMany {
		tooMany[i] = int64(i + 1)
	}
	client.WithToken(token).PostJSON(base+"/bulk-delete", map[string]any{"ids": tooMany}).AssertStatus(422)
	client.WithToken(token).PostJSON(base+"/bulk-mark", map[string]any{"ids": []int64{first.ID, first.ID}, "mark": false}).AssertStatus(422)

	client.WithToken(token).PostJSON(base+"/bulk-delete", map[string]any{"ids": []int64{first.ID, second.ID}}).
		AssertOK().AssertJSONPath("count", 2)
	client.AssertDatabaseCount("hardware_audits", 4)
	client.AssertDatabaseMissing("hardwares", db.Values{"id": first.ID})
	client.AssertDatabaseMissing("hardwares", db.Values{"id": second.ID})
}

func createHardwareForTest(t *testing.T, client interface {
	Context() context.Context
}, nCode, name string) models.Hardware {
	t.Helper()
	hardware := models.Hardware{NCode: nCode, PCName: name, Shutdown: true}
	if err := model.Create(client.Context(), &hardware); err != nil {
		t.Fatal(err)
	}
	return hardware
}

func findHardwareForTest(t *testing.T, client interface {
	Context() context.Context
}, name string) models.Hardware {
	t.Helper()
	hardware, err := model.Query[models.Hardware]().WhereEq("pc_name", name).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return hardware
}

func TestHardwarePaginationDefaultsToTenAndClampsUnsafeSorts(t *testing.T) {
	client := tests.New(t)
	_, token := superAdminAPIToken(t, client)
	unit := client.Create(factories.Unit)
	person := client.Create(factories.Person.State(factories.PersonInUnit(unit.ID)))
	for i := 0; i < 11; i++ {
		createHardwareForTest(t, client, person.NCode, fmt.Sprintf("page-pc-%02d", i))
	}
	client.WithToken(token).GetJSON("/api/hardware?sort_by=does-not-exist&sort_dir=asc").
		AssertOK().AssertJSONCount("data", 10).
		AssertJSONPath("per_page", 10).
		AssertJSONPath("total", 11)
	client.WithToken(token).GetJSON("/api/hardware?page=2&per_page=10").
		AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("current_page", 2)
}
