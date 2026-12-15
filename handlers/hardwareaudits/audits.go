package hardwareaudits

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const defaultPerPage = 20
const maxPerPage = 50

var headings = []string{"شناسه", "عملیات", "منبع", "تغییرات", "تاریخ (میلادی)", "تاریخ (شمسی)", "کاربر (کد ملی)", "کاربر (نام)"}

type QueryFilters struct {
	Field    string `json:"field"`
	UserID   string `json:"user_id"`
	DateFrom string `json:"date_from"`
	DateTo   string `json:"date_to"`
	Action   string `json:"action"`
	Source   string `json:"source"`
	PerPage  string `json:"per_page"`
	Format   string `json:"format"`
}

type RollbackRequest struct {
	Field string `json:"field"`
}

func (f *RollbackRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Field, rule.Required, rule.Max(50)))
}

func Index(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	hardware, err := model.FromRoute[models.Hardware](r, "hardware")
	if err != nil {
		return web.Fail(err)
	}
	filters, validationResponse := queryFilters(r)
	if validationResponse != nil {
		return validationResponse
	}
	perPage, err := pageSize(filters.PerPage)
	if err != nil {
		return web.Invalid("per_page", "The per_page field must be between 1 and 50.")
	}
	query := filteredQuery(hardware.ID, filters)
	page, err := query.OrderByDesc("created_at").OrderByDesc("id").Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	items := page.Items()
	users, err := loadUsers(r, items)
	if err != nil {
		return web.Fail(err)
	}
	data := make([]map[string]any, 0, len(items))
	for _, audit := range items {
		data = append(data, present(audit, users, false))
	}
	return web.JSON(map[string]any{"data": data, "meta": map[string]any{
		"current_page": page.CurrentPage(), "last_page": page.LastPage(), "per_page": page.PerPage(), "total": page.Total(),
	}})
}

func Show(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	hardware, err := model.FromRoute[models.Hardware](r, "hardware")
	if err != nil {
		return web.Fail(err)
	}
	audit, err := model.FromRoute[models.HardwareAudit](r, "audit")
	if err != nil {
		return web.Fail(err)
	}
	if audit.HardwareID != hardware.ID {
		return web.JSON(map[string]string{"message": "Audit not found for this hardware."}).WithStatus(http.StatusNotFound)
	}
	users, err := loadUsers(r, []models.HardwareAudit{audit})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": present(audit, users, true)})
}

func Export(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	hardware, err := model.FromRoute[models.Hardware](r, "hardware")
	if err != nil {
		return web.Fail(err)
	}
	filters, validationResponse := queryFilters(r)
	if validationResponse != nil {
		return validationResponse
	}
	format := strings.ToLower(filters.Format)
	if format == "" {
		format = "xlsx"
	}
	if format != "csv" && format != "xlsx" {
		return web.Invalid("format", "The format field must be one of: xlsx, csv.")
	}
	query := filteredQuery(hardware.ID, filters).OrderByDesc("created_at").OrderBy("id")
	filename := fmt.Sprintf("hardware-%s-audits-%s.%s", safeFilename(hardware.PCName), date.Now(r).Format("20060102-150405"), format)
	response := web.StreamDownload(filename, func(w io.Writer) error {
		if format == "csv" {
			writer := csv.NewWriter(w)
			if err := writer.Write(headings); err != nil {
				return err
			}
			if err := writeExportRows(r, query, func(row []string) error {
				escaped := make([]string, len(row))
				for i, cell := range row {
					escaped[i] = csvSafe(cell)
				}
				return writer.Write(escaped)
			}); err != nil {
				return err
			}
			writer.Flush()
			return writer.Error()
		}
		return writeXLSX(w, func(writeRow func([]string) error) error {
			return writeExportRows(r, query, writeRow)
		})
	})
	if format == "xlsx" {
		return response.WithHeader("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	}
	return response.WithHeader("Content-Type", "text/csv; charset=utf-8")
}

func Rollback(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	hardware, err := model.FromRoute[models.Hardware](r, "hardware")
	if err != nil {
		return web.Fail(err)
	}
	audit, err := model.FromRoute[models.HardwareAudit](r, "audit")
	if err != nil {
		return web.Fail(err)
	}
	if audit.HardwareID != hardware.ID {
		return web.JSON(map[string]string{"message": "Audit not found for this hardware."}).WithStatus(http.StatusNotFound)
	}
	form, err := r.Validate[RollbackRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if !actions.IsHardwareAuditField(form.Field) {
		return web.Invalid("field", "The selected field is not auditable.")
	}
	if audit.Changes == nil || len(audit.Changes.V) == 0 {
		return unprocessable("No changes to rollback.")
	}
	if audit.Action == "created" {
		return unprocessable("Cannot roll back a \"created\" audit: there is no previous value to restore.")
	}
	var entry *models.HardwareAuditChange
	for i := range audit.Changes.V {
		if audit.Changes.V[i].Field == form.Field {
			entry = &audit.Changes.V[i]
			break
		}
	}
	if entry == nil {
		return unprocessable("Field not found in audit record.")
	}
	value, err := actions.ParseHardwareAuditValue(form.Field, entry.Old)
	if err != nil {
		return unprocessable("Audit value cannot be restored for this field.")
	}
	outcome := "ok"
	err = db.Transaction(r, func(ctx context.Context) error {
		rows, err := model.Query[models.Hardware]().WhereEq("id", hardware.ID).LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			outcome = "missing"
			return nil
		}
		current := rows[0]
		if audit.Action != "bulk_delete" {
			actual := actions.DisplayHardwareValue(actions.HardwareSnapshot(current)[form.Field])
			if actual != actions.UnescapeHardwareValue(entry.New) {
				outcome = "stale"
				return nil
			}
		}
		_, err = db.Table("hardwares").WhereEq("id", current.ID).Update(ctx, db.Values{form.Field: value, "updated_at": date.Now(ctx)})
		if err != nil {
			return err
		}
		if err := actions.RecordHardwareAudit(ctx, current.ID, actorID(r), "rollback", "api", actions.HardwareAuditRollbackChanges(form.Field, entry.Old, entry.New)); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		if db.FailureOf(err) == db.ForeignKeyViolation {
			return web.Invalid("field", "The person in this audit no longer exists.")
		}
		return web.Fail(err)
	}
	if outcome != "ok" {
		message := "Hardware record no longer exists."
		if outcome == "stale" {
			message = fmt.Sprintf("Field '%s' has changed since this audit entry; rollback refused.", form.Field)
		}
		return unprocessable(message)
	}
	return web.JSON(map[string]any{"success": true, "data": map[string]any{"field": form.Field, "restored_value": entry.Old}})
}

func RestoreRecord(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	audit, err := model.FromRoute[models.HardwareAudit](r, "audit")
	if err != nil {
		return web.Fail(err)
	}
	if audit.Action != "created" {
		return unprocessable("Only \"created\" audits can be used to restore a record.")
	}
	if audit.Changes == nil || len(audit.Changes.V) == 0 {
		return unprocessable("No change data in audit to restore from.")
	}
	values, err := actions.HardwareAuditRestoreValues(audit.Changes.V)
	if err != nil {
		return unprocessable("No field data found to restore.")
	}
	exists, err := db.Table("hardwares").WhereEq("id", audit.HardwareID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return unprocessable("This hardware record still exists — use rollback instead.")
	}
	outcome := "ok"
	err = db.Transaction(r, func(ctx context.Context) error {
		exists, err := db.Table("hardwares").WhereEq("id", audit.HardwareID).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			outcome = "exists"
			return nil
		}
		values["id"] = audit.HardwareID
		now := date.Now(ctx)
		values["created_at"], values["updated_at"] = now, now
		if err := db.Table("hardwares").Insert(ctx, values); err != nil {
			return err
		}
		seq, err := db.SelectOne[string](ctx, "SELECT pg_get_serial_sequence('hardwares','id')")
		if err != nil {
			return err
		}
		if seq != "" {
			if _, err := db.SelectOne[int64](ctx, "SELECT setval(?, (SELECT MAX(id) FROM hardwares))", seq); err != nil {
				return err
			}
		}
		changes := audit.Changes.V
		if err := actions.RecordHardwareAudit(ctx, audit.HardwareID, actorID(r), "created", "api", changes); err != nil {
			return err
		}
		rollback := make([]models.HardwareAuditChange, 0, len(changes))
		for _, change := range changes {
			rollback = append(rollback, models.HardwareAuditChange{Field: change.Field, Old: "حذف شده", New: change.New})
		}
		return actions.RecordHardwareAudit(ctx, audit.HardwareID, actorID(r), "rollback", "api", rollback)
	})
	if err != nil {
		if db.FailureOf(err) == db.ForeignKeyViolation {
			return web.Invalid("n_code", "The person in this audit no longer exists.")
		}
		if db.FailureOf(err) == db.UniqueViolation {
			return unprocessable("This hardware record still exists — use rollback instead.")
		}
		return web.Fail(err)
	}
	if outcome == "exists" {
		return unprocessable("This hardware record still exists — use rollback instead.")
	}
	return web.JSON(map[string]any{"success": true, "data": map[string]any{"hardware_id": audit.HardwareID}})
}

func authorize(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageHardware()); err != nil {
		return web.Fail(err)
	}
	return nil
}

func actorID(r *web.Request) *int64 {
	user := models.CurrentUser(r)
	if user == nil {
		return nil
	}
	id := user.ID
	return &id
}
func unprocessable(message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(http.StatusUnprocessableEntity)
}

func queryFilters(r *web.Request) (QueryFilters, *web.Response) {
	var filters QueryFilters
	if err := r.QueryInto(&filters); err != nil {
		return filters, web.Fail(err)
	}
	if filters.UserID != "" {
		id, err := strconv.ParseInt(filters.UserID, 10, 64)
		if err != nil || id < 1 {
			return filters, web.Invalid("user_id", "The user_id field must be a positive integer.")
		}
	}
	for key, value := range map[string]string{"date_from": filters.DateFrom, "date_to": filters.DateTo} {
		if value != "" {
			if _, err := parseDate(value); err != nil {
				return filters, web.Invalid(key, "The field must be a valid date.")
			}
		}
	}
	return filters, nil
}

func pageSize(raw string) (int, error) {
	if raw == "" {
		return defaultPerPage, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > maxPerPage {
		return 0, fmt.Errorf("bad page size")
	}
	return n, nil
}

func parseDate(raw string) (time.Time, error) {
	for _, layout := range []string{"2006-01-02", "06-01-02", time.RFC3339, "2006-01-02 15:04:05"} {
		if parsed, err := time.Parse(layout, raw); err == nil {
			return parsed.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid date")
}

func filteredQuery(hardwareID int64, f QueryFilters) *model.Builder[models.HardwareAudit] {
	q := model.Query[models.HardwareAudit]().WhereEq("hardware_id", hardwareID)
	if f.Field != "" {
		q = q.WhereRaw("EXISTS (SELECT 1 FROM json_array_elements(changes) AS audit_change WHERE audit_change->>'field' = ?)", f.Field)
	}
	if f.UserID != "" {
		id, _ := strconv.ParseInt(f.UserID, 10, 64)
		q = q.WhereEq("user_id", id)
	}
	if f.Action != "" {
		q = q.WhereEq("action", f.Action)
	}
	if f.Source != "" {
		q = q.WhereEq("source", f.Source)
	}
	if f.DateFrom != "" {
		d, _ := parseDate(f.DateFrom)
		q = q.WhereRaw("created_at >= ?", d)
	}
	if f.DateTo != "" {
		d, _ := parseDate(f.DateTo)
		day := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1)
		q = q.WhereRaw("created_at < ?", day)
	}
	return q
}

func writeExportRows(ctx context.Context, query *model.Builder[models.HardwareAudit], writeRow func([]string) error) error {
	for audits, err := range query.Chunk(ctx, 500) {
		if err != nil {
			return err
		}
		users, err := loadUsers(ctx, audits)
		if err != nil {
			return err
		}
		for _, audit := range audits {
			if err := writeRow(auditExportRow(audit, users)); err != nil {
				return err
			}
		}
	}
	return nil
}

func auditExportRow(audit models.HardwareAudit, users map[int64]models.User) []string {
	userCode, userName := "", ""
	if audit.UserID != nil {
		if user, ok := users[*audit.UserID]; ok {
			if user.NationalID != nil {
				userCode = *user.NationalID
			}
			userName = user.Name
		}
	}
	changes := ""
	if audit.Changes != nil {
		parts := make([]string, 0, len(audit.Changes.V))
		for _, change := range audit.Changes.V {
			parts = append(parts, change.Field+": "+change.Old+" → "+change.New)
		}
		changes = strings.Join(parts, " | ")
	}
	return []string{strconv.FormatInt(audit.ID, 10), actionLabel(audit.Action), sourceLabel(audit.Source), changes, audit.CreatedAt.Format(time.RFC3339), "", userCode, userName}
}

func loadUsers(ctx context.Context, audits []models.HardwareAudit) (map[int64]models.User, error) {
	ids := make([]int64, 0, len(audits))
	seen := map[int64]bool{}
	for _, audit := range audits {
		if audit.UserID != nil && !seen[*audit.UserID] {
			ids = append(ids, *audit.UserID)
			seen[*audit.UserID] = true
		}
	}
	result := map[int64]models.User{}
	if len(ids) == 0 {
		return result, nil
	}
	users, err := model.Query[models.User]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, user := range users {
		result[user.ID] = user
	}
	return result, nil
}

func present(a models.HardwareAudit, users map[int64]models.User, full bool) map[string]any {
	var user any
	if a.UserID != nil {
		if u, ok := users[*a.UserID]; ok {
			user = map[string]any{"id": u.ID, "n_code": u.NationalID, "name": u.Name}
		}
	}
	var changes any
	if a.Changes != nil {
		changes = a.Changes.V
	}
	result := map[string]any{"id": a.ID, "action": a.Action, "action_label": actionLabel(a.Action), "source": a.Source, "source_label": sourceLabel(a.Source), "changes": changes, "created_at": a.CreatedAt.Format(time.RFC3339), "created_at_jalali": nil, "user": user}
	if full {
		diff := []string{}
		if a.Changes != nil {
			for _, c := range a.Changes.V {
				diff = append(diff, fmt.Sprintf("فیلد %s: از %s به %s تغییر یافت.", c.Field, c.Old, c.New))
			}
		}
		result["diff_summary"] = diff
	}
	return result
}

func actionLabel(v string) string {
	switch v {
	case "created":
		return "ایجاد"
	case "updated":
		return "بروزرسانی"
	case "deleted":
		return "حذف"
	case "bulk_mark":
		return "علامت‌گذاری گروهی"
	case "bulk_delete":
		return "حذف گروهی"
	case "force_deleted":
		return "حذف اجباری"
	case "rollback":
		return "بازگردانی"
	default:
		return v
	}
}
func sourceLabel(v string) string {
	switch v {
	case "web":
		return "وب"
	case "api":
		return "API"
	case "import":
		return "ایمپورت"
	case "bulk":
		return "عملیات گروهی"
	default:
		return v
	}
}
func csvSafe(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

func safeFilename(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-' || r == '_' || r == '.' {
			return r
		}
		return '-'
	}, value)
}

func writeXLSX(w io.Writer, writeRows func(func([]string) error) error) error {
	zw := zip.NewWriter(w)
	files := map[string]string{
		"[Content_Types].xml":        `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`,
		"_rels/.rels":                `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"xl/workbook.xml":            `<?xml version="1.0" encoding="UTF-8"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="تاریخچه" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
	}
	for name, data := range files {
		file, err := zw.Create(name)
		if err != nil {
			return err
		}
		if _, err = io.WriteString(file, data); err != nil {
			return err
		}
	}
	sheet, err := zw.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		return err
	}
	if _, err := io.WriteString(sheet, `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`); err != nil {
		return err
	}
	rowNumber := 0
	writeRow := func(row []string) error {
		rowNumber++
		if _, err := fmt.Fprintf(sheet, `<row r="%d">`, rowNumber); err != nil {
			return err
		}
		for column, value := range row {
			var escaped bytes.Buffer
			if err := xml.EscapeText(&escaped, []byte(value)); err != nil {
				return err
			}
			ref := fmt.Sprintf("%s%d", excelColumn(column+1), rowNumber)
			if _, err := fmt.Fprintf(sheet, `<c r="%s" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, escaped.String()); err != nil {
				return err
			}
		}
		_, err := io.WriteString(sheet, `</row>`)
		return err
	}
	if err := writeRow(headings); err != nil {
		_ = zw.Close()
		return err
	}
	if err := writeRows(writeRow); err != nil {
		_ = zw.Close()
		return err
	}
	if _, err := io.WriteString(sheet, `</sheetData></worksheet>`); err != nil {
		_ = zw.Close()
		return err
	}
	return zw.Close()
}

func excelColumn(n int) string {
	out := ""
	for n > 0 {
		n--
		out = string(rune('A'+n%26)) + out
		n /= 26
	}
	return out
}
