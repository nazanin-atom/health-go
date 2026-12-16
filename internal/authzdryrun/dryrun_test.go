package authzdryrun

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestNormalizeNationalID(t *testing.T) {
	want := "1234567891"
	for _, input := range []string{
		want,
		" 123-456-7891 ",
		"۱۲۳۴۵۶۷۸۹۱",
		"١٢٣٤٥٦٧٨٩١",
		"１２３４５６７８９１",
	} {
		got, ok := NormalizeNationalID(input)
		if !ok || got != want {
			t.Fatalf("NormalizeNationalID(%q) = %q, %v; want %q, true", input, got, ok, want)
		}
	}
	for _, input := range []string{"1234567890", "1111111111", "123/4567891", "１２３４５６７８９０x"} {
		if got, ok := NormalizeNationalID(input); ok {
			t.Errorf("NormalizeNationalID(%q) accepted as %q", input, got)
		}
	}
}

func TestMatchReviewStatusesAndPrivacy(t *testing.T) {
	legacy := baseSnapshot()
	target := baseSnapshot()
	legacy.Accounts = []Account{
		account("1234567891"),
		account("2345678917"),
		account("234-567-8917"),
		account("3456789122"),
		inactiveAccount("4567891236"),
		account("5678912348"),
		account("9123456787"),
		account("1029384754"),
		account("not-a-valid-id"),
	}
	target.Accounts = []Account{
		account("۱۲۳۴۵۶۷۸۹۱"),
		account("2345678917"),
		account("4567891236"),
		account("5678912348"),
		account("8912345672"),
		account("9123456787"),
		account("9123456787"),
		account("1029384754"),
	}
	for i := range target.Accounts {
		target.Accounts[i].IsActive = boolPtr(true)
	}
	target.Accounts[3].TokenInventoryComplete = boolPtr(false)
	target.Accounts[3].Grants = map[string]string{"can_access_zabbix": StateUnknown}
	legacy.Accounts[5].Tokens[0].ScenarioID = "different"
	legacy.Accounts[7].IsActive = nil

	report := Compare(legacy, target)
	byStatus := make(map[string]int)
	for _, item := range report.Accounts {
		byStatus[item.MatchStatus]++
	}
	for status, want := range map[string]int{
		"matched": 2, "duplicate": 2, "missing-target": 1, "missing-legacy": 1,
		"inactive": 1, "active-status-unknown": 1, "invalid-national-id": 1,
	} {
		if byStatus[status] != want {
			t.Errorf("status %q count = %d, want %d", status, byStatus[status], want)
		}
	}
	var uncertain *AccountReport
	for i := range report.Accounts {
		if report.Accounts[i].MatchStatus == "matched" && len(report.Accounts[i].Operations) > 0 {
			if report.Accounts[i].TargetActiveStatus == "active" && report.Accounts[i].LegacyRecords == 1 && report.Accounts[i].TargetRecords == 1 {
				for _, op := range report.Accounts[i].Operations {
					if hasReason(op.ReasonCodes, "target-token-inventory-incomplete") {
						uncertain = &report.Accounts[i]
					}
				}
			}
		}
	}
	if uncertain == nil {
		t.Fatal("did not find the unique active account report")
	}
	for _, op := range uncertain.Operations {
		if op.Comparison != DifferenceReview {
			t.Errorf("operation %s comparison = %s; want review for incomplete token or grant data", op.Operation, op.Comparison)
		}
	}
	for _, item := range report.Accounts {
		if item.MatchStatus == "duplicate" && item.TargetRecords > 1 && item.TargetActiveStatus != "active" {
			t.Errorf("duplicate target activity status = %s, want active", item.TargetActiveStatus)
		}
		if item.MatchStatus == "active-status-unknown" && (item.LegacyActiveStatus != "unknown" || item.TargetActiveStatus != "active") {
			t.Errorf("unknown activity states = legacy %s / target %s", item.LegacyActiveStatus, item.TargetActiveStatus)
		}
	}

	var output bytes.Buffer
	if err := EncodeReport(&output, report); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), "national_id") {
		t.Fatal("report contains a national_id field")
	}
	for _, raw := range []string{"1234567891", "2345678917", "3456789122", "4567891236", "5678912348", "9123456787", "1029384754", "not-a-valid-id", "۱۲۳۴۵۶۷۸۹۱"} {
		if strings.Contains(output.String(), raw) {
			t.Fatalf("report contains raw national ID %q", raw)
		}
	}
	first, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	second, err := json.Marshal(Compare(legacy, target))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("identical snapshots did not produce byte-identical reports")
	}
}

func TestIndependentGISHRAndZabbixGates(t *testing.T) {
	legacy := baseSnapshot()
	target := baseSnapshot()
	legacyAccount := account("1234567891")
	targetAccount := account("1234567891")
	legacyAccount.Permissions = []string{"map", "manage_hardware", "view_assigned_tickets", "view_hr_dashboard", "kargozini"}
	legacyAccount.Grants = map[string]string{"pii_access": StateGranted}
	legacyAccount.Tokens[0].Abilities = []string{"gis:read", "hr:read", "traffic:read"}
	targetAccount.Permissions = []string{"map", "bw", "admin"}
	targetAccount.Grants = map[string]string{
		"gis_access":            StateGranted,
		"manage_hardware":       StateGranted,
		"view_assigned_tickets": StateGranted,
		"view_hr_dashboard":     StateGranted,
		"pii_access":            StateGranted,
		"can_access_zabbix":     StateDenied,
	}
	targetAccount.Tokens[0].Abilities = []string{"gis:read", "hr:read", "traffic:read"}
	legacy.Accounts = []Account{legacyAccount}
	target.Accounts = []Account{targetAccount}

	report := Compare(legacy, target)
	item := report.Accounts[0]
	for _, name := range []string{
		"gis.units.read", "gis.stats.read", "gis.clusters.read", "gis.diseases.read",
		"gis.disease_stats.read", "gis.disease_map.read", "gis.hardware.read", "gis.tickets.read",
		"hr.dashboard.read", "hr.pii.read",
	} {
		if got := findOperation(t, item, name).Comparison; got != DifferenceEqual {
			t.Errorf("%s comparison = %s, want equal", name, got)
		}
	}
	zabbix := findOperation(t, item, "zabbix.traffic.read")
	if zabbix.LegacyAccess != StateGranted || zabbix.TargetAccess != StateDenied || zabbix.Comparison != DifferenceLost {
		t.Fatalf("Zabbix result = legacy %s, target %s, comparison %s; want granted/denied/access_lost", zabbix.LegacyAccess, zabbix.TargetAccess, zabbix.Comparison)
	}

	// Legacy map/bw permissions on the target do not create the explicit Zabbix account grant.
	targetAccount.Grants["can_access_zabbix"] = StateUnknown
	target.Accounts = []Account{targetAccount}
	zabbix = findOperation(t, Compare(legacy, target).Accounts[0], "zabbix.traffic.read")
	if zabbix.TargetAccess != StateUnknown || zabbix.Comparison != DifferenceReview {
		t.Fatalf("unknown target Zabbix grant was inferred from map/bw: %+v", zabbix)
	}
}

func TestBWPermissionOpensLegacyGISAndZabbixGates(t *testing.T) {
	legacy := baseSnapshot()
	target := baseSnapshot()
	legacyAccount := account("1234567891")
	targetAccount := account("1234567891")
	legacyAccount.Permissions = []string{"bw"}
	legacyAccount.Tokens[0].Abilities = []string{"gis:read", "traffic:read"}
	targetAccount.Grants = map[string]string{"gis_access": StateGranted, "can_access_zabbix": StateGranted}
	targetAccount.Tokens[0].Abilities = []string{"gis:read", "traffic:read"}
	legacy.Accounts = []Account{legacyAccount}
	target.Accounts = []Account{targetAccount}

	result := Compare(legacy, target).Accounts[0]
	for _, name := range []string{"gis.units.read", "zabbix.traffic.read"} {
		if got := findOperation(t, result, name).LegacyAccess; got != StateGranted {
			t.Errorf("bw-only account legacy access for %s = %s, want granted", name, got)
		}
	}
}

func TestEveryGateMustPassAndAdminRoleDoesNotGrantAccess(t *testing.T) {
	legacy := baseSnapshot()
	target := baseSnapshot()
	legacyAccount := account("1234567891")
	targetAccount := account("1234567891")
	legacyAccount.LegacyRoles = []string{"admin", "kargozini"}
	legacyAccount.Permissions = []string{}
	legacyAccount.PermissionsComplete = boolPtr(true)
	legacyAccount.Tokens[0].Abilities = []string{"gis:read", "traffic:read", "hr:read"}
	targetAccount.LegacyRoles = []string{"admin"}
	targetAccount.Grants = map[string]string{
		"gis_access":            StateGranted,
		"view_hr_dashboard":     StateGranted,
		"can_access_zabbix":     StateGranted,
		"manage_hardware":       StateGranted,
		"view_assigned_tickets": StateGranted,
		"pii_access":            StateGranted,
	}
	targetAccount.Tokens[0].Abilities = []string{"gis:read", "traffic:read", "hr:read"}
	legacy.Accounts = []Account{legacyAccount}
	target.Accounts = []Account{targetAccount}

	report := Compare(legacy, target).Accounts[0]
	for _, name := range []string{"gis.units.read", "hr.dashboard.read", "hr.pii.read", "zabbix.traffic.read"} {
		if got := findOperation(t, report, name).LegacyAccess; got != StateDenied {
			t.Errorf("legacy role admin granted %s: access=%s", name, got)
		}
	}
}

func TestTokenAbilityAndUnitScopeRemainIndependent(t *testing.T) {
	legacy := baseSnapshot()
	target := baseSnapshot()
	legacyAccount := account("1234567891")
	targetAccount := account("1234567891")
	legacyAccount.Permissions = []string{"map", "view_hr_dashboard", "kargozini"}
	legacyAccount.Grants = map[string]string{"pii_access": StateGranted}
	legacyAccount.Tokens[0].Abilities = []string{"gis:read", "hr:read", "traffic:read"}
	targetAccount.Grants = map[string]string{
		"gis_access": StateGranted, "view_hr_dashboard": StateGranted, "pii_access": StateGranted,
		"can_access_zabbix": StateGranted,
	}
	targetAccount.Tokens[0].Abilities = []string{"traffic:read"}
	targetAccount.DirectUnitIDs = []string{}
	legacy.Accounts = []Account{legacyAccount}
	target.Accounts = []Account{targetAccount}

	report := Compare(legacy, target).Accounts[0]
	gis := findOperation(t, report, "gis.units.read")
	if gis.TargetLayers.TokenAbility != StateDenied || gis.TargetLayers.AccountGrant != StateGranted || gis.TargetAccess != StateDenied {
		t.Fatalf("GIS layers were collapsed: %+v", gis)
	}
	if got := findOperation(t, report, "hr.dashboard.read").TargetAccess; got != StateDenied {
		t.Errorf("missing hr:read token ability did not deny HR: %s", got)
	}
	if got := findOperation(t, report, "zabbix.traffic.read").TargetAccess; got != StateGranted {
		t.Errorf("non-unit Zabbix access should use its token and live grant, got %s", got)
	}
	if len(report.UnitScope.TargetUnitKeys) != 0 || report.UnitScope.Status != DifferenceScope {
		t.Errorf("empty target membership scope result = %+v", report.UnitScope)
	}
	if gis.TargetLayers.UnitScope != StateDenied {
		t.Errorf("empty target unit scope layer = %s, want denied", gis.TargetLayers.UnitScope)
	}
}

func TestUnitScopeIncludesActiveDescendantsOnly(t *testing.T) {
	snapshot := baseSnapshot()
	snapshot.Accounts = []Account{account("1234567891")}
	snapshot.Accounts[0].DirectUnitIDs = []string{"u-root"}
	tree := newUnitTree(snapshot)
	keys, known, reasons := tree.scope(snapshot.Accounts[0])
	if !known {
		t.Fatalf("scope unexpectedly unknown: %v", reasons)
	}
	want := []string{"child", "root"}
	if !equalStrings(keys, want) {
		t.Fatalf("effective scope = %v; want %v", keys, want)
	}
}

func TestIncompleteScopeRequiresReviewWithoutUnitDifferences(t *testing.T) {
	legacy := baseSnapshot()
	target := baseSnapshot()
	legacyAccount := account("1234567891")
	targetAccount := account("1234567891")
	legacyAccount.Permissions = []string{"map"}
	legacyAccount.Tokens[0].Abilities = []string{"gis:read"}
	targetAccount.Grants = map[string]string{"gis_access": StateGranted}
	targetAccount.Tokens[0].Abilities = []string{"gis:read"}
	targetAccount.UnitMembershipsComplete = boolPtr(false)
	targetAccount.DirectUnitIDs = []string{"u-child"}
	legacy.Accounts = []Account{legacyAccount}
	target.Accounts = []Account{targetAccount}

	report := Compare(legacy, target).Accounts[0]
	if report.UnitScope.Status != DifferenceReview {
		t.Fatalf("unit scope status = %s, want review", report.UnitScope.Status)
	}
	if len(report.UnitScope.AddedUnitKeys) != 0 || len(report.UnitScope.LostUnitKeys) != 0 {
		t.Fatalf("unknown scope fabricated unit differences: %+v", report.UnitScope)
	}
	if got := findOperation(t, report, "gis.units.read"); got.Comparison != DifferenceReview || len(got.AddedUnitKeys) != 0 || len(got.LostUnitKeys) != 0 {
		t.Fatalf("GIS unit operation did not fail closed without differences: %+v", got)
	}
}

func TestIncompleteTokenInventoryAndUnknownGrantRequireReview(t *testing.T) {
	legacy := baseSnapshot()
	target := baseSnapshot()
	legacyAccount := account("1234567891")
	targetAccount := account("1234567891")
	legacyAccount.Permissions = []string{"map", "view_hr_dashboard", "kargozini"}
	legacyAccount.Grants = map[string]string{"pii_access": StateGranted}
	legacyAccount.Tokens[0].Abilities = []string{"gis:read", "hr:read", "traffic:read"}
	targetAccount.Grants = map[string]string{
		"gis_access": StateGranted, "view_hr_dashboard": StateUnknown, "pii_access": StateGranted,
		"can_access_zabbix": StateGranted,
	}
	targetAccount.TokenInventoryComplete = boolPtr(false)
	legacy.Accounts = []Account{legacyAccount}
	target.Accounts = []Account{targetAccount}

	for _, op := range Compare(legacy, target).Accounts[0].Operations {
		if op.Comparison != DifferenceReview {
			t.Errorf("%s comparison = %s, want review", op.Operation, op.Comparison)
		}
		if op.TargetLayers.TokenAbility != StateUnknown {
			t.Errorf("%s token ability = %s, want unknown", op.Operation, op.TargetLayers.TokenAbility)
		}
	}
}

func TestUnmatchedCompleteTokenScenariosRequireReview(t *testing.T) {
	legacy := baseSnapshot()
	target := baseSnapshot()
	legacyAccount := account("1234567891")
	targetAccount := account("1234567891")
	legacyAccount.Permissions = []string{"map"}
	legacyAccount.Tokens[0].Abilities = []string{"gis:read"}
	targetAccount.Grants = map[string]string{"gis_access": StateGranted}
	targetAccount.Tokens[0].ScenarioID = "different-synthetic-token"
	targetAccount.Tokens[0].Abilities = []string{"gis:read"}
	legacy.Accounts = []Account{legacyAccount}
	target.Accounts = []Account{targetAccount}

	result := findOperation(t, Compare(legacy, target).Accounts[0], "gis.units.read")
	if result.LegacyLayers.TokenAbility != StateUnknown || result.TargetLayers.TokenAbility != StateUnknown || result.Comparison != DifferenceReview {
		t.Fatalf("unmatched token scenarios were treated as comparable: %+v", result)
	}
	if !hasReason(result.ReasonCodes, "token-scenario-set-mismatch") {
		t.Errorf("unmatched token scenario reason missing: %v", result.ReasonCodes)
	}
}

func TestDecodeSnapshotRejectsUnknownFieldsAndInvalidGrantStates(t *testing.T) {
	for _, input := range []string{
		`{"schema_version":1,"unexpected":true}`,
		`{"schema_version":1,"accounts":[{"grants":{"can_access_zabbix":"allow"}}]}`,
	} {
		if _, err := DecodeSnapshot(strings.NewReader(input)); err == nil {
			t.Errorf("DecodeSnapshot accepted invalid input: %s", input)
		}
	}
}

func TestSnapshotCanBeEncodedForFixtureDebugging(t *testing.T) {
	encoded, err := json.Marshal(baseSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), fmt.Sprintf(`"schema_version":%d`, SnapshotVersion)) {
		t.Fatalf("encoded snapshot has unexpected schema version: %s", encoded)
	}
}

func TestDocumentedFixturesRun(t *testing.T) {
	legacyData, err := os.ReadFile("testdata/legacy.json")
	if err != nil {
		t.Fatal(err)
	}
	targetData, err := os.ReadFile("testdata/target.json")
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := DecodeSnapshot(bytes.NewReader(legacyData))
	if err != nil {
		t.Fatal(err)
	}
	target, err := DecodeSnapshot(bytes.NewReader(targetData))
	if err != nil {
		t.Fatal(err)
	}
	report := Compare(legacy, target)
	if report.Mode != "read-only-dry-run" || report.Summary.Matched != 1 || report.Summary.AccountReview != 1 {
		t.Fatalf("fixture summary = %+v, mode = %q", report.Summary, report.Mode)
	}
	var matched *AccountReport
	for i := range report.Accounts {
		if report.Accounts[i].MatchStatus == "matched" {
			matched = &report.Accounts[i]
		}
	}
	if matched == nil {
		t.Fatal("fixture's normalized national ID did not match")
	}
	if matched.UnitScope.Status != DifferenceScope || !equalStrings(matched.UnitScope.LostUnitKeys, []string{"unit-root"}) {
		t.Errorf("fixture unit-scope difference = %+v", matched.UnitScope)
	}
	for _, name := range []string{"gis.tickets.read", "hr.pii.read", "zabbix.traffic.read"} {
		if got := findOperation(t, *matched, name).Comparison; got != DifferenceLost {
			t.Errorf("fixture %s comparison = %s, want access_lost", name, got)
		}
	}
}

func findOperation(t *testing.T, account AccountReport, name string) OperationReport {
	t.Helper()
	for _, op := range account.Operations {
		if op.Operation == name {
			return op
		}
	}
	t.Fatalf("operation %q was not found", name)
	return OperationReport{}
}

func hasReason(reasons []string, wanted string) bool {
	for _, reason := range reasons {
		if reason == wanted {
			return true
		}
	}
	return false
}

func baseSnapshot() Snapshot {
	return Snapshot{
		SchemaVersion:      SnapshotVersion,
		UnitInventoryKnown: boolPtr(true),
		Units: []Unit{
			{ID: "u-root", ScopeKey: "root", IsActive: boolPtr(true)},
			{ID: "u-child", ScopeKey: "child", ParentID: stringPtr("u-root"), IsActive: boolPtr(true)},
			{ID: "u-inactive", ScopeKey: "inactive", ParentID: stringPtr("u-root"), IsActive: boolPtr(false)},
			{ID: "u-hidden-child", ScopeKey: "hidden-child", ParentID: stringPtr("u-inactive"), IsActive: boolPtr(true)},
		},
	}
}

func account(nationalID string) Account {
	return Account{
		NationalID:              nationalID,
		IsActive:                boolPtr(true),
		Permissions:             []string{},
		PermissionsComplete:     boolPtr(true),
		LegacyRoles:             []string{},
		Grants:                  map[string]string{},
		TokenInventoryComplete:  boolPtr(true),
		Tokens:                  []Token{{ScenarioID: "fixture-token", Abilities: []string{}}},
		UnitMembershipsComplete: boolPtr(true),
		DirectUnitIDs:           []string{"u-root"},
	}
}

func inactiveAccount(nationalID string) Account {
	item := account(nationalID)
	item.IsActive = boolPtr(false)
	return item
}

func boolPtr(value bool) *bool       { return &value }
func stringPtr(value string) *string { return &value }
