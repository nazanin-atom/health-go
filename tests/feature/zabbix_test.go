package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	zabbixclient "app/services/zabbix"
	"app/tests"
)

const (
	zabbixEndpoint = "https://zabbix.test/api_jsonrpc.php"
	zabbixToken    = "test-zabbix-token"
)

func TestZabbixReadRequiresBearerTokenAccountGrantAndTrafficAbility(t *testing.T) {
	client := tests.New(t)
	fake := httpclienttest.New(client).PreventStrayRequests()
	user, password := createAPITokenUser(t, client)
	path := "/api/zabbix/traffic"

	client.GetJSON(path).AssertUnauthorized()

	credentials := map[string]any{
		"national_id": *user.NationalID,
		"password":    password,
		"abilities":   []string{models.APITokenAbilityTrafficRead},
	}
	client.PostJSON("/api/tokens", credentials).AssertForbidden()

	grantZabbixPermission(t, client, &user, true)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityTrafficRead)
	grantZabbixPermission(t, client, &user, false)
	client.WithToken(token).GetJSON(path).AssertForbidden()

	grantZabbixPermission(t, client, &user, true)
	withoutTrafficAbility := issueAPIToken(t, client, user, password)
	client.WithToken(withoutTrafficAbility).GetJSON(path).AssertForbidden()
	fake.AssertNothingSent()
}

func TestSuperadminCanGrantAndRevokeZabbixPermission(t *testing.T) {
	client := tests.New(t)
	actor, actorPassword := createAPITokenUser(t, client)
	actorToken := issueAPIToken(t, client, actor, actorPassword)
	target := client.Create(factories.User)
	path := "/api/admin/users/" + strconv.FormatInt(target.ID, 10) + "/zabbix-permission"

	client.GetJSON(path).AssertUnauthorized()
	client.WithToken(actorToken).GetJSON(path).AssertForbidden()
	client.WithToken(actorToken).PutJSON(path, map[string]any{"can_access_zabbix": true}).AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": target.ID, "can_access_zabbix": false})

	admin, adminPassword := createAPITokenUserWithNationalID(t, client, "0013542419")
	admin.IsSuperAdmin = true
	if err := model.Save(client.Context(), &admin); err != nil {
		t.Fatal(err)
	}
	adminToken := issueAPIToken(t, client, admin, adminPassword)
	path = "/api/admin/users/" + strconv.FormatInt(target.ID, 10) + "/zabbix-permission"

	client.WithToken(adminToken).GetJSON(path).
		AssertOK().
		AssertJSONPath("data.user_id", target.ID).
		AssertJSONPath("data.can_access_zabbix", false).
		AssertJSONPath("data.effective_zabbix_access", false)

	client.WithToken(adminToken).PutJSON(path, map[string]any{"can_access_zabbix": true}).
		AssertOK().
		AssertJSONPath("data.can_access_zabbix", true).
		AssertJSONPath("data.effective_zabbix_access", true)
	client.AssertDatabaseHas("users", db.Values{"id": target.ID, "can_access_zabbix": true})

	targetNationalID := "0499370899"
	target.NationalID = &targetNationalID
	target.Password = admin.Password
	target.CanAccessZabbix = true
	if err := model.Save(client.Context(), &target); err != nil {
		t.Fatal(err)
	}
	targetToken := issueAPIToken(t, client, target, adminPassword, models.APITokenAbilityTrafficRead)
	client.WithToken(adminToken).PutJSON(path, map[string]any{"can_access_zabbix": false}).
		AssertOK().
		AssertJSONPath("data.can_access_zabbix", false).
		AssertJSONPath("data.effective_zabbix_access", false)
	client.WithToken(targetToken).GetJSON("/api/zabbix/traffic").AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": target.ID, "can_access_zabbix": false})
}

func TestSuperadminRequiresExplicitZabbixGrant(t *testing.T) {
	client := tests.New(t)
	admin, adminPassword := createAPITokenUserWithNationalID(t, client, "0013542419")
	admin.IsSuperAdmin = true
	if err := model.Save(client.Context(), &admin); err != nil {
		t.Fatal(err)
	}
	adminToken := issueAPIToken(t, client, admin, adminPassword)

	client.PostJSON("/api/tokens", map[string]any{
		"national_id": *admin.NationalID,
		"password":    adminPassword,
		"abilities":   []string{models.APITokenAbilityTrafficRead},
	}).AssertForbidden()

	permissionPath := "/api/admin/users/" + strconv.FormatInt(admin.ID, 10) + "/zabbix-permission"
	client.WithToken(adminToken).PutJSON(permissionPath, map[string]any{"can_access_zabbix": true}).
		AssertOK().
		AssertJSONPath("data.can_access_zabbix", true)
	trafficToken := issueAPIToken(t, client, admin, adminPassword, models.APITokenAbilityTrafficRead)

	client.WithToken(adminToken).PutJSON(permissionPath, map[string]any{"can_access_zabbix": false}).
		AssertOK().
		AssertJSONPath("data.can_access_zabbix", false)
	client.WithToken(trafficToken).GetJSON("/api/zabbix/traffic").AssertForbidden()
}

func TestZabbixTrafficAndMultiLatestPreserveShapesAllowlistAndCache(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantZabbixPermission(t, client, &user, true)
	device := client.Create(factories.ZabbixDevice)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityTrafficRead)
	setZabbixClient(client)

	methodCounts := map[string]int{}
	fake := httpclienttest.New(client).Respond("zabbix.test/api_jsonrpc.php", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
		method, _ := req.Data()["method"].(string)
		methodCounts[method]++
		if !req.HasHeader("Authorization", "Bearer "+zabbixToken) {
			return httpclienttest.Status(401)
		}

		switch method {
		case "history.get":
			return httpclienttest.JSON(map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result": []map[string]string{
					{"clock": "100", "value": "0"},
					{"clock": "110", "value": "1000000"},
					{"clock": "120", "value": "1000000"},
				},
			})
		case "item.get":
			return httpclienttest.JSON(map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result":  []map[string]string{{"itemid": "100001", "lastvalue": "42.5"}},
			})
		default:
			return httpclienttest.JSON(map[string]any{"jsonrpc": "2.0", "id": 1, "error": map[string]any{"code": -1, "message": "unexpected method"}})
		}
	})).PreventStrayRequests()

	trafficQuery := url.Values{
		"out_item_id": {*device.OutItemID},
		"in_item_id":  {*device.InItemID},
		"duration":    {"60"},
	}
	trafficPath := "/api/zabbix/traffic?" + trafficQuery.Encode()
	client.WithToken(token).GetJSON(trafficPath).
		AssertOK().
		AssertJSONCount("out", 2).
		AssertJSONPath("out.0.x", int64(110000)).
		AssertJSONPath("out.0.y", 0.1).
		AssertJSONPath("out.1.y", 0.0).
		AssertJSONPath("in.0.x", int64(110000))
	client.WithToken(token).GetJSON(trafficPath).AssertOK()

	multiPath := "/api/zabbix/multi-latest?" + url.Values{"item_ids[]": {*device.InItemID, *device.OutItemID}}.Encode()
	response := client.WithToken(token).GetJSON(multiPath).AssertOK()
	latest := response.JSON[map[string]*float64]()
	if latest[*device.OutItemID] == nil || *latest[*device.OutItemID] != 42.5 {
		t.Fatalf("expected requested item to have latest value 42.5, got %#v", latest[*device.OutItemID])
	}
	if value, ok := latest[*device.InItemID]; !ok || value != nil {
		t.Fatalf("expected missing item to be present with a null value, got %#v", latest[*device.InItemID])
	}
	reorderedMultiPath := "/api/zabbix/multi-latest?" + url.Values{"item_ids[]": {*device.OutItemID, *device.InItemID}}.Encode()
	client.WithToken(token).GetJSON(reorderedMultiPath).AssertOK()

	invalidTraffic := "/api/zabbix/traffic?" + url.Values{
		"out_item_id": {"not-numeric"},
		"in_item_id":  {*device.InItemID},
		"duration":    {"60"},
	}.Encode()
	client.WithToken(token).GetJSON(invalidTraffic).AssertUnprocessable()
	invalidDuration := "/api/zabbix/traffic?" + url.Values{
		"out_item_id": {*device.OutItemID},
		"in_item_id":  {*device.InItemID},
		"duration":    {"59"},
	}.Encode()
	client.WithToken(token).GetJSON(invalidDuration).AssertUnprocessable()
	unregisteredMulti := "/api/zabbix/multi-latest?" + url.Values{"item_ids[]": {*device.OutItemID, "999999"}}.Encode()
	client.WithToken(token).GetJSON(unregisteredMulti).AssertUnprocessable()
	tooManyIDs := make([]string, 101)
	for i := range tooManyIDs {
		tooManyIDs[i] = *device.OutItemID
	}
	tooManyMulti := "/api/zabbix/multi-latest?" + url.Values{"item_ids[]": tooManyIDs}.Encode()
	client.WithToken(token).GetJSON(tooManyMulti).AssertUnprocessable()

	inactive := client.Create(factories.ZabbixDevice)
	inactiveOut, inactiveIn := "777001", "777002"
	inactive.OutItemID = &inactiveOut
	inactive.InItemID = &inactiveIn
	inactive.IsActive = false
	if err := model.Save(client.Context(), &inactive); err != nil {
		t.Fatal(err)
	}
	inactiveTraffic := "/api/zabbix/traffic?" + url.Values{
		"out_item_id": {inactiveOut},
		"in_item_id":  {inactiveIn},
		"duration":    {"60"},
	}.Encode()
	client.WithToken(token).GetJSON(inactiveTraffic).AssertUnprocessable()

	fake.AssertSentCount(3)
	if methodCounts["history.get"] != 2 || methodCounts["item.get"] != 1 {
		t.Fatalf("expected two uncached history calls and one cached latest call, got %#v", methodCounts)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasHeader("Authorization", "Bearer "+zabbixToken) && req.Data()["method"] == "history.get"
	})
}

func TestZabbixUpstreamFailuresReturn503AndAreNotCached(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	grantZabbixPermission(t, client, &user, true)
	device := client.Create(factories.ZabbixDevice)
	token := issueAPIToken(t, client, user, password, models.APITokenAbilityTrafficRead)
	setZabbixClient(client)

	fake := httpclienttest.New(client).Respond("zabbix.test/api_jsonrpc.php", httpclienttest.JSON(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"error":   map[string]any{"code": -32602, "message": "request failed"},
	})).PreventStrayRequests()

	trafficPath := "/api/zabbix/traffic?" + url.Values{
		"out_item_id": {*device.OutItemID},
		"in_item_id":  {*device.InItemID},
		"duration":    {"60"},
	}.Encode()
	for i := 0; i < 2; i++ {
		client.WithToken(token).GetJSON(trafficPath).
			AssertStatus(503).
			AssertJSONPath("error", "Service temporarily unavailable")
	}

	multiPath := "/api/zabbix/multi-latest?" + url.Values{"item_ids[]": {*device.OutItemID}}.Encode()
	for i := 0; i < 2; i++ {
		client.WithToken(token).GetJSON(multiPath).
			AssertStatus(503).
			AssertJSONPath("error", "Service temporarily unavailable")
	}
	fake.AssertSentCount(4)
}

func TestZabbixDeviceSeederIncludesAllLegacyAllowlistRowsIdempotently(t *testing.T) {
	client := tests.New(t)
	client.Seed("zabbix-devices")
	client.Seed("zabbix-devices")

	client.AssertDatabaseCount("zabbix_devices", 39)
	client.AssertDatabaseHas("zabbix_devices", db.Values{
		"type":             models.ZabbixDeviceTypeNetwork,
		"name":             "فیبر اصلی",
		"out_item_id":      "73638",
		"in_item_id":       "73494",
		"initial_duration": 7200,
		"sort_order":       0,
		"is_active":        true,
	})
	client.AssertDatabaseHas("zabbix_devices", db.Values{
		"type":              models.ZabbixDeviceTypeWireless,
		"name":              "اعلایی",
		"signal_item_id":    "75297",
		"frequency_item_id": "71725",
		"response_item_id":  "70996",
		"initial_duration":  3600,
		"min":               -85.0,
		"max":               -45.0,
		"sort_order":        0,
		"is_active":         true,
	})
}

func grantZabbixPermission(t *testing.T, client *laraveltest.Client, user *models.User, enabled bool) {
	t.Helper()
	user.CanAccessZabbix = enabled
	if err := model.Save(client.Context(), user); err != nil {
		t.Fatal(err)
	}
}

func setZabbixClient(client *laraveltest.Client) {
	services.From(client.Context()).Zabbix = zabbixclient.NewClient(zabbixEndpoint, zabbixToken)
}
