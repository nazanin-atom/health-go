package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPersonsEndpointsRequireBearerToken(t *testing.T) {
	client := tests.New(t)
	payload := map[string]any{"n_code": "0123456789", "f_name": "Mehdi", "l_name": "Asgari", "u_id": 1}

	client.GetJSON("/api/persons").AssertUnauthorized()
	client.GetJSON("/api/persons/0123456789").AssertUnauthorized()
	client.PostJSON("/api/persons", payload).AssertUnauthorized()
	client.PutJSON("/api/persons/0123456789", map[string]string{"f_name": "Updated"}).AssertUnauthorized()
	client.Delete("/api/persons/0123456789").AssertUnauthorized()
}

func TestPersonsAPIIsRestrictedToSuperadmins(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	unit := client.Create(factories.Unit)
	person := client.Create(factories.Person.State(factories.PersonInUnit(unit.ID)))
	token := issueAPIToken(t, client, user, password)
	path := "/api/persons/" + person.NCode

	client.WithToken(token).GetJSON("/api/persons").AssertForbidden()
	client.WithToken(token).GetJSON(path).AssertForbidden()
	client.WithToken(token).PostJSON("/api/persons", map[string]any{
		"n_code": "1234567890", "f_name": "A", "l_name": "B", "u_id": unit.ID,
	}).AssertForbidden()
	client.WithToken(token).PutJSON(path, map[string]string{"f_name": "Updated"}).AssertForbidden()
	client.WithToken(token).Delete(path).AssertForbidden()
}

func TestSuperadminCanCreateListShowUpdateAndDeletePersonsByNationalCode(t *testing.T) {
	client := tests.New(t)
	_, token := superAdminAPIToken(t, client)
	unit := client.Create(factories.Unit)
	path := "/api/persons/0123456789"
	phone := "+33 free text"

	client.WithToken(token).PostJSON("/api/persons", map[string]any{
		"n_code": "0123456789",
		"f_name": "Mehdi",
		"l_name": "Asgari",
		"u_id":   unit.ID,
		"phone":  phone,
	}).AssertCreated().
		AssertJSONPath("success", true).
		AssertJSONPath("data.n_code", "0123456789").
		AssertJSONPath("data.u_id", unit.ID).
		AssertJSONPath("data.phone", phone)

	client.WithToken(token).GetJSON(path).
		AssertOK().
		AssertJSONPath("data.n_code", "0123456789").
		AssertJSONPath("data.f_name", "Mehdi")

	client.WithToken(token).GetJSON("/api/persons?search=0123456789&unit_id="+strconv.FormatInt(unit.ID, 10)+"&per_page=1").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.n_code", "0123456789").
		AssertJSONPath("meta.current_page", 1).
		AssertJSONPath("meta.per_page", 1).
		AssertJSONPath("meta.total", 1)

	person, err := model.Query[models.Person]().WhereEq("n_code", "0123456789").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.WithToken(token).GetJSON("/api/persons/" + strconv.FormatInt(person.ID, 10)).AssertNotFound()

	client.WithToken(token).PutJSON(path, map[string]any{"f_name": "Updated", "phone": nil}).
		AssertOK().
		AssertJSONPath("success", true).
		AssertJSONPath("data.f_name", "Updated").
		AssertJSONPath("data.phone", nil)

	client.WithToken(token).PutJSON(path, map[string]string{"n_code": "9876543210"}).AssertStatus(422)
	client.AssertDatabaseHas("persons", db.Values{"n_code": "0123456789", "f_name": "Updated"})
	client.AssertDatabaseMissing("persons", db.Values{"n_code": "9876543210"})

	client.WithToken(token).Delete(path).AssertOK().AssertJSONPath("success", true)
	client.AssertDatabaseMissing("persons", db.Values{"n_code": "0123456789"})
	client.WithToken(token).GetJSON(path).AssertNotFound()
}

func TestPersonsStoreValidatesNationalCodeNamesPhoneAndUnit(t *testing.T) {
	client := tests.New(t)
	_, token := superAdminAPIToken(t, client)

	client.WithToken(token).PostJSON("/api/persons", map[string]any{
		"n_code": "123",
		"f_name": "",
		"l_name": "Last",
		"u_id":   999999,
		"phone":  "123456789012345678901",
	}).AssertStatus(422)
	client.AssertDatabaseEmpty("persons")

	unit := client.Create(factories.Unit)
	client.WithToken(token).PostJSON("/api/persons", map[string]any{
		"n_code": "ABCDEFGHIJ",
		"f_name": "Legacy",
		"l_name": "Format",
		"u_id":   unit.ID,
	}).AssertCreated().AssertJSONPath("data.n_code", "ABCDEFGHIJ")

	client.WithToken(token).GetJSON("/api/persons?per_page=101").AssertStatus(422)
	client.WithToken(token).GetJSON("/api/persons?unit_id=abc").AssertStatus(422)
	client.WithToken(token).GetJSON("/api/persons?semat_id=1").AssertStatus(422)
}

func TestPersonCannotBeDeletedWhileAnAccountUsesItsNationalID(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	user.IsSuperAdmin = true
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	unit := client.Create(factories.Unit)
	person := models.Person{
		NCode: *user.NationalID,
		FName: "Linked",
		LName: "Account",
		UID:   unit.ID,
	}
	if err := model.Create(client.Context(), &person); err != nil {
		t.Fatal(err)
	}
	token := issueAPIToken(t, client, user, password)

	client.WithToken(token).Delete("/api/persons/"+person.NCode).
		AssertStatus(422).
		AssertJSONPath("message", "Cannot delete person: a user account is linked to this n_code.")
	client.AssertDatabaseHas("persons", db.Values{"n_code": person.NCode})
}

func superAdminAPIToken(t *testing.T, client *laraveltest.Client) (models.User, string) {
	t.Helper()

	user, password := createAPITokenUser(t, client)
	user.IsSuperAdmin = true
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	return user, issueAPIToken(t, client, user, password)
}
