package authzdryrun

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const SnapshotVersion = 1

const (
	StateGranted = "granted"
	StateDenied  = "denied"
	StateUnknown = "unknown"

	DifferenceEqual      = "equal"
	DifferenceLost       = "access_lost"
	DifferenceAdded      = "access_added"
	DifferenceScope      = "scope_difference"
	DifferenceReview     = "review"
	DifferenceNotChecked = "not_checked"
)

type Snapshot struct {
	SchemaVersion      int       `json:"schema_version"`
	UnitInventoryKnown *bool     `json:"unit_inventory_complete"`
	Units              []Unit    `json:"units"`
	Accounts           []Account `json:"accounts"`
}

type Unit struct {
	ID       string  `json:"id"`
	ScopeKey string  `json:"scope_key"`
	ParentID *string `json:"parent_id"`
	IsActive *bool   `json:"is_active"`
}

type Account struct {
	NationalID              string            `json:"national_id"`
	IsActive                *bool             `json:"is_active"`
	Permissions             []string          `json:"permissions"`
	PermissionsComplete     *bool             `json:"permissions_complete"`
	LegacyRoles             []string          `json:"legacy_roles"`
	Grants                  map[string]string `json:"grants"`
	TokenInventoryComplete  *bool             `json:"token_inventory_complete"`
	Tokens                  []Token           `json:"tokens"`
	UnitMembershipsComplete *bool             `json:"unit_memberships_complete"`
	DirectUnitIDs           []string          `json:"direct_unit_ids"`
}

type Token struct {
	ScenarioID string   `json:"scenario_id"`
	Abilities  []string `json:"abilities"`
}

type Report struct {
	ReportVersion int             `json:"report_version"`
	Mode          string          `json:"mode"`
	Summary       Summary         `json:"summary"`
	Accounts      []AccountReport `json:"accounts"`
}

type Summary struct {
	Accounts        int `json:"accounts"`
	Matched         int `json:"matched"`
	AccountReview   int `json:"account_review"`
	OperationReview int `json:"operation_review"`
	Equal           int `json:"equal"`
	AccessLost      int `json:"access_lost"`
	AccessAdded     int `json:"access_added"`
	ScopeDifference int `json:"scope_difference"`
}

type AccountReport struct {
	OpaqueID           string            `json:"opaque_id"`
	MatchStatus        string            `json:"match_status"`
	LegacyRecords      int               `json:"legacy_records"`
	TargetRecords      int               `json:"target_records"`
	LegacyActiveStatus string            `json:"legacy_active_status"`
	TargetActiveStatus string            `json:"target_active_status"`
	UnitScope          ScopeReport       `json:"unit_scope"`
	Operations         []OperationReport `json:"operations,omitempty"`
	ReasonCodes        []string          `json:"reason_codes,omitempty"`
}

type ScopeReport struct {
	LegacyUnitKeys []string `json:"legacy_unit_keys,omitempty"`
	TargetUnitKeys []string `json:"target_unit_keys,omitempty"`
	AddedUnitKeys  []string `json:"added_unit_keys,omitempty"`
	LostUnitKeys   []string `json:"lost_unit_keys,omitempty"`
	Status         string   `json:"status"`
	ReasonCodes    []string `json:"reason_codes,omitempty"`
}

type OperationReport struct {
	Operation            string                `json:"operation"`
	Comparison           string                `json:"comparison"`
	LegacyAccess         string                `json:"legacy_access"`
	TargetAccess         string                `json:"target_access"`
	LegacyEffectiveUnits []string              `json:"legacy_effective_unit_keys,omitempty"`
	TargetEffectiveUnits []string              `json:"target_effective_unit_keys,omitempty"`
	AddedUnitKeys        []string              `json:"added_unit_keys,omitempty"`
	LostUnitKeys         []string              `json:"lost_unit_keys,omitempty"`
	LegacyLayers         LayerReport           `json:"legacy_layers"`
	TargetLayers         LayerReport           `json:"target_layers"`
	TokenScenarios       []TokenScenarioReport `json:"token_scenarios,omitempty"`
	ReasonCodes          []string              `json:"reason_codes,omitempty"`
}

type LayerReport struct {
	TokenAbility string            `json:"token_ability"`
	AccountGrant string            `json:"account_grant"`
	UnitScope    string            `json:"unit_scope"`
	Gates        map[string]string `json:"gates"`
}

type TokenScenarioReport struct {
	OpaqueRef     string `json:"opaque_ref"`
	LegacyAbility string `json:"legacy_ability"`
	TargetAbility string `json:"target_ability"`
}

type operation struct {
	name       string
	ability    string
	unitScoped bool
	legacy     []gateSpec
	target     []gateSpec
}

type gateSpec struct {
	name       string
	kind       string
	candidates []string
}

var operations = []operation{
	{
		name: "gis.units.read", ability: "gis:read", unitScoped: true,
		legacy: []gateSpec{{name: "gis_group_map_or_bw", kind: "permission_any", candidates: []string{"map", "bw"}}},
		target: []gateSpec{{name: "gis_account_grant", kind: "grant", candidates: []string{"gis_access"}}},
	},
	{
		name: "gis.stats.read", ability: "gis:read", unitScoped: true,
		legacy: []gateSpec{{name: "gis_group_map_or_bw", kind: "permission_any", candidates: []string{"map", "bw"}}},
		target: []gateSpec{{name: "gis_account_grant", kind: "grant", candidates: []string{"gis_access"}}},
	},
	{
		name: "gis.clusters.read", ability: "gis:read", unitScoped: true,
		legacy: []gateSpec{{name: "gis_group_map_or_bw", kind: "permission_any", candidates: []string{"map", "bw"}}},
		target: []gateSpec{{name: "gis_account_grant", kind: "grant", candidates: []string{"gis_access"}}},
	},
	{
		name: "gis.diseases.read", ability: "gis:read", unitScoped: true,
		legacy: []gateSpec{{name: "gis_group_map_or_bw", kind: "permission_any", candidates: []string{"map", "bw"}}},
		target: []gateSpec{{name: "gis_account_grant", kind: "grant", candidates: []string{"gis_access"}}},
	},
	{
		name: "gis.disease_stats.read", ability: "gis:read", unitScoped: true,
		legacy: []gateSpec{{name: "gis_group_map_or_bw", kind: "permission_any", candidates: []string{"map", "bw"}}},
		target: []gateSpec{{name: "gis_account_grant", kind: "grant", candidates: []string{"gis_access"}}},
	},
	{
		name: "gis.disease_map.read", ability: "gis:read", unitScoped: true,
		legacy: []gateSpec{{name: "gis_group_map_or_bw", kind: "permission_any", candidates: []string{"map", "bw"}}},
		target: []gateSpec{{name: "gis_account_grant", kind: "grant", candidates: []string{"gis_access"}}},
	},
	{
		name: "gis.hardware.read", ability: "gis:read", unitScoped: true,
		legacy: []gateSpec{
			{name: "gis_group_map_or_bw", kind: "permission_any", candidates: []string{"map", "bw"}},
			{name: "manage_hardware", kind: "permission", candidates: []string{"manage_hardware"}},
		},
		target: []gateSpec{
			{name: "gis_account_grant", kind: "grant", candidates: []string{"gis_access"}},
			{name: "manage_hardware", kind: "grant", candidates: []string{"manage_hardware"}},
		},
	},
	{
		name: "gis.tickets.read", ability: "gis:read", unitScoped: true,
		legacy: []gateSpec{
			{name: "gis_group_map_or_bw", kind: "permission_any", candidates: []string{"map", "bw"}},
			{name: "ticket_view_gate", kind: "permission_any", candidates: []string{"view_assigned_tickets", "view_all_tickets"}},
		},
		target: []gateSpec{
			{name: "gis_account_grant", kind: "grant", candidates: []string{"gis_access"}},
			{name: "ticket_view_gate", kind: "grant_any", candidates: []string{"view_assigned_tickets", "view_all_tickets"}},
		},
	},
	{
		name: "hr.dashboard.read", ability: "hr:read", unitScoped: true,
		legacy: []gateSpec{{name: "view_hr_dashboard", kind: "permission", candidates: []string{"view_hr_dashboard"}}},
		target: []gateSpec{{name: "view_hr_dashboard", kind: "grant", candidates: []string{"view_hr_dashboard"}}},
	},
	{
		name: "hr.pii.read", ability: "hr:read", unitScoped: true,
		legacy: []gateSpec{
			{name: "view_hr_dashboard", kind: "permission", candidates: []string{"view_hr_dashboard"}},
			{name: "hr_pii_permission", kind: "permission_any", candidates: []string{"kargozini", "manage_personnel"}},
		},
		target: []gateSpec{
			{name: "view_hr_dashboard", kind: "grant", candidates: []string{"view_hr_dashboard"}},
			{name: "pii_access", kind: "grant", candidates: []string{"pii_access"}},
		},
	},
	{
		name: "zabbix.traffic.read", ability: "traffic:read", unitScoped: false,
		legacy: []gateSpec{{name: "gis_group_map_or_bw", kind: "permission_any", candidates: []string{"map", "bw"}}},
		target: []gateSpec{{name: "can_access_zabbix", kind: "grant", candidates: []string{"can_access_zabbix"}}},
	},
}

func DecodeSnapshot(r io.Reader) (Snapshot, error) {
	var snapshot Snapshot
	decoder := json.NewDecoder(io.LimitReader(r, 16<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&snapshot); err != nil {
		return Snapshot{}, fmt.Errorf("decode snapshot: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return Snapshot{}, errors.New("snapshot contains more than one JSON value")
		}
		return Snapshot{}, fmt.Errorf("check snapshot end: %w", err)
	}
	if snapshot.SchemaVersion != SnapshotVersion {
		return Snapshot{}, fmt.Errorf("unsupported snapshot schema_version %d", snapshot.SchemaVersion)
	}
	for i, account := range snapshot.Accounts {
		for key, state := range account.Grants {
			if state != StateGranted && state != StateDenied && state != StateUnknown {
				return Snapshot{}, fmt.Errorf("account[%d] grant %q has invalid state", i, key)
			}
		}
	}
	return snapshot, nil
}

func NormalizeNationalID(value string) (string, bool) {
	value = norm.NFKC.String(value)
	var normalized strings.Builder
	for _, r := range value {
		switch {
		case unicode.IsSpace(r), r == '-', r == '.':
			continue
		case r >= '۰' && r <= '۹':
			r = '0' + r - '۰'
		case r >= '٠' && r <= '٩':
			r = '0' + r - '٠'
		}
		if r < '0' || r > '9' {
			return "", false
		}
		normalized.WriteRune(r)
	}
	code := normalized.String()
	if len(code) != 10 {
		return "", false
	}
	allSame := true
	for i := 1; i < len(code); i++ {
		if code[i] != code[0] {
			allSame = false
			break
		}
	}
	if allSame {
		return "", false
	}
	sum := 0
	for i := 0; i < 9; i++ {
		sum += int(code[i]-'0') * (10 - i)
	}
	remainder := sum % 11
	checkDigit := remainder
	if remainder >= 2 {
		checkDigit = 11 - remainder
	}
	if int(code[9]-'0') != checkDigit {
		return "", false
	}
	return code, true
}

func Compare(legacy, target Snapshot) Report {
	legacyTree := newUnitTree(legacy)
	targetTree := newUnitTree(target)
	legacyGroups, legacyInvalid := groupAccounts(legacy.Accounts)
	targetGroups, targetInvalid := groupAccounts(target.Accounts)
	keys := make([]string, 0, len(legacyGroups)+len(targetGroups))
	seen := make(map[string]bool, len(legacyGroups)+len(targetGroups))
	for key := range legacyGroups {
		seen[key] = true
		keys = append(keys, key)
	}
	for key := range targetGroups {
		if !seen[key] {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)

	report := Report{ReportVersion: 1, Mode: "read-only-dry-run"}
	for _, key := range keys {
		legacyIndices := legacyGroups[key]
		targetIndices := targetGroups[key]
		item := AccountReport{
			OpaqueID:           fmt.Sprintf("account-%04d", len(report.Accounts)+1),
			LegacyRecords:      len(legacyIndices),
			TargetRecords:      len(targetIndices),
			LegacyActiveStatus: activeStatus(legacy.Accounts, legacyIndices),
			TargetActiveStatus: activeStatus(target.Accounts, targetIndices),
			UnitScope:          ScopeReport{Status: DifferenceNotChecked},
		}
		switch {
		case len(legacyIndices) > 1 || len(targetIndices) > 1:
			item.MatchStatus = "duplicate"
			if len(legacyIndices) > 1 {
				item.ReasonCodes = append(item.ReasonCodes, "duplicate-legacy-national-id")
			}
			if len(targetIndices) > 1 {
				item.ReasonCodes = append(item.ReasonCodes, "duplicate-target-national-id")
			}
		case len(legacyIndices) == 0:
			item.MatchStatus = "missing-legacy"
			item.ReasonCodes = append(item.ReasonCodes, "missing-legacy-account")
		case len(targetIndices) == 0:
			item.MatchStatus = "missing-target"
			item.ReasonCodes = append(item.ReasonCodes, "missing-target-account")
		default:
			legacyAccount := legacy.Accounts[legacyIndices[0]]
			targetAccount := target.Accounts[targetIndices[0]]
			if legacyAccount.IsActive == nil || targetAccount.IsActive == nil {
				item.MatchStatus = "active-status-unknown"
				item.ReasonCodes = append(item.ReasonCodes, "account-active-status-unknown")
			} else if !*legacyAccount.IsActive || !*targetAccount.IsActive {
				item.MatchStatus = "inactive"
				item.ReasonCodes = append(item.ReasonCodes, "inactive-account-requires-review")
			} else {
				item.MatchStatus = "matched"
				item.UnitScope = compareScopes(legacyAccount, targetAccount, legacyTree, targetTree)
				item.ReasonCodes = append(item.ReasonCodes, item.UnitScope.ReasonCodes...)
				item.Operations = compareOperations(legacyAccount, targetAccount, legacyTree, targetTree)
			}
		}
		item.ReasonCodes = sortedUnique(item.ReasonCodes)
		report.Accounts = append(report.Accounts, item)
	}

	for _, invalid := range legacyInvalid {
		report.Accounts = append(report.Accounts, AccountReport{
			OpaqueID:           fmt.Sprintf("legacy-record-%04d", invalid+1),
			MatchStatus:        "invalid-national-id",
			LegacyRecords:      1,
			LegacyActiveStatus: activeStatus(legacy.Accounts, []int{invalid}),
			TargetActiveStatus: "missing",
			UnitScope:          ScopeReport{Status: DifferenceNotChecked},
			ReasonCodes:        []string{"invalid-legacy-national-id"},
		})
	}
	for _, invalid := range targetInvalid {
		report.Accounts = append(report.Accounts, AccountReport{
			OpaqueID:           fmt.Sprintf("target-record-%04d", invalid+1),
			MatchStatus:        "invalid-national-id",
			TargetRecords:      1,
			LegacyActiveStatus: "missing",
			TargetActiveStatus: activeStatus(target.Accounts, []int{invalid}),
			UnitScope:          ScopeReport{Status: DifferenceNotChecked},
			ReasonCodes:        []string{"invalid-target-national-id"},
		})
	}

	sort.Slice(report.Accounts, func(i, j int) bool { return report.Accounts[i].OpaqueID < report.Accounts[j].OpaqueID })
	report.Summary.Accounts = len(report.Accounts)
	for _, account := range report.Accounts {
		if account.MatchStatus != "matched" {
			report.Summary.AccountReview++
			continue
		}
		report.Summary.Matched++
		for _, op := range account.Operations {
			switch op.Comparison {
			case DifferenceEqual:
				report.Summary.Equal++
			case DifferenceLost:
				report.Summary.AccessLost++
			case DifferenceAdded:
				report.Summary.AccessAdded++
			case DifferenceScope:
				report.Summary.ScopeDifference++
			case DifferenceReview:
				report.Summary.OperationReview++
			}
		}
	}
	return report
}

type accountGroups map[string][]int

func activeStatus(accounts []Account, indices []int) string {
	if len(indices) == 0 {
		return "missing"
	}
	active, inactive := false, false
	for _, index := range indices {
		switch {
		case accounts[index].IsActive == nil:
			return "unknown"
		case *accounts[index].IsActive:
			active = true
		default:
			inactive = true
		}
	}
	if active && inactive {
		return "mixed"
	}
	if active {
		return "active"
	}
	return "inactive"
}

func groupAccounts(accounts []Account) (accountGroups, []int) {
	groups := make(accountGroups)
	invalid := make([]int, 0)
	for i, account := range accounts {
		key, valid := NormalizeNationalID(account.NationalID)
		if !valid {
			invalid = append(invalid, i)
			continue
		}
		groups[key] = append(groups[key], i)
	}
	return groups, invalid
}

func compareScopes(legacy, target Account, legacyTree, targetTree unitTree) ScopeReport {
	legacyKeys, legacyKnown, legacyReasons := legacyTree.scope(legacy)
	targetKeys, targetKnown, targetReasons := targetTree.scope(target)
	report := ScopeReport{LegacyUnitKeys: legacyKeys, TargetUnitKeys: targetKeys}
	report.ReasonCodes = append(report.ReasonCodes, legacyReasons...)
	report.ReasonCodes = append(report.ReasonCodes, targetReasons...)
	report.ReasonCodes = sortedUnique(report.ReasonCodes)
	if legacyKnown && targetKnown {
		report.AddedUnitKeys, report.LostUnitKeys = setDifference(targetKeys, legacyKeys), setDifference(legacyKeys, targetKeys)
	}
	switch {
	case !legacyKnown || !targetKnown:
		report.Status = DifferenceReview
	case equalStrings(legacyKeys, targetKeys):
		report.Status = DifferenceEqual
	default:
		report.Status = DifferenceScope
	}
	return report
}

func compareOperations(legacy, target Account, legacyTree, targetTree unitTree) []OperationReport {
	reports := make([]OperationReport, 0, len(operations))
	for _, op := range operations {
		legacyToken, targetToken, scenarios, tokenReasons := compareTokenAbility(legacy, target, op.ability)
		legacyGates, legacyGrant, legacyGrantReasons := evaluateGates(legacy, op.legacy, false)
		targetGates, targetGrant, targetGrantReasons := evaluateGates(target, op.target, true)
		legacyScopeKeys, targetScopeKeys := []string{}, []string{}
		legacyScopeKnown, targetScopeKnown := true, true
		var legacyScopeReasons, targetScopeReasons []string
		if op.unitScoped {
			legacyScopeKeys, legacyScopeKnown, legacyScopeReasons = legacyTree.scope(legacy)
			targetScopeKeys, targetScopeKnown, targetScopeReasons = targetTree.scope(target)
		}

		legacyAccess, legacyEffective := effectiveAccess(legacyToken, legacyGrant, legacyScopeKeys, legacyScopeKnown, op.unitScoped)
		targetAccess, targetEffective := effectiveAccess(targetToken, targetGrant, targetScopeKeys, targetScopeKnown, op.unitScoped)
		item := OperationReport{
			Operation:      op.name,
			LegacyAccess:   legacyAccess,
			TargetAccess:   targetAccess,
			LegacyLayers:   LayerReport{TokenAbility: legacyToken, AccountGrant: legacyGrant, UnitScope: scopeLayer(legacyScopeKeys, legacyScopeKnown, op.unitScoped), Gates: legacyGates},
			TargetLayers:   LayerReport{TokenAbility: targetToken, AccountGrant: targetGrant, UnitScope: scopeLayer(targetScopeKeys, targetScopeKnown, op.unitScoped), Gates: targetGates},
			TokenScenarios: scenarios,
			ReasonCodes:    append([]string{}, tokenReasons...),
		}
		if op.unitScoped {
			item.LegacyEffectiveUnits = legacyEffective
			item.TargetEffectiveUnits = targetEffective
			if legacyAccess != StateUnknown && targetAccess != StateUnknown {
				item.AddedUnitKeys, item.LostUnitKeys = setDifference(targetEffective, legacyEffective), setDifference(legacyEffective, targetEffective)
			}
		}
		item.ReasonCodes = append(item.ReasonCodes, legacyGrantReasons...)
		item.ReasonCodes = append(item.ReasonCodes, targetGrantReasons...)
		item.ReasonCodes = append(item.ReasonCodes, legacyScopeReasons...)
		item.ReasonCodes = append(item.ReasonCodes, targetScopeReasons...)
		if op.unitScoped && legacyScopeKnown && len(legacyScopeKeys) == 0 {
			item.ReasonCodes = append(item.ReasonCodes, "legacy-unit-scope-empty")
		}
		if op.unitScoped && targetScopeKnown && len(targetScopeKeys) == 0 {
			item.ReasonCodes = append(item.ReasonCodes, "target-unit-scope-empty")
		}
		item.Comparison = classifyOperation(item, op.unitScoped)
		if item.Comparison == DifferenceReview {
			item.ReasonCodes = append(item.ReasonCodes, "required-access-data-unknown")
		}
		item.ReasonCodes = sortedUnique(item.ReasonCodes)
		reports = append(reports, item)
	}
	return reports
}

func compareTokenAbility(legacy, target Account, ability string) (string, string, []TokenScenarioReport, []string) {
	var reasons []string
	legacyTokens, legacyKnown, legacyReason := tokenIndex(legacy)
	targetTokens, targetKnown, targetReason := tokenIndex(target)
	if !legacyKnown || !targetKnown {
		if legacyReason != "" {
			reasons = append(reasons, "legacy-"+legacyReason)
		}
		if targetReason != "" {
			reasons = append(reasons, "target-"+targetReason)
		}
		return StateUnknown, StateUnknown, []TokenScenarioReport{{OpaqueRef: "token-inventory", LegacyAbility: StateUnknown, TargetAbility: StateUnknown}}, sortedUnique(reasons)
	}
	if len(legacyTokens) != len(targetTokens) {
		return StateUnknown, StateUnknown, []TokenScenarioReport{{OpaqueRef: "token-inventory", LegacyAbility: StateUnknown, TargetAbility: StateUnknown}}, []string{"token-scenario-set-mismatch"}
	}
	ids := make([]string, 0, len(legacyTokens))
	for id := range legacyTokens {
		if _, exists := targetTokens[id]; !exists {
			return StateUnknown, StateUnknown, []TokenScenarioReport{{OpaqueRef: "token-inventory", LegacyAbility: StateUnknown, TargetAbility: StateUnknown}}, []string{"token-scenario-set-mismatch"}
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)
	scenarios := make([]TokenScenarioReport, 0, len(ids))
	legacyAny, targetAny := false, false
	for i, id := range ids {
		legacyHas := contains(legacyTokens[id].Abilities, ability)
		targetHas := contains(targetTokens[id].Abilities, ability)
		if legacyHas {
			legacyAny = true
		}
		if targetHas {
			targetAny = true
		}
		scenarios = append(scenarios, TokenScenarioReport{
			OpaqueRef:     fmt.Sprintf("scenario-%04d", i+1),
			LegacyAbility: boolState(legacyHas),
			TargetAbility: boolState(targetHas),
		})
	}
	return boolState(legacyAny), boolState(targetAny), scenarios, nil
}

func tokenIndex(account Account) (map[string]Token, bool, string) {
	if account.TokenInventoryComplete == nil || !*account.TokenInventoryComplete {
		return nil, false, "token-inventory-incomplete"
	}
	index := make(map[string]Token, len(account.Tokens))
	for _, token := range account.Tokens {
		if strings.TrimSpace(token.ScenarioID) == "" {
			return nil, false, "token-scenario-id-missing"
		}
		if _, exists := index[token.ScenarioID]; exists {
			return nil, false, "duplicate-token-scenario"
		}
		index[token.ScenarioID] = token
	}
	return index, true, ""
}

func evaluateGates(account Account, gates []gateSpec, target bool) (map[string]string, string, []string) {
	results := make(map[string]string, len(gates))
	states := make([]string, 0, len(gates))
	var reasons []string
	for _, gate := range gates {
		state, reason := evaluateGate(account, gate, target)
		results[gate.name] = state
		states = append(states, state)
		if reason != "" {
			reasons = append(reasons, reason)
		}
	}
	return results, allStates(states), sortedUnique(reasons)
}

func evaluateGate(account Account, gate gateSpec, target bool) (string, string) {
	if target || gate.kind == "grant" {
		if gate.kind == "grant_any" {
			return anyGrant(account.Grants, gate.candidates), ""
		}
		state, exists := account.Grants[gate.candidates[0]]
		if !exists || state == StateUnknown {
			return StateUnknown, "grant-" + gate.candidates[0] + "-unknown"
		}
		return state, ""
	}
	if gate.kind == "permission_any" {
		for _, candidate := range gate.candidates {
			if contains(account.Permissions, candidate) {
				return StateGranted, ""
			}
		}
		if account.PermissionsComplete == nil || !*account.PermissionsComplete {
			return StateUnknown, "legacy-permission-inventory-incomplete"
		}
		return StateDenied, ""
	}
	if contains(account.Permissions, gate.candidates[0]) {
		return StateGranted, ""
	}
	if account.PermissionsComplete == nil || !*account.PermissionsComplete {
		return StateUnknown, "legacy-permission-inventory-incomplete"
	}
	return StateDenied, ""
}

func anyGrant(grants map[string]string, candidates []string) string {
	unknown := false
	for _, candidate := range candidates {
		switch grants[candidate] {
		case StateGranted:
			return StateGranted
		case StateDenied:
		default:
			unknown = true
		}
	}
	if unknown {
		return StateUnknown
	}
	return StateDenied
}

func effectiveAccess(token, grant string, unitKeys []string, scopeKnown, unitScoped bool) (string, []string) {
	core := allStates([]string{token, grant})
	if core != StateGranted {
		return core, []string{}
	}
	if !unitScoped {
		return StateGranted, nil
	}
	if !scopeKnown {
		return StateUnknown, nil
	}
	if len(unitKeys) == 0 {
		return StateDenied, []string{}
	}
	return StateGranted, append([]string{}, unitKeys...)
}

func classifyOperation(item OperationReport, unitScoped bool) string {
	if item.LegacyLayers.TokenAbility == StateUnknown || item.TargetLayers.TokenAbility == StateUnknown ||
		item.LegacyLayers.AccountGrant == StateUnknown || item.TargetLayers.AccountGrant == StateUnknown {
		return DifferenceReview
	}
	if unitScoped && (item.LegacyLayers.UnitScope == StateUnknown || item.TargetLayers.UnitScope == StateUnknown) {
		return DifferenceReview
	}
	if unitScoped {
		switch {
		case len(item.LegacyEffectiveUnits) == 0 && len(item.TargetEffectiveUnits) == 0:
			return DifferenceEqual
		case len(item.LegacyEffectiveUnits) == 0:
			return DifferenceAdded
		case len(item.TargetEffectiveUnits) == 0:
			return DifferenceLost
		case equalStrings(item.LegacyEffectiveUnits, item.TargetEffectiveUnits):
			return DifferenceEqual
		default:
			return DifferenceScope
		}
	}
	if item.LegacyAccess == StateUnknown || item.TargetAccess == StateUnknown {
		return DifferenceReview
	}
	if item.LegacyAccess == item.TargetAccess {
		return DifferenceEqual
	}
	if item.LegacyAccess == StateGranted {
		return DifferenceLost
	}
	return DifferenceAdded
}

func scopeLayer(unitKeys []string, known, unitScoped bool) string {
	if !unitScoped {
		return "not_applicable"
	}
	if !known {
		return StateUnknown
	}
	if len(unitKeys) == 0 {
		return StateDenied
	}
	return StateGranted
}

type unitTree struct {
	known       bool
	units       map[string]Unit
	children    map[string][]string
	reasonCodes []string
}

func newUnitTree(snapshot Snapshot) unitTree {
	tree := unitTree{known: true, units: make(map[string]Unit), children: make(map[string][]string)}
	if snapshot.UnitInventoryKnown == nil || !*snapshot.UnitInventoryKnown {
		tree.known = false
		tree.reasonCodes = append(tree.reasonCodes, "unit-inventory-incomplete")
	}
	keys := make(map[string]bool)
	for _, unit := range snapshot.Units {
		if strings.TrimSpace(unit.ID) == "" || strings.TrimSpace(unit.ScopeKey) == "" {
			tree.known = false
			tree.reasonCodes = append(tree.reasonCodes, "unit-id-or-scope-key-missing")
		}
		if _, exists := tree.units[unit.ID]; exists {
			tree.known = false
			tree.reasonCodes = append(tree.reasonCodes, "duplicate-unit-id")
		}
		if keys[unit.ScopeKey] {
			tree.known = false
			tree.reasonCodes = append(tree.reasonCodes, "duplicate-unit-scope-key")
		}
		keys[unit.ScopeKey] = true
		if unit.IsActive == nil {
			tree.known = false
			tree.reasonCodes = append(tree.reasonCodes, "unit-active-status-unknown")
		}
		tree.units[unit.ID] = unit
	}
	for _, unit := range snapshot.Units {
		if unit.ParentID == nil {
			continue
		}
		if _, exists := tree.units[*unit.ParentID]; !exists {
			tree.known = false
			tree.reasonCodes = append(tree.reasonCodes, "unit-parent-missing")
			continue
		}
		tree.children[*unit.ParentID] = append(tree.children[*unit.ParentID], unit.ID)
	}
	for parent := range tree.children {
		sort.Strings(tree.children[parent])
	}
	if hasUnitCycle(tree.units) {
		tree.known = false
		tree.reasonCodes = append(tree.reasonCodes, "unit-hierarchy-cycle")
	}
	tree.reasonCodes = sortedUnique(tree.reasonCodes)
	return tree
}

func hasUnitCycle(units map[string]Unit) bool {
	const (
		unseen   = 0
		visiting = 1
		done     = 2
	)
	state := make(map[string]int, len(units))
	var visit func(string) bool
	visit = func(id string) bool {
		switch state[id] {
		case visiting:
			return true
		case done:
			return false
		}
		state[id] = visiting
		unit := units[id]
		if unit.ParentID != nil {
			if _, exists := units[*unit.ParentID]; exists && visit(*unit.ParentID) {
				return true
			}
		}
		state[id] = done
		return false
	}
	for id := range units {
		if state[id] == unseen && visit(id) {
			return true
		}
	}
	return false
}

func (tree unitTree) scope(account Account) ([]string, bool, []string) {
	reasons := append([]string{}, tree.reasonCodes...)
	if !tree.known {
		return nil, false, reasons
	}
	if account.UnitMembershipsComplete == nil || !*account.UnitMembershipsComplete {
		return nil, false, append(reasons, "unit-membership-inventory-incomplete")
	}
	seenDirect := make(map[string]bool)
	for _, id := range account.DirectUnitIDs {
		if seenDirect[id] {
			return nil, false, append(reasons, "duplicate-direct-unit-membership")
		}
		seenDirect[id] = true
		if _, exists := tree.units[id]; !exists {
			return nil, false, append(reasons, "direct-unit-membership-unresolved")
		}
	}
	keys := make(map[string]bool)
	var visit func(string)
	visit = func(id string) {
		unit := tree.units[id]
		if unit.IsActive == nil || !*unit.IsActive {
			return
		}
		keys[unit.ScopeKey] = true
		for _, child := range tree.children[id] {
			visit(child)
		}
	}
	for _, id := range account.DirectUnitIDs {
		visit(id)
	}
	result := make([]string, 0, len(keys))
	for key := range keys {
		result = append(result, key)
	}
	sort.Strings(result)
	return result, true, reasons
}

func boolState(value bool) string {
	if value {
		return StateGranted
	}
	return StateDenied
}

func allStates(states []string) string {
	unknown := false
	for _, state := range states {
		if state == StateDenied {
			return StateDenied
		}
		if state == StateUnknown {
			unknown = true
		}
	}
	if unknown {
		return StateUnknown
	}
	return StateGranted
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func setDifference(left, right []string) []string {
	other := make(map[string]bool, len(right))
	for _, item := range right {
		other[item] = true
	}
	result := make([]string, 0)
	for _, item := range left {
		if !other[item] {
			result = append(result, item)
		}
	}
	sort.Strings(result)
	return result
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func sortedUnique(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	set := make(map[string]bool, len(values))
	for _, value := range values {
		if value != "" {
			set[value] = true
		}
	}
	result := make([]string, 0, len(set))
	for value := range set {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func EncodeReport(w io.Writer, report Report) error {
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}
