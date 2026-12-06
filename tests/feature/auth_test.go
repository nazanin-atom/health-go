package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

const validNationalID = "0499370899"
const password = "a-long-test-password"
const superAdminPassword = "SuperAdmin#2026"

func TestSuperAdminCanCreateUsersWhoCanLogIn(t *testing.T) {
	client := tests.New(t)
	superAdmin := client.Create(factories.User.State(factories.SuperAdmin))

	client.ActingAs(&superAdmin).Get("/admin/users").
		AssertOK().
		AssertInertia("Admin/Users/Index")

	client.ActingAs(&superAdmin).Post("/admin/users", url.Values{
		"name":                  {"Mehdi"},
		"national_id":           {"۰۴۹۹۳۷۰۸۹۹"},
		"password":              {password},
		"password_confirmation": {password},
	}).AssertRedirect("/admin/users")

	client.AssertDatabaseHas("users", db.Values{
		"name":           "Mehdi",
		"national_id":    validNationalID,
		"mobile":         nil,
		"is_super_admin": false,
	})
	client.AssertDatabaseCount("users", 2)

	client.Post("/logout", url.Values{}).AssertRedirect("/login")
	client.Post("/login", url.Values{
		"national_id": {validNationalID},
		"password":    {password},
	}).AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard").AssertProp("name", "Mehdi")
	client.Post("/logout", url.Values{}).AssertRedirect("/login")
}

func TestOnlySuperadminsCanManageUsersAndPublicRegistrationIsDisabled(t *testing.T) {
	client := tests.New(t)
	regularUser := client.Create(factories.User)

	client.Get("/admin/users").AssertRedirect("/login")
	client.ActingAs(&regularUser).Get("/admin/users").AssertForbidden()
	client.ActingAs(&regularUser).Post("/admin/users", url.Values{}).AssertForbidden()
	client.Get("/register").AssertNotFound()
	client.Post("/register", registrationValues(validNationalID)).AssertNotFound()
}

func TestSuperadminRejectsInvalidAndDuplicateNationalIDs(t *testing.T) {
	client := tests.New(t)
	superAdmin := client.Create(factories.User.State(factories.SuperAdmin))

	client.ActingAs(&superAdmin).From("/admin/users").Post("/admin/users", url.Values{
		"name":                  {"Mehdi"},
		"national_id":           {"0000000000"},
		"password":              {password},
		"password_confirmation": {password},
	}).AssertRedirectBackWithErrors("national_id")

	client.ActingAs(&superAdmin).From("/admin/users").Post("/admin/users", url.Values{
		"name":                  {"Short Password"},
		"national_id":           {validNationalID},
		"password":              {"short"},
		"password_confirmation": {"short"},
	}).AssertRedirectBackWithErrors("password")

	client.ActingAs(&superAdmin).Post("/admin/users", url.Values{
		"name":                  {"First User"},
		"national_id":           {validNationalID},
		"password":              {password},
		"password_confirmation": {password},
	}).AssertRedirect("/admin/users")

	client.ActingAs(&superAdmin).From("/admin/users").Post("/admin/users", url.Values{
		"name":                  {"Duplicate User"},
		"national_id":           {validNationalID},
		"password":              {password},
		"password_confirmation": {password},
	}).AssertRedirectBackWithErrors("national_id")

	client.AssertDatabaseCount("users", 2)
}

func TestAdminValidatesMobileFormatOnlyAndDoesNotRequireIt(t *testing.T) {
	client := tests.New(t)
	superAdmin := client.Create(factories.User.State(factories.SuperAdmin))

	client.ActingAs(&superAdmin).From("/admin/users").Post("/admin/users", url.Values{
		"name":                  {"Invalid Mobile"},
		"national_id":           {"0013542419"},
		"mobile":                {"٠٩١٢٣٤٥٦٧٨"},
		"password":              {password},
		"password_confirmation": {password},
	}).AssertRedirectBackWithErrors("mobile")

	client.ActingAs(&superAdmin).Post("/admin/users", url.Values{
		"name":                  {"Mobile User"},
		"national_id":           {"0013542419"},
		"mobile":                {"+۹۸ (۹۱۲) ۳۴۵-۶۷۸۹"},
		"password":              {password},
		"password_confirmation": {password},
	}).AssertRedirect("/admin/users")

	client.AssertDatabaseHas("users", db.Values{
		"name":        "Mobile User",
		"national_id": "0013542419",
		"mobile":      "09123456789",
	})
	client.AssertDatabaseCount("users", 2)
}

func TestSuperadminSeederCreatesAnIdempotentAdminWithHashedPassword(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"SUPERADMIN_NAME":        "Seeded Super Admin",
		"SUPERADMIN_NATIONAL_ID": validNationalID,
		"SUPERADMIN_PASSWORD":    superAdminPassword,
	}))

	client.Seed("superadmin")
	client.Seed("superadmin")

	client.AssertDatabaseHas("users", db.Values{
		"name":           "Seeded Super Admin",
		"national_id":    validNationalID,
		"is_super_admin": true,
	})
	client.AssertDatabaseCount("users", 1)

	client.Post("/login", url.Values{
		"national_id": {validNationalID},
		"password":    {superAdminPassword},
	}).AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertOK().AssertProp("canManageUsers", true)
}

func registrationValues(id string) url.Values {
	return url.Values{
		"name":                  {"Mehdi"},
		"national_id":           {id},
		"password":              {password},
		"password_confirmation": {password},
	}
}
