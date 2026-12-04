package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

const validNationalID = "0499370899"
const password = "a-long-test-password"

func TestUsersCanRegisterLoginAndLogoutWithNationalID(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Mehdi"},
		"national_id":           {"۰۴۹۹۳۷۰۸۹۹"},
		"password":              {password},
		"password_confirmation": {password},
	}).AssertRedirect("/dashboard")

	client.AssertDatabaseHas("users", db.Values{
		"name":        "Mehdi",
		"national_id": validNationalID,
	})
	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard").AssertProp("name", "Mehdi")

	client.Post("/logout", url.Values{}).AssertRedirect("/login")
	client.Get("/dashboard").AssertRedirect("/login")

	client.Post("/login", url.Values{
		"national_id": {"٠٤٩٩٣٧٠٨٩٩"},
		"password":    {password},
	}).AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard").AssertProp("name", "Mehdi")
}

func TestRegistrationRejectsInvalidAndDuplicateNationalIDs(t *testing.T) {
	client := tests.New(t)

	client.From("/register").Post("/register", url.Values{
		"name":                  {"Mehdi"},
		"national_id":           {"0000000000"},
		"password":              {password},
		"password_confirmation": {password},
	}).AssertRedirectBackWithErrors("national_id")
	client.Get("/dashboard").AssertRedirect("/login")

	client.Post("/register", registrationValues("۰۴۹۹۳۷۰۸۹۹")).AssertRedirect("/dashboard")
	client.Post("/logout", url.Values{}).AssertRedirect("/login")

	client.From("/register").Post("/register", registrationValues(validNationalID)).
		AssertRedirectBackWithErrors("national_id")
	client.AssertDatabaseCount("users", 1)
}

func TestGuestsAndIncorrectCredentialsCannotAccessDashboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")

	client.Post("/register", registrationValues(validNationalID)).AssertRedirect("/dashboard")
	client.Post("/logout", url.Values{}).AssertRedirect("/login")

	client.From("/login").Post("/login", url.Values{
		"national_id": {validNationalID},
		"password":    {"wrong-password"},
	}).AssertRedirectBackWithErrors("national_id")
	client.Get("/dashboard").AssertRedirect("/login")
}

func registrationValues(id string) url.Values {
	return url.Values{
		"name":                  {"Mehdi"},
		"national_id":           {id},
		"password":              {password},
		"password_confirmation": {password},
	}
}
