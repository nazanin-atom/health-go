package hr

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100
	defaultMonths  = 12
	maxMonths      = 24
	maxTreeDepth   = 100
)

type PersonnelFilters struct {
	Search      string `json:"search"`
	UnitID      string `json:"unit_id"`
	SematID     string `json:"semat_id"`
	TahsilID    string `json:"tahsil_id"`
	EstekhdamID string `json:"estekhdam_id"`
	RadifID     string `json:"radif_id"`
	Status      string `json:"status"`
	PerPage     string `json:"per_page"`
}

type MonthsFilter struct {
	Months string `json:"months"`
}

type ExpandableFilter struct {
	InitialLimit string `json:"initial_limit"`
}

type personnelResource struct {
	ID        int64        `json:"id"`
	NCode     string       `json:"n_code"`
	FName     string       `json:"f_name"`
	LName     string       `json:"l_name"`
	UID       int64        `json:"u_id"`
	Status    string       `json:"status"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	Unit      *unitSummary `json:"unit"`
}

type unitSummary struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type unitCount struct {
	UnitID int64 `json:"unit_id"`
	Count  int64 `json:"count"`
}

type unitLabelCount struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type monthCount struct {
	MonthStart time.Time `json:"month_start"`
	Count      int64     `json:"count"`
}

type unitFirstStaffedMonth struct {
	UnitID     int64      `json:"unit_id"`
	MonthStart *time.Time `json:"month_start"`
}

type monthPoint struct {
	Month string `json:"month"`
	Count int64  `json:"count"`
}

type treeNode struct {
	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	ParentID       *int64     `json:"parent_id"`
	PersonnelCount int64      `json:"personnel_count"`
	Children       []treeNode `json:"children"`
}

type subtreeNode struct {
	ID             int64         `json:"id"`
	Name           string        `json:"name"`
	ParentID       *int64        `json:"parent_id"`
	UnitType       *string       `json:"unit_type"`
	PersonnelCount int64         `json:"personnel_count"`
	HasChildren    bool          `json:"has_children"`
	Children       []subtreeNode `json:"children"`
}

func OrgChart(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}

	units, counts, err := unitsWithPersonnelCounts(r)
	if err != nil {
		return web.Fail(err)
	}
	byID := make(map[int64]models.Unit, len(units))
	children := make(map[int64][]models.Unit)
	roots := make([]models.Unit, 0)
	for _, unit := range units {
		byID[unit.ID] = unit
	}
	for _, unit := range units {
		if unit.ParentID != nil {
			if _, parentInScope := byID[*unit.ParentID]; parentInScope {
				children[*unit.ParentID] = append(children[*unit.ParentID], unit)
				continue
			}
		}
		roots = append(roots, unit)
	}

	var format func(models.Unit, map[int64]bool, int) treeNode
	format = func(unit models.Unit, visited map[int64]bool, depth int) treeNode {
		node := treeNode{
			ID:             unit.ID,
			Name:           unit.Name,
			ParentID:       unit.ParentID,
			PersonnelCount: counts[unit.ID],
			Children:       make([]treeNode, 0),
		}
		for _, child := range children[unit.ID] {
			if visited[child.ID] || depth+1 >= maxTreeDepth {
				continue
			}
			next := cloneVisited(visited)
			next[child.ID] = true
			node.Children = append(node.Children, format(child, next, depth+1))
		}
		return node
	}

	tree := make([]treeNode, 0, len(roots))
	for _, root := range roots {
		tree = append(tree, format(root, map[int64]bool{root.ID: true}, 0))
	}
	return web.JSON(map[string]any{"data": tree})
}

func OrgChartExpandable(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}

	filters, err := r.Query[ExpandableFilter]()
	if err != nil {
		return web.Fail(err)
	}
	limit := 20
	if filters.InitialLimit != "" {
		limit, err = strconv.Atoi(filters.InitialLimit)
		if err != nil || limit < 1 || limit > maxPerPage {
			return web.Invalid("initial_limit", "The initial_limit field must be between 1 and 100.")
		}
	}

	units, counts, err := unitsWithPersonnelCounts(r)
	if err != nil {
		return web.Fail(err)
	}
	byID := make(map[int64]models.Unit, len(units))
	children := make(map[int64]bool, len(units))
	for _, unit := range units {
		byID[unit.ID] = unit
		if unit.ParentID != nil {
			children[*unit.ParentID] = true
		}
	}
	roots := make([]map[string]any, 0, limit)
	for _, unit := range units {
		if unit.ParentID != nil {
			if _, parentExists := byID[*unit.ParentID]; parentExists {
				continue
			}
		}
		roots = append(roots, map[string]any{
			"id":              unit.ID,
			"name":            unit.Name,
			"parent_id":       unit.ParentID,
			"unit_type":       nil,
			"personnel_count": counts[unit.ID],
			"has_children":    children[unit.ID],
			"level":           1,
		})
		if len(roots) == limit {
			break
		}
	}
	return web.JSON(map[string]any{
		"data": roots,
		"meta": map[string]int{"initial_limit": limit},
	})
}

func OrgChartSubtree(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	unitID, err := strconv.ParseInt(r.PathValue("unitId"), 10, 64)
	if err != nil || unitID < 1 {
		return web.Invalid("unitId", "The unitId field must be a positive integer.")
	}

	units, counts, err := unitsWithPersonnelCounts(r)
	if err != nil {
		return web.Fail(err)
	}
	byID := make(map[int64]models.Unit, len(units))
	children := make(map[int64][]models.Unit)
	for _, unit := range units {
		byID[unit.ID] = unit
	}
	for _, unit := range units {
		if unit.ParentID != nil {
			if _, parentExists := byID[*unit.ParentID]; parentExists {
				children[*unit.ParentID] = append(children[*unit.ParentID], unit)
			}
		}
	}
	root, exists := byID[unitID]
	if !exists {
		return web.Abort(403)
	}

	var format func(models.Unit, map[int64]bool, int) subtreeNode
	format = func(unit models.Unit, visited map[int64]bool, depth int) subtreeNode {
		node := subtreeNode{
			ID:             unit.ID,
			Name:           unit.Name,
			ParentID:       unit.ParentID,
			UnitType:       nil,
			PersonnelCount: counts[unit.ID],
			Children:       make([]subtreeNode, 0),
		}
		for _, child := range children[unit.ID] {
			if visited[child.ID] || depth+1 >= maxTreeDepth {
				continue
			}
			next := cloneVisited(visited)
			next[child.ID] = true
			node.Children = append(node.Children, format(child, next, depth+1))
		}
		node.HasChildren = len(node.Children) > 0
		return node
	}

	result := make([]subtreeNode, 0)
	visited := map[int64]bool{root.ID: true}
	for _, child := range children[root.ID] {
		if visited[child.ID] {
			continue
		}
		next := cloneVisited(visited)
		next[child.ID] = true
		result = append(result, format(child, next, 0))
	}
	return web.JSON(map[string]any{"data": result})
}

func Vacancies(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}

	vacant := model.Query[models.Unit]().WhereDoesntHave[models.Person]("persons", func(q *model.Builder[models.Person]) *model.Builder[models.Person] {
		return q
	})
	total, err := vacant.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	units, err := vacant.OrderBy("name").OrderBy("id").Limit(maxPerPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	data := make([]unitSummaryWithParent, 0, len(units))
	for _, unit := range units {
		data = append(data, unitSummaryWithParent{ID: unit.ID, Name: unit.Name, ParentID: unit.ParentID})
	}
	return web.JSON(map[string]any{
		"data": data,
		"meta": map[string]int{"total": total},
	})
}

type unitSummaryWithParent struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

func Personnel(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	filters, err := r.Query[PersonnelFilters]()
	if err != nil {
		return web.Fail(err)
	}
	for _, unsupported := range []struct {
		name  string
		value string
	}{
		{"semat_id", filters.SematID},
		{"tahsil_id", filters.TahsilID},
		{"estekhdam_id", filters.EstekhdamID},
		{"radif_id", filters.RadifID},
	} {
		if unsupported.value != "" {
			return web.Invalid(unsupported.name, "This filter is not available in the current API pilot.")
		}
	}

	perPage := defaultPerPage
	if filters.PerPage != "" {
		perPage, err = strconv.Atoi(filters.PerPage)
		if err != nil || perPage < 1 || perPage > maxPerPage {
			return web.Invalid("per_page", "The per_page field must be between 1 and 100.")
		}
	}
	query := model.Query[models.Person]().With("unit")
	if filters.Search != "" {
		term := "%" + filters.Search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Person]) *model.Builder[models.Person] {
			return q.WhereLike("n_code", term, false).
				OrWhereLike("f_name", term, false).
				OrWhereLike("l_name", term, false)
		})
	}
	if filters.UnitID != "" {
		unitID, parseErr := strconv.ParseInt(filters.UnitID, 10, 64)
		if parseErr != nil || unitID < 1 {
			return web.Invalid("unit_id", "The unit_id field must be a positive integer.")
		}
		query = query.WhereEq("u_id", unitID)
	}
	if filters.Status != "" {
		switch filters.Status {
		case "active", "inactive", "retired":
			query = query.WhereEq("status", filters.Status)
		default:
			return web.Invalid("status", "The status field must be active, inactive, or retired.")
		}
	}
	page, err := query.OrderBy("n_code").OrderBy("id").Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	data := make([]personnelResource, 0, len(page.Items()))
	for _, person := range page.Items() {
		data = append(data, toPersonnelResource(person))
	}
	return web.JSON(map[string]any{
		"data": data,
		"meta": map[string]int{
			"current_page": page.CurrentPage(),
			"last_page":    page.LastPage(),
			"per_page":     page.PerPage(),
			"total":        page.Total(),
		},
	})
}

func PersonDetail(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	person, err := model.Query[models.Person]().With("unit").WhereEq("n_code", r.PathValue("n_code")).First(r)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return web.Abort(403)
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": toPersonnelResource(person)})
}

func Stats(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	total, err := db.Table("persons").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Table("persons").
		LeftJoin("units", "persons.u_id", "=", "units.id").
		SelectRaw("units.name as name, COUNT(persons.id) as count").
		GroupBy("units.name").
		Get[unitLabelCount](r)
	if err != nil {
		return web.Fail(err)
	}
	byUnit := make(map[string]int64, len(rows))
	for _, row := range rows {
		byUnit[row.Name] += row.Count
	}
	return web.JSON(map[string]any{
		"data": map[string]any{
			"total_personnel": total,
			"by_unit":         byUnit,
		},
		"meta": map[string]any{
			"partial": true,
			"unavailable_dimensions": []string{
				"by_semat",
				"by_tahsil",
				"by_estekhdam",
				"by_radif",
			},
		},
	})
}

func HeadcountTrend(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	months, response := resolveMonths(r)
	if response != nil {
		return response
	}
	starts := monthStarts(date.Now(r).UTC(), months)
	first := starts[0]
	afterLast := starts[len(starts)-1].AddDate(0, 1, 0)
	baseline, err := db.Table("persons").WhereLt("created_at", first).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Table("persons").
		SelectRaw("DATE_TRUNC('month', created_at) as month_start, COUNT(*) as count").
		WhereNotNull("created_at").
		WhereLt("created_at", afterLast).
		GroupBy("month_start").
		Get[monthCount](r)
	if err != nil {
		return web.Fail(err)
	}
	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[row.MonthStart.UTC().Format("2006-01")] = row.Count
	}
	data := make([]monthPoint, 0, len(starts))
	cumulative := int64(baseline)
	for _, start := range starts {
		cumulative += counts[start.Format("2006-01")]
		data = append(data, monthPoint{Month: start.Format("2006-01"), Count: cumulative})
	}
	return web.JSON(map[string]any{"data": data})
}

func VacancyTrend(r *web.Request) *web.Response {
	if response := authorize(r); response != nil {
		return response
	}
	months, response := resolveMonths(r)
	if response != nil {
		return response
	}
	starts := monthStarts(date.Now(r).UTC(), months)
	unitTotal, err := db.Table("units").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	staffedRows, err := db.Table("persons").
		SelectRaw("u_id as unit_id, MIN(DATE_TRUNC('month', created_at)) as month_start").
		WhereNotNull("created_at").
		GroupBy("u_id").
		Get[unitFirstStaffedMonth](r)
	if err != nil {
		return web.Fail(err)
	}
	firstMonth := make(map[int64]time.Time, len(staffedRows))
	for _, row := range staffedRows {
		if row.MonthStart != nil {
			firstMonth[row.UnitID] = row.MonthStart.UTC()
		}
	}
	data := make([]monthPoint, 0, len(starts))
	for _, start := range starts {
		staffed := int64(0)
		for _, month := range firstMonth {
			if !month.After(start) {
				staffed++
			}
		}
		data = append(data, monthPoint{Month: start.Format("2006-01"), Count: int64(unitTotal) - staffed})
	}
	return web.JSON(map[string]any{"data": data})
}

func authorize(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReadHR()); err != nil {
		return web.Fail(err)
	}
	return nil
}

func toPersonnelResource(person models.Person) personnelResource {
	resource := personnelResource{
		ID:        person.ID,
		NCode:     person.NCode,
		FName:     person.FName,
		LName:     person.LName,
		UID:       person.UID,
		Status:    person.Status,
		CreatedAt: person.CreatedAt,
		UpdatedAt: person.UpdatedAt,
	}
	if person.Unit != nil {
		resource.Unit = &unitSummary{ID: person.Unit.ID, Name: person.Unit.Name}
	}
	return resource
}

func unitsWithPersonnelCounts(ctx context.Context) ([]models.Unit, map[int64]int64, error) {
	units, err := model.Query[models.Unit]().OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load HR units: %w", err)
	}
	rows, err := db.Table("persons").
		SelectRaw("u_id as unit_id, COUNT(*) as count").
		GroupBy("u_id").
		Get[unitCount](ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("count HR personnel by unit: %w", err)
	}
	counts := make(map[int64]int64, len(rows))
	for _, row := range rows {
		counts[row.UnitID] = row.Count
	}
	return units, counts, nil
}

func resolveMonths(r *web.Request) (int, *web.Response) {
	filters, err := r.Query[MonthsFilter]()
	if err != nil {
		return 0, web.Fail(err)
	}
	if filters.Months == "" {
		return defaultMonths, nil
	}
	months, err := strconv.Atoi(filters.Months)
	if err != nil {
		return defaultMonths, nil
	}
	if months < 1 || months > maxMonths {
		return 0, web.Invalid("months", "The months field must be between 1 and 24.")
	}
	return months, nil
}

func monthStarts(now time.Time, months int) []time.Time {
	current := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	first := current.AddDate(0, -(months - 1), 0)
	starts := make([]time.Time, 0, months)
	for start := first; !start.After(current); start = start.AddDate(0, 1, 0) {
		starts = append(starts, start)
	}
	return starts
}

func cloneVisited(visited map[int64]bool) map[int64]bool {
	next := make(map[int64]bool, len(visited)+1)
	for id := range visited {
		next[id] = true
	}
	return next
}
