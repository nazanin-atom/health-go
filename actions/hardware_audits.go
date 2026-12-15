package actions

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var hardwareAuditFields = []string{
	"n_code", "pc_name", "type", "os", "ip_valid", "ip_local", "mac", "net_type", "switch", "port",
	"shutdown", "vlan", "motherboard", "cpu", "ram", "hdd", "comments", "mark", "clean_at",
}

func RecordHardwareAudit(ctx context.Context, hardwareID int64, userID *int64, action, source string, changes []models.HardwareAuditChange) error {
	var encoded *db.JSON[[]models.HardwareAuditChange]
	if len(changes) > 0 {
		value := db.NewJSON(changes)
		encoded = &value
	}
	audit := models.HardwareAudit{
		HardwareID: hardwareID, UserID: userID, Action: action, Changes: encoded, Source: source,
	}
	return model.Create(ctx, &audit)
}

func HardwareAuditCreatedChanges(h models.Hardware) []models.HardwareAuditChange {
	values := HardwareSnapshot(h)
	changes := make([]models.HardwareAuditChange, 0, len(hardwareAuditFields))
	for _, field := range hardwareAuditFields {
		value := values[field]
		if DisplayHardwareValue(value) == "—" || DisplayHardwareValue(value) == "" {
			continue
		}
		changes = append(changes, models.HardwareAuditChange{Field: field, Old: "—", New: StoredHardwareValue(value)})
	}
	return changes
}

func HardwareAuditUpdatedChanges(before, after models.Hardware) []models.HardwareAuditChange {
	oldValues, newValues := HardwareSnapshot(before), HardwareSnapshot(after)
	changes := make([]models.HardwareAuditChange, 0)
	for _, field := range hardwareAuditFields {
		if reflect.DeepEqual(oldValues[field], newValues[field]) {
			continue
		}
		changes = append(changes, models.HardwareAuditChange{
			Field: field, Old: StoredHardwareValue(oldValues[field]), New: StoredHardwareValue(newValues[field]),
		})
	}
	return changes
}

func HardwareSnapshot(h models.Hardware) map[string]any {
	return map[string]any{
		"n_code": h.NCode, "pc_name": h.PCName, "type": h.Type, "os": h.OS,
		"ip_valid": h.IPValid, "ip_local": h.IPLocal, "mac": h.MAC, "net_type": h.NetType,
		"switch": h.Switch, "port": h.Port, "shutdown": h.Shutdown, "vlan": h.VLAN,
		"motherboard": h.Motherboard, "cpu": h.CPU, "ram": h.RAM, "hdd": h.HDD,
		"comments": h.Comments, "mark": h.Mark, "clean_at": h.CleanAt,
	}
}

func DisplayHardwareValue(value any) string {
	if value == nil {
		return "—"
	}
	reflected := reflect.ValueOf(value)
	if reflected.Kind() == reflect.Ptr && reflected.IsNil() {
		return "—"
	}
	switch v := value.(type) {
	case *string:
		if v == nil {
			return "—"
		}
		return *v
	case *bool:
		if v == nil {
			return "—"
		}
		if *v {
			return "بله"
		}
		return "خیر"
	case *interface{}:
		if v == nil {
			return "—"
		}
		return DisplayHardwareValue(*v)
	case fmt.Stringer:
		return v.String()
	case bool:
		if v {
			return "بله"
		}
		return "خیر"
	default:
		return fmt.Sprint(value)
	}
}

func StoredHardwareValue(value any) string {
	text := DisplayHardwareValue(value)
	if strings.HasPrefix(text, "=") {
		return "'" + text
	}
	return text
}

func ParseHardwareAuditValue(field, display string) (any, error) {
	display = UnescapeHardwareValue(display)
	if display == "—" {
		return nil, nil
	}
	if field == "shutdown" || field == "mark" {
		switch display {
		case "بله":
			return true, nil
		case "خیر":
			return false, nil
		default:
			return nil, fmt.Errorf("invalid boolean audit value")
		}
	}
	if !IsHardwareAuditField(field) {
		return nil, fmt.Errorf("unsupported audit field")
	}
	return display, nil
}

func UnescapeHardwareValue(value string) string {
	if strings.HasPrefix(value, "'=") {
		return value[1:]
	}
	return value
}

func IsHardwareAuditField(field string) bool {
	for _, candidate := range hardwareAuditFields {
		if field == candidate {
			return true
		}
	}
	return false
}

func HardwareAuditRollbackChanges(field, oldValue, newValue string) []models.HardwareAuditChange {
	return []models.HardwareAuditChange{{Field: field, Old: newValue, New: oldValue}}
}

func HardwareAuditRestoreValues(changes []models.HardwareAuditChange) (db.Values, error) {
	values := db.Values{}
	for _, change := range changes {
		if !IsHardwareAuditField(change.Field) {
			continue
		}
		value, err := ParseHardwareAuditValue(change.Field, change.New)
		if err != nil {
			return nil, err
		}
		values[change.Field] = value
	}
	if values["n_code"] == nil || values["pc_name"] == nil {
		return nil, fmt.Errorf("created audit is missing required hardware fields")
	}
	return values, nil
}
