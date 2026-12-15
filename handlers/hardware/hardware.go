package hardware

import (
	"context"
	"errors"
	"strconv"
	"strings"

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

const defaultPerPage = 10

var sortableColumns = map[string]bool{
	"id": true, "n_code": true, "pc_name": true, "type": true, "os": true,
	"created_at": true, "shutdown": true, "mark": true, "ip_valid": true,
	"ip_local": true, "mac": true, "cpu": true, "ram": true, "hdd": true,
}

type Filters struct {
	Search   string `json:"search"`
	Type     string `json:"type"`
	OS       string `json:"os"`
	CPU      string `json:"cpu"`
	RAM      string `json:"ram"`
	HDD      string `json:"hdd"`
	Shutdown string `json:"shutdown"`
	NetType  string `json:"net_type"`
	Mark     string `json:"mark"`
	Person   string `json:"person"`
	Unit     string `json:"unit"`
	Semat    string `json:"semat"`
	SortBy   string `json:"sort_by"`
	SortDir  string `json:"sort_dir"`
	PerPage  string `json:"per_page"`
}

type StoreHardware struct {
	NCode       string     `json:"n_code"`
	PCName      string     `json:"pc_name"`
	Type        *string    `json:"type"`
	OS          *string    `json:"os"`
	IPValid     *string    `json:"ip_valid"`
	IPLocal     *string    `json:"ip_local"`
	MAC         *string    `json:"mac"`
	NetType     *string    `json:"net_type"`
	Switch      *string    `json:"switch"`
	Port        *string    `json:"port"`
	VLAN        *string    `json:"vlan"`
	Motherboard *string    `json:"motherboard"`
	CPU         *string    `json:"cpu"`
	RAM         *string    `json:"ram"`
	HDD         *string    `json:"hdd"`
	Comments    *string    `json:"comments"`
	Mark        *bool      `json:"mark"`
	CleanAt     *date.Date `json:"clean_at"`
}

func (f *StoreHardware) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NCode, rule.Required, rule.Size(10)),
		rule.Field(&f.PCName, rule.Required, rule.Max(255)),
		rule.Field(&f.Type, rule.Max(50)),
		rule.Field(&f.OS, rule.Max(100)),
		rule.Field(&f.IPValid, rule.Max(45)),
		rule.Field(&f.IPLocal, rule.Max(45)),
		rule.Field(&f.MAC, rule.Max(17)),
		rule.Field(&f.NetType, rule.Max(50)),
		rule.Field(&f.Switch, rule.Max(100)),
		rule.Field(&f.Port, rule.Max(50)),
		rule.Field(&f.VLAN, rule.Max(50)),
		rule.Field(&f.Motherboard, rule.Max(100)),
		rule.Field(&f.CPU, rule.Max(100)),
		rule.Field(&f.RAM, rule.Max(50)),
		rule.Field(&f.HDD, rule.Max(100)),
		rule.Field(&f.Comments, rule.Max(20000)),
		rule.Field(&f.Mark, rule.Boolean),
		rule.Field(&f.CleanAt, rule.Date),
	)
}

type UpdateHardware struct {
	NCode       validation.Sometimes[string]     `json:"n_code"`
	PCName      validation.Sometimes[string]     `json:"pc_name"`
	Type        validation.Sometimes[*string]    `json:"type"`
	OS          validation.Sometimes[*string]    `json:"os"`
	IPValid     validation.Sometimes[*string]    `json:"ip_valid"`
	IPLocal     validation.Sometimes[*string]    `json:"ip_local"`
	MAC         validation.Sometimes[*string]    `json:"mac"`
	NetType     validation.Sometimes[*string]    `json:"net_type"`
	Switch      validation.Sometimes[*string]    `json:"switch"`
	Port        validation.Sometimes[*string]    `json:"port"`
	VLAN        validation.Sometimes[*string]    `json:"vlan"`
	Motherboard validation.Sometimes[*string]    `json:"motherboard"`
	CPU         validation.Sometimes[*string]    `json:"cpu"`
	RAM         validation.Sometimes[*string]    `json:"ram"`
	HDD         validation.Sometimes[*string]    `json:"hdd"`
	Comments    validation.Sometimes[*string]    `json:"comments"`
	Shutdown    validation.Sometimes[*bool]      `json:"shutdown"`
	Mark        validation.Sometimes[*bool]      `json:"mark"`
	CleanAt     validation.Sometimes[*date.Date] `json:"clean_at"`
}

func (f *UpdateHardware) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NCode, rule.Required, rule.Size(10)),
		rule.Field(&f.PCName, rule.Required, rule.Max(255)),
		rule.Field(&f.Type, rule.Max(50)),
		rule.Field(&f.OS, rule.Max(100)),
		rule.Field(&f.IPValid, rule.Max(45)),
		rule.Field(&f.IPLocal, rule.Max(45)),
		rule.Field(&f.MAC, rule.Max(17)),
		rule.Field(&f.NetType, rule.Max(50)),
		rule.Field(&f.Switch, rule.Max(100)),
		rule.Field(&f.Port, rule.Max(50)),
		rule.Field(&f.VLAN, rule.Max(50)),
		rule.Field(&f.Motherboard, rule.Max(100)),
		rule.Field(&f.CPU, rule.Max(100)),
		rule.Field(&f.RAM, rule.Max(50)),
		rule.Field(&f.HDD, rule.Max(100)),
		rule.Field(&f.Comments, rule.Max(20000)),
		rule.Field(&f.Shutdown, rule.Boolean),
		rule.Field(&f.Mark, rule.Boolean),
		rule.Field(&f.CleanAt, rule.Date),
	)
}

type BulkMarkRequest struct {
	IDs  []int64 `json:"ids"`
	Mark *bool   `json:"mark"`
}

func (f *BulkMarkRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IDs, rule.Required, rule.Min(1), rule.Max(500), rule.Each(rule.Min(1), rule.Distinct)),
		rule.Field(&f.Mark, rule.Required, rule.Boolean),
	)
}

type BulkDeleteRequest struct {
	IDs []int64 `json:"ids"`
}

func (f *BulkDeleteRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IDs, rule.Required, rule.Min(1), rule.Max(500), rule.Each(rule.Min(1), rule.Distinct)),
	)
}

type HardwareView struct {
	models.Hardware
	Person *HardwarePerson `json:"person"`
}

type HardwarePerson struct {
	ID    int64         `json:"id"`
	NCode string        `json:"n_code"`
	FName string        `json:"f_name"`
	LName string        `json:"l_name"`
	UID   int64         `json:"u_id"`
	Unit  *HardwareUnit `json:"unit"`
}

type HardwareUnit struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Index(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}

	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	if filters.Semat != "" {
		return web.Invalid("semat", "This filter is not available in the current API pilot.")
	}

	perPage := defaultPerPage
	if filters.PerPage != "" {
		value, err := strconv.Atoi(filters.PerPage)
		if err != nil || value < 1 || value > 100 {
			return web.Invalid("per_page", "The per_page field must be between 1 and 100.")
		}
		perPage = value
	}

	query := model.Query[models.Hardware]().
		Join("persons", "hardwares.n_code", "=", "persons.n_code").
		Join("units", "persons.u_id", "=", "units.id")
	if filters.Search != "" {
		term := "%" + filters.Search + "%"
		columns := []string{"hardwares.pc_name", "hardwares.n_code", "hardwares.ip_valid", "hardwares.ip_local", "hardwares.mac", "hardwares.comments"}
		query = query.WhereGroup(func(q *model.Builder[models.Hardware]) *model.Builder[models.Hardware] {
			q = q.WhereRaw("LOWER("+columns[0]+") LIKE LOWER(?)", term)
			for _, column := range columns[1:] {
				q = q.OrWhereRaw("LOWER("+column+") LIKE LOWER(?)", term)
			}
			q = q.OrWhereRaw("LOWER(persons.n_code) LIKE LOWER(?)", term).
				OrWhereRaw("LOWER(persons.f_name) LIKE LOWER(?)", term).
				OrWhereRaw("LOWER(persons.l_name) LIKE LOWER(?)", term)
			return q
		})
	}

	for column, value := range map[string]string{
		"hardwares.type":     filters.Type,
		"hardwares.os":       filters.OS,
		"hardwares.cpu":      filters.CPU,
		"hardwares.ram":      filters.RAM,
		"hardwares.hdd":      filters.HDD,
		"hardwares.net_type": filters.NetType,
	} {
		if value != "" {
			query = query.WhereRaw("LOWER("+column+") LIKE LOWER(?)", "%"+value+"%")
		}
	}
	if filters.Person != "" {
		term := "%" + filters.Person + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Hardware]) *model.Builder[models.Hardware] {
			return q.WhereRaw("LOWER(persons.n_code) LIKE LOWER(?)", term).
				OrWhereRaw("LOWER(persons.f_name) LIKE LOWER(?)", term).
				OrWhereRaw("LOWER(persons.l_name) LIKE LOWER(?)", term)
		})
	}
	if filters.Unit != "" {
		query = query.WhereRaw("LOWER(units.name) LIKE LOWER(?)", "%"+filters.Unit+"%")
	}
	if filters.Shutdown != "" {
		value, ok := parseBoolean(filters.Shutdown)
		if !ok {
			return web.Invalid("shutdown", "The shutdown filter must be true, false, 1 or 0.")
		}
		query = query.WhereEq("shutdown", value)
	}
	if filters.Mark != "" {
		value, ok := parseBoolean(filters.Mark)
		if !ok {
			return web.Invalid("mark", "The mark filter must be true, false, 1 or 0.")
		}
		query = query.WhereEq("mark", value)
	}

	sortBy := filters.SortBy
	if !sortableColumns[sortBy] {
		sortBy = "id"
	}
	sortDir := strings.ToLower(filters.SortDir)
	if sortDir != "asc" && sortDir != "desc" {
		sortDir = "desc"
	}
	if sortDir == "asc" {
		query = query.OrderBy(sortBy)
	} else {
		query = query.OrderByDesc(sortBy)
	}

	page, err := query.Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	views, err := buildViews(r, page.Items())
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page.WithQueryString().Map(func(item models.Hardware) HardwareView {
		return views[item.ID]
	}))
}

func Show(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	hardware, err := model.FromRoute[models.Hardware](r, "hardware")
	if err != nil {
		return web.Fail(err)
	}
	views, err := buildViews(r, []models.Hardware{hardware})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true, "data": views[hardware.ID]})
}

func Stats(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	total, err := db.Table("hardwares").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	down, err := db.Table("hardwares").WhereEq("shutdown", true).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	type typeCount struct {
		Type  *string `db:"type"`
		Count int64   `db:"count"`
	}
	groups, err := db.Table("hardwares").Select("type").SelectRaw("count(*) as count").GroupBy("type").Get[typeCount](r)
	if err != nil {
		return web.Fail(err)
	}
	byType := make(map[string]int64, len(groups))
	for _, group := range groups {
		key := ""
		if group.Type != nil {
			key = *group.Type
		}
		byType[key] = group.Count
	}
	return web.JSON(map[string]any{"success": true, "data": map[string]any{
		"total": total, "by_type": byType, "shutdown": down,
	}})
}

func Store(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	form, err := r.Validate[StoreHardware]()
	if err != nil {
		return web.Fail(err)
	}
	exists, err := db.Table("persons").WhereEq("n_code", form.NCode).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		return web.Invalid("n_code", "The selected person does not exist.")
	}
	hardware := models.Hardware{
		NCode: form.NCode, PCName: form.PCName, Type: form.Type, OS: form.OS,
		IPValid: form.IPValid, IPLocal: form.IPLocal, MAC: form.MAC, NetType: form.NetType,
		Switch: form.Switch, Port: form.Port, Shutdown: true, VLAN: form.VLAN,
		Motherboard: form.Motherboard, CPU: form.CPU, RAM: form.RAM, HDD: form.HDD,
		Comments: form.Comments, CleanAt: form.CleanAt,
	}
	if form.Mark != nil {
		hardware.Mark = *form.Mark
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &hardware); err != nil {
			return err
		}
		return actions.RecordHardwareAudit(ctx, hardware.ID, auditUserID(r), "created", "api", actions.HardwareAuditCreatedChanges(hardware))
	})
	if err != nil {
		if db.FailureOf(err) == db.ForeignKeyViolation {
			return web.Invalid("n_code", "The selected person does not exist.")
		}
		return web.Fail(err)
	}
	views, err := buildViews(r, []models.Hardware{hardware})
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"success": true, "data": views[hardware.ID]})
}

func Update(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	hardware, err := model.FromRoute[models.Hardware](r, "hardware")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateHardware]()
	if err != nil {
		return web.Fail(err)
	}
	if nCode, present := form.NCode.Get(); present {
		exists, err := db.Table("persons").WhereEq("n_code", nCode).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !exists {
			return web.Invalid("n_code", "The selected person does not exist.")
		}
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		current, err := model.Query[models.Hardware]().WhereEq("id", hardware.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		before := current
		if err := model.Update(ctx, &current, db.Values{
			"n_code": form.NCode, "pc_name": form.PCName, "type": form.Type, "os": form.OS,
			"ip_valid": form.IPValid, "ip_local": form.IPLocal, "mac": form.MAC, "net_type": form.NetType,
			"switch": form.Switch, "port": form.Port, "vlan": form.VLAN, "motherboard": form.Motherboard,
			"cpu": form.CPU, "ram": form.RAM, "hdd": form.HDD, "comments": form.Comments,
			"shutdown": form.Shutdown, "mark": form.Mark, "clean_at": form.CleanAt,
		}); err != nil {
			return err
		}
		hardware = current
		changes := actions.HardwareAuditUpdatedChanges(before, current)
		if len(changes) == 0 {
			return nil
		}
		return actions.RecordHardwareAudit(ctx, current.ID, auditUserID(r), "updated", "api", changes)
	})
	if err != nil {
		if db.FailureOf(err) == db.ForeignKeyViolation {
			return web.Invalid("n_code", "The selected person does not exist.")
		}
		return web.Fail(err)
	}
	views, err := buildViews(r, []models.Hardware{hardware})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true, "data": views[hardware.ID]})
}

func Destroy(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	hardware, err := model.FromRoute[models.Hardware](r, "hardware")
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		current, err := model.Query[models.Hardware]().WhereEq("id", hardware.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if err := actions.RecordHardwareAudit(ctx, current.ID, auditUserID(r), "deleted", "api", nil); err != nil {
			return err
		}
		return model.Delete(ctx, &current)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true, "message": "Hardware deleted."})
}

func BulkMark(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	form, err := r.Validate[BulkMarkRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if err := mutateBulk(r, form.IDs, db.Values{"mark": *form.Mark}, false); err != nil {
		if errors.Is(err, errHardwareSelection) {
			return web.Invalid("ids", "Every hardware ID must identify a record with an existing person and unit.")
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true, "message": "Hardware marks updated.", "count": len(form.IDs)})
}

func BulkDelete(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	form, err := r.Validate[BulkDeleteRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if err := mutateBulk(r, form.IDs, nil, true); err != nil {
		if errors.Is(err, errHardwareSelection) {
			return web.Invalid("ids", "Every hardware ID must identify a record with an existing person and unit.")
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true, "message": "Hardware deleted.", "count": len(form.IDs)})
}

var errHardwareSelection = errors.New("hardware selection is incomplete")

func mutateBulk(r *web.Request, ids []int64, values db.Values, remove bool) error {
	return db.Transaction(r, func(ctx context.Context) error {
		rows, err := model.Query[models.Hardware]().
			Join("persons", "hardwares.n_code", "=", "persons.n_code").
			Join("units", "persons.u_id", "=", "units.id").
			WhereIn("id", ids).
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return err
		}
		if len(rows) != len(ids) {
			return errHardwareSelection
		}
		for _, row := range rows {
			if remove {
				changes := make([]models.HardwareAuditChange, 0)
				for field, value := range actions.HardwareSnapshot(row) {
					if field == "" || value == nil || actions.DisplayHardwareValue(value) == "—" {
						continue
					}
					changes = append(changes, models.HardwareAuditChange{Field: field, Old: actions.StoredHardwareValue(value), New: "حذف شده"})
				}
				if err := actions.RecordHardwareAudit(ctx, row.ID, auditUserID(r), "bulk_delete", "bulk", changes); err != nil {
					return err
				}
				continue
			}
			newMark := values["mark"].(bool)
			if row.Mark == newMark {
				continue
			}
			old := "خیر"
			if row.Mark {
				old = "بله"
			}
			newValue := "خیر"
			if newMark {
				newValue = "بله"
			}
			change := []models.HardwareAuditChange{{Field: "mark", Old: old, New: newValue}}
			if err := actions.RecordHardwareAudit(ctx, row.ID, auditUserID(r), "bulk_mark", "bulk", change); err != nil {
				return err
			}
		}
		if remove {
			_, err := db.Table("hardwares").WhereIn("id", ids).Delete(ctx)
			return err
		}
		_, err = model.Query[models.Hardware]().WhereIn("id", ids).Update(ctx, values)
		return err
	})
}

func buildViews(r *web.Request, hardware []models.Hardware) (map[int64]HardwareView, error) {
	views := make(map[int64]HardwareView, len(hardware))
	if len(hardware) == 0 {
		return views, nil
	}
	codes := make([]string, 0, len(hardware))
	seenCodes := make(map[string]bool, len(hardware))
	for _, row := range hardware {
		views[row.ID] = HardwareView{Hardware: row}
		if !seenCodes[row.NCode] {
			seenCodes[row.NCode] = true
			codes = append(codes, row.NCode)
		}
	}
	people, err := model.Query[models.Person]().WhereIn("n_code", codes).Get(r)
	if err != nil {
		return nil, err
	}
	unitIDs := make([]int64, 0, len(people))
	seenUnits := make(map[int64]bool, len(people))
	for _, person := range people {
		if !seenUnits[person.UID] {
			seenUnits[person.UID] = true
			unitIDs = append(unitIDs, person.UID)
		}
	}
	units, err := model.Query[models.Unit]().WhereIn("id", unitIDs).Get(r)
	if err != nil {
		return nil, err
	}
	unitByID := make(map[int64]HardwareUnit, len(units))
	for _, unit := range units {
		unitByID[unit.ID] = HardwareUnit{ID: unit.ID, Name: unit.Name}
	}
	personByCode := make(map[string]HardwarePerson, len(people))
	for _, person := range people {
		p := HardwarePerson{ID: person.ID, NCode: person.NCode, FName: person.FName, LName: person.LName, UID: person.UID}
		if unit, ok := unitByID[person.UID]; ok {
			p.Unit = &unit
		}
		personByCode[person.NCode] = p
	}
	for _, row := range hardware {
		view := views[row.ID]
		if person, ok := personByCode[row.NCode]; ok {
			p := person
			view.Person = &p
		}
		views[row.ID] = view
	}
	return views, nil
}

func parseBoolean(value string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true":
		return true, true
	case "0", "false":
		return false, true
	default:
		return false, false
	}
}

func authorize(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageHardware()); err != nil {
		return web.Fail(err)
	}
	return nil
}

func auditUserID(r *web.Request) *int64 {
	user := models.CurrentUser(r)
	if user == nil {
		return nil
	}
	id := user.ID
	return &id
}
