package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestHRAPIRequiresTheHRAbilityAndSuperadminAccount(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/hr/stats").AssertUnauthorized()

	user, password := createAPITokenUser(t, client)
	token := issueAPIToken(t, client, user, password)
	client.WithToken(token).GetJSON("/api/hr/stats").AssertForbidden()
	client.PostJSON("/api/tokens", map[string]any{
		"national_id": *user.NationalID,
		"password":    password,
		"abilities":   []string{models.APITokenAbilityHRRead},
	}).AssertForbidden()

	user.IsSuperAdmin = true
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	response := client.PostJSON("/api/tokens", map[string]any{
		"national_id": *user.NationalID,
		"password":    password,
		"abilities":   []string{models.APITokenAbilityHRRead},
	}).AssertCreated()
	hrToken := response.JSON[struct {
		AccessToken string `json:"access_token"`
	}]().AccessToken

	client.WithToken(hrToken).GetJSON("/api/hr/stats").AssertOK().
		AssertJSONPath("meta.partial", true).
		AssertJSONPath("data.total_personnel", 0)
}

func TestHROrgChartAndSubtreeReturnCountsWithoutDuplicatingNodes(t *testing.T) {
	client := tests.New(t)
	_, token := createHRAdmin(t, client)
	root := client.Create(factories.Unit)
	child := client.Create(factories.Unit)
	grandchild := client.Create(factories.Unit)
	if _, err := db.Table("units").WhereEq("id", child.ID).Update(client.Context(), db.Values{"parent_id": root.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("units").WhereEq("id", grandchild.ID).Update(client.Context(), db.Values{"parent_id": child.ID}); err != nil {
		t.Fatal(err)
	}
	client.Create(factories.Person.State(factories.PersonInUnit(root.ID)))
	client.Create(factories.Person.State(factories.PersonInUnit(child.ID)))

	response := client.WithToken(token).GetJSON("/api/hr/org-chart").AssertOK()
	response.AssertJSONPath("data.0.id", root.ID).
		AssertJSONPath("data.0.personnel_count", 1).
		AssertJSONPath("data.0.children.0.id", child.ID).
		AssertJSONPath("data.0.children.0.personnel_count", 1).
		AssertJSONPath("data.0.children.0.children.0.id", grandchild.ID)

	subtree := client.WithToken(token).GetJSON("/api/hr/org-chart/subtree/" + itoa(root.ID)).AssertOK()
	subtree.AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", child.ID).
		AssertJSONPath("data.0.children.0.id", grandchild.ID)
	client.WithToken(token).GetJSON("/api/hr/org-chart/expandable?initial_limit=1").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("meta.initial_limit", 1)
	client.WithToken(token).GetJSON("/api/hr/org-chart/expandable?initial_limit=101").AssertUnprocessable().
		AssertInvalid("initial_limit")
}

func TestHRPersonnelListsAndDetailsOnlyExposeSchemaSupportedSummary(t *testing.T) {
	client := tests.New(t)
	_, token := createHRAdmin(t, client)
	unit := client.Create(factories.Unit)
	person := client.Create(factories.Person.State(factories.PersonInUnit(unit.ID)))
	phone := "5551234567"
	birthDate := time.Date(1990, time.January, 2, 0, 0, 0, 0, time.UTC)
	if _, err := db.Table("persons").WhereEq("id", person.ID).Update(client.Context(), db.Values{
		"status":     "inactive",
		"phone":      phone,
		"birth_date": birthDate,
	}); err != nil {
		t.Fatal(err)
	}

	list := client.WithToken(token).GetJSON("/api/hr/personnel?unit_id=" + itoa(unit.ID) + "&status=inactive").AssertOK()
	list.AssertJSONCount("data", 1).
		AssertJSONPath("data.0.n_code", person.NCode).
		AssertJSONPath("data.0.status", "inactive").
		AssertJSONPath("data.0.unit.id", unit.ID).
		AssertJSONMissingPath("data.0.phone").
		AssertJSONMissingPath("data.0.birth_date")

	client.WithToken(token).GetJSON("/api/hr/personnel?status=unknown").AssertUnprocessable().AssertInvalid("status")
	client.WithToken(token).GetJSON("/api/hr/personnel?semat_id=1").AssertUnprocessable().AssertInvalid("semat_id")
	client.WithToken(token).GetJSON("/api/hr/personnel/"+person.NCode).AssertOK().
		AssertJSONPath("data.status", "inactive").
		AssertJSONPath("data.unit.name", unit.Name).
		AssertJSONMissingPath("data.phone")
	client.WithToken(token).GetJSON("/api/hr/personnel/0000000000").AssertForbidden()
}

func TestHRVacanciesAndPartialStatsReportOnlyRepresentableDimensions(t *testing.T) {
	client := tests.New(t)
	_, token := createHRAdmin(t, client)
	staffed := client.Create(factories.Unit)
	vacant := client.Create(factories.Unit)
	client.Create(factories.Person.State(factories.PersonInUnit(staffed.ID)))

	vacancies := client.WithToken(token).GetJSON("/api/hr/vacancies").AssertOK()
	vacancies.AssertJSONPath("meta.total", 1).
		AssertJSONPath("data.0.id", vacant.ID)

	stats := client.WithToken(token).GetJSON("/api/hr/stats").AssertOK()
	stats.AssertJSONPath("data.total_personnel", 1).
		AssertJSONPath("data.by_unit."+staffed.Name, 1).
		AssertJSONPath("meta.partial", true)
	if got := stats.JSON[struct {
		Meta struct {
			UnavailableDimensions []string `json:"unavailable_dimensions"`
		} `json:"meta"`
	}]().Meta.UnavailableDimensions; len(got) != 4 {
		t.Fatalf("unavailable dimensions = %v, want the four lookup-backed fields", got)
	}
	client.WithToken(token).GetJSON("/api/hr/analytics/staffing-ratio").AssertNotFound()
}

func TestHRMonthlyTrendsUseCreatedAtStocksAndZeroFilledBuckets(t *testing.T) {
	client := tests.New(t)
	_, token := createHRAdmin(t, client)
	client.TravelTo(time.Date(2026, time.December, 16, 12, 0, 0, 0, time.UTC))
	staffed := client.Create(factories.Unit)
	client.Create(factories.Unit)
	baseline := client.Create(factories.Person.State(factories.PersonInUnit(staffed.ID)))
	firstMonth := client.Create(factories.Person.State(factories.PersonInUnit(staffed.ID)))
	if _, err := db.Table("persons").WhereEq("id", baseline.ID).Update(client.Context(), db.Values{
		"created_at": time.Date(2026, time.September, 10, 12, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("persons").WhereEq("id", firstMonth.ID).Update(client.Context(), db.Values{
		"created_at": time.Date(2026, time.October, 10, 12, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatal(err)
	}

	headcount := client.WithToken(token).GetJSON("/api/hr/analytics/headcount-trend?months=3").AssertOK().
		JSON[struct {
		Data []struct {
			Month string `json:"month"`
			Count int64  `json:"count"`
		} `json:"data"`
	}]()
	if len(headcount.Data) != 3 || headcount.Data[0].Month != "2026-10" || headcount.Data[0].Count != 2 || headcount.Data[1].Count != 2 || headcount.Data[2].Count != 2 {
		t.Fatalf("headcount trend = %#v, want October-December [2,2,2]", headcount.Data)
	}

	vacancies := client.WithToken(token).GetJSON("/api/hr/analytics/vacancy-trend?months=3").AssertOK().
		JSON[struct {
		Data []struct {
			Month string `json:"month"`
			Count int64  `json:"count"`
		} `json:"data"`
	}]()
	if len(vacancies.Data) != 3 || vacancies.Data[0].Count != 1 || vacancies.Data[1].Count != 1 || vacancies.Data[2].Count != 1 {
		t.Fatalf("vacancy trend = %#v, want three months with one vacant unit", vacancies.Data)
	}
	client.WithToken(token).GetJSON("/api/hr/analytics/headcount-trend?months=25").AssertUnprocessable().AssertInvalid("months")
	client.WithToken(token).GetJSON("/api/hr/analytics/headcount-trend?months=abc").AssertOK().AssertJSONCount("data", 12)
}

func createHRAdmin(t *testing.T, client *laraveltest.Client) (models.User, string) {
	t.Helper()
	user, password := createAPITokenUser(t, client)
	user.IsSuperAdmin = true
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	response := client.PostJSON("/api/tokens", map[string]any{
		"national_id": *user.NationalID,
		"password":    password,
		"abilities":   []string{models.APITokenAbilityHRRead},
	}).AssertCreated()
	token := response.JSON[struct {
		AccessToken string `json:"access_token"`
	}]().AccessToken
	return user, token
}
