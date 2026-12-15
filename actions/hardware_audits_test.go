package actions

import (
	"testing"

	"app/models"
)

func TestCreatedSnapshotEscapesFormulaTextAndKeepsTypedBooleans(t *testing.T) {
	formula := "=SUM(A1:A2)"
	hardware := models.Hardware{NCode: "0123456789", PCName: "pilot-pc", Comments: &formula, Shutdown: true, Mark: false}
	changes := HardwareAuditCreatedChanges(hardware)
	found := map[string]string{}
	for _, change := range changes {
		found[change.Field] = change.New
	}
	if found["comments"] != "'"+formula {
		t.Fatalf("formula value was not escaped: %q", found["comments"])
	}
	if found["shutdown"] != "بله" || found["mark"] != "خیر" {
		t.Fatalf("boolean snapshot values: shutdown=%q mark=%q", found["shutdown"], found["mark"])
	}
	value, err := ParseHardwareAuditValue("comments", found["comments"])
	if err != nil || value != formula {
		t.Fatalf("formula did not round trip: value=%v err=%v", value, err)
	}
}

func TestRestoreValuesRequiresSnapshotIdentityAndParsesBooleanAndNullableValues(t *testing.T) {
	values, err := HardwareAuditRestoreValues([]models.HardwareAuditChange{
		{Field: "n_code", New: "0123456789"},
		{Field: "pc_name", New: "pilot-pc"},
		{Field: "shutdown", New: "بله"},
		{Field: "mark", New: "خیر"},
		{Field: "cpu", New: "—"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if values["shutdown"] != true || values["mark"] != false || values["cpu"] != nil {
		t.Fatalf("unexpected restore values: %#v", values)
	}
	if _, err := HardwareAuditRestoreValues([]models.HardwareAuditChange{{Field: "pc_name", New: "missing n_code"}}); err == nil {
		t.Fatal("restore accepted a snapshot without n_code")
	}
}

func TestAuditFieldAllowlistRejectsUnknownFields(t *testing.T) {
	if !IsHardwareAuditField("cpu") || IsHardwareAuditField("password") || IsHardwareAuditField("id") {
		t.Fatal("unexpected audit field allowlist behavior")
	}
}
