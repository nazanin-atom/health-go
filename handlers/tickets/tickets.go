package tickets

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const pageSize = 20

var ticketCodeEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

type Filters struct {
	Status       string `json:"status"`
	Priority     string `json:"priority"`
	AssignedToMe string `json:"assigned_to_me"`
}

type StoreTicket struct {
	Subject  string     `json:"subject"`
	Content  string     `json:"content"`
	Priority string     `json:"priority"`
	UnitID   int64      `json:"unit_id"`
	Deadline *date.Date `json:"deadline"`
}

func (f *StoreTicket) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subject, rule.Required, rule.Max(255)),
		rule.Field(&f.Content, rule.Required, rule.Max(20000)),
		rule.Field(&f.Priority, rule.Required, rule.In(models.TicketPriorityLow, models.TicketPriorityNormal, models.TicketPriorityUrgent)),
		rule.Field(&f.UnitID, rule.Required, rule.Min(1)),
		rule.Field(&f.Deadline, rule.Date),
	)
}

type UpdateTicket struct {
	Subject  validation.Sometimes[string]     `json:"subject"`
	Content  validation.Sometimes[string]     `json:"content"`
	Priority validation.Sometimes[string]     `json:"priority"`
	Deadline validation.Sometimes[*date.Date] `json:"deadline"`
}

func (f *UpdateTicket) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subject, rule.Required, rule.Max(255)),
		rule.Field(&f.Content, rule.Required, rule.Max(20000)),
		rule.Field(&f.Priority, rule.Required, rule.In(models.TicketPriorityLow, models.TicketPriorityNormal, models.TicketPriorityUrgent)),
		rule.Field(&f.Deadline, rule.Date),
	)
}

type AssignTicket struct {
	AssigneeID int64 `json:"assignee_id"`
}

func (f *AssignTicket) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.AssigneeID, rule.Required, rule.Min(1)))
}

type actorResource struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	NCode *string `json:"n_code"`
}

type unitResource struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ticketResource struct {
	ID                int64          `json:"id"`
	TicketCode        string         `json:"ticket_code"`
	Subject           string         `json:"subject"`
	Content           string         `json:"content,omitempty"`
	Priority          string         `json:"priority"`
	Status            string         `json:"status"`
	StatusName        string         `json:"status_name"`
	UserID            *int64         `json:"user_id"`
	UnitID            int64          `json:"unit_id"`
	CurrentAssigneeID *int64         `json:"current_assignee_id"`
	Deadline          *date.Date     `json:"deadline"`
	AcceptedAt        *time.Time     `json:"accepted_at"`
	CompletedAt       *time.Time     `json:"completed_at"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	Unit              *unitResource  `json:"unit,omitempty"`
	User              *actorResource `json:"user,omitempty"`
	CurrentAssignee   *actorResource `json:"current_assignee,omitempty"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReadTickets()); err != nil {
		return web.Fail(err)
	}
	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	query, err := scopedTickets(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if filters.Status != "" {
		if !oneOf(filters.Status, models.TicketStatusCreated, models.TicketStatusForwarded, models.TicketStatusAccepted, models.TicketStatusCompleted, models.TicketStatusRejected) {
			return web.Invalid("status", "The selected status is invalid.")
		}
		query = query.WhereEq("status", filters.Status)
	}
	if filters.Priority != "" {
		if !oneOf(filters.Priority, models.TicketPriorityLow, models.TicketPriorityNormal, models.TicketPriorityUrgent) {
			return web.Invalid("priority", "The selected priority is invalid.")
		}
		query = query.WhereEq("priority", filters.Priority)
	}
	if filters.AssignedToMe != "" {
		assigned, ok := parseBoolean(filters.AssignedToMe)
		if !ok {
			return web.Invalid("assigned_to_me", "The assigned_to_me field must be a boolean.")
		}
		if assigned {
			query = query.WhereEq("current_assignee_id", models.CurrentUser(r).ID)
		}
	}
	page, err := query.OrderByDesc("created_at").OrderByDesc("id").Paginate(r, r.Page(pageSize))
	if err != nil {
		return web.Fail(err)
	}
	items := make([]ticketResource, 0, len(page.Items()))
	for _, ticket := range page.Items() {
		resource, err := resourceFor(r, ticket, false)
		if err != nil {
			return web.Fail(err)
		}
		items = append(items, resource)
	}
	return web.JSON(map[string]any{
		"data": items,
		"meta": map[string]any{"current_page": page.CurrentPage(), "last_page": page.LastPage(), "per_page": page.PerPage(), "total": page.Total()},
	})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReadTickets()); err != nil {
		return web.Fail(err)
	}
	ticket, response := scopedTicket(r)
	if response != nil {
		return response
	}
	resource, err := resourceFor(r, ticket, true)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": resource})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CreateTicket()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreTicket]()
	if err != nil {
		return web.Fail(err)
	}
	unit, response := ticketTargetUnit(r, form.UnitID)
	if response != nil {
		return response
	}
	code, err := newTicketCode()
	if err != nil {
		return web.Fail(err)
	}
	userID := models.CurrentUser(r).ID
	ticket := models.Ticket{
		TicketCode: code, Subject: form.Subject, Content: form.Content, Priority: form.Priority,
		Status: models.TicketStatusCreated, UserID: &userID, UnitID: unit.ID, Deadline: form.Deadline,
	}
	if err := model.Create(r, &ticket); err != nil {
		return web.Fail(err)
	}
	resource, err := resourceFor(r, ticket, true)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"success": true, "data": resource})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.WriteTickets()); err != nil {
		return web.Fail(err)
	}
	ticket, response := scopedTicket(r)
	if response != nil {
		return response
	}
	form, err := r.Validate[UpdateTicket]()
	if err != nil {
		return web.Fail(err)
	}
	var updated models.Ticket
	writeErr := db.Transaction(r, func(ctx context.Context) error {
		locked, found, err := lockTicket(ctx, ticket.ID)
		if err != nil || !found {
			return err
		}
		if locked.IsClosed() {
			return errClosed
		}
		if err := model.Update(ctx, &locked, db.Values{"subject": form.Subject, "content": form.Content, "priority": form.Priority, "deadline": form.Deadline}); err != nil {
			return err
		}
		updated = locked
		return nil
	})
	if response := transitionError(writeErr); response != nil {
		return response
	}
	resource, err := resourceFor(r, updated, true)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true, "data": resource})
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.WriteTickets()); err != nil {
		return web.Fail(err)
	}
	ticket, response := scopedTicket(r)
	if response != nil {
		return response
	}
	deleted := false
	err := db.Transaction(r, func(ctx context.Context) error {
		locked, found, err := lockTicket(ctx, ticket.ID)
		if err != nil || !found {
			return err
		}
		if locked.IsClosed() {
			return errClosed
		}
		if err := model.Delete(ctx, &locked); err != nil {
			return err
		}
		deleted = true
		return nil
	})
	if response := transitionError(err); response != nil {
		return response
	}
	if !deleted {
		return web.Invalid("ticket", "The ticket no longer exists.")
	}
	return web.JSON(map[string]any{"success": true})
}

func Assign(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.WriteTickets()); err != nil {
		return web.Fail(err)
	}
	ticket, response := scopedTicket(r)
	if response != nil {
		return response
	}
	form, err := r.Validate[AssignTicket]()
	if err != nil {
		return web.Fail(err)
	}
	assignees, err := model.Query[models.User]().WhereEq("id", form.AssigneeID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(assignees) == 0 {
		return web.Invalid("assignee_id", "The selected assignee is invalid.")
	}
	assignee := assignees[0]
	allowed, err := assigneeInScope(r, assignee)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(http.StatusForbidden)
	}
	updated, response := mutateTicketWithNoop(r, ticket.ID, func(locked *models.Ticket) error {
		if locked.IsClosed() {
			return errClosed
		}
		return nil
	}, func(locked *models.Ticket) bool {
		return locked.Status == models.TicketStatusForwarded &&
			locked.CurrentAssigneeID != nil && *locked.CurrentAssigneeID == assignee.ID
	}, "current_assignee_id", assignee.ID, "status", models.TicketStatusForwarded, "accepted_at", nil)
	if response != nil {
		return response
	}
	resource, err := resourceFor(r, updated, true)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true, "data": resource})
}

func Accept(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.WriteTickets()); err != nil {
		return web.Fail(err)
	}
	ticket, response := scopedTicket(r)
	if response != nil {
		return response
	}
	actorID := models.CurrentUser(r).ID
	updated, response := mutateTicket(r, ticket.ID, func(locked *models.Ticket) error {
		if locked.CurrentAssigneeID == nil || *locked.CurrentAssigneeID != actorID {
			return errAssignee
		}
		if locked.IsClosed() || (locked.Status != models.TicketStatusCreated && locked.Status != models.TicketStatusForwarded) {
			return errTransition
		}
		return nil
	}, "status", models.TicketStatusAccepted, "current_assignee_id", actorID, "accepted_at", date.Now(r))
	if response != nil {
		return response
	}
	resource, err := resourceFor(r, updated, true)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true, "data": resource})
}

func Complete(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.WriteTickets()); err != nil {
		return web.Fail(err)
	}
	ticket, response := scopedTicket(r)
	if response != nil {
		return response
	}
	actorID := models.CurrentUser(r).ID
	completedAt := date.Now(r)
	updated, response := mutateTicket(r, ticket.ID, func(locked *models.Ticket) error {
		if locked.CurrentAssigneeID == nil || *locked.CurrentAssigneeID != actorID {
			return errAssignee
		}
		if locked.IsClosed() || locked.Status != models.TicketStatusAccepted {
			return errTransition
		}
		return nil
	}, "status", models.TicketStatusCompleted, "completed_at", completedAt)
	if response != nil {
		return response
	}
	resource, err := resourceFor(r, updated, true)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true, "data": resource})
}

var (
	errClosed     = errors.New("ticket is closed")
	errTransition = errors.New("invalid ticket transition")
	errAssignee   = errors.New("actor is not the current assignee")
	errMissing    = errors.New("ticket no longer exists")
)

func lockTicket(ctx context.Context, id int64) (models.Ticket, bool, error) {
	rows, err := model.Query[models.Ticket]().WhereEq("id", id).LockForUpdate().Get(ctx)
	if err != nil {
		return models.Ticket{}, false, err
	}
	if len(rows) == 0 {
		return models.Ticket{}, false, errMissing
	}
	return rows[0], true, nil
}

func mutateTicket(r *web.Request, id int64, mutate func(*models.Ticket) error, values ...any) (models.Ticket, *web.Response) {
	return mutateTicketWithNoop(r, id, mutate, nil, values...)
}

func mutateTicketWithNoop(r *web.Request, id int64, mutate func(*models.Ticket) error, noop func(*models.Ticket) bool, values ...any) (models.Ticket, *web.Response) {
	var updated models.Ticket
	err := db.Transaction(r, func(ctx context.Context) error {
		locked, found, err := lockTicket(ctx, id)
		if err != nil || !found {
			return err
		}
		if err := mutate(&locked); err != nil {
			return err
		}
		if noop != nil && noop(&locked) {
			updated = locked
			return nil
		}
		changes := db.Values{}
		for i := 0; i < len(values); i += 2 {
			changes[values[i].(string)] = values[i+1]
		}
		if err := model.Update(ctx, &locked, changes); err != nil {
			return err
		}
		updated = locked
		return nil
	})
	if response := transitionError(err); response != nil {
		return models.Ticket{}, response
	}
	return updated, nil
}

func transitionError(err error) *web.Response {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, errAssignee):
		return web.Abort(http.StatusForbidden)
	case errors.Is(err, errClosed), errors.Is(err, errTransition), errors.Is(err, errMissing):
		return web.Invalid("status", "The ticket cannot be changed in its current state.")
	default:
		return web.Fail(err)
	}
}

func scopedTicket(r *web.Request) (models.Ticket, *web.Response) {
	ticket, err := model.Query[models.Ticket]().FromRoute(r, "ticket")
	if err != nil {
		return models.Ticket{}, web.Fail(err)
	}
	ids, err := accessibleUnitIDs(r, models.CurrentUser(r))
	if err != nil {
		return models.Ticket{}, web.Fail(err)
	}
	if !models.CurrentUser(r).IsSuperAdmin && !contains(ids, ticket.UnitID) {
		return models.Ticket{}, web.Abort(http.StatusForbidden)
	}
	return ticket, nil
}

func scopedTickets(r *web.Request, user *models.User) (*model.Builder[models.Ticket], error) {
	query := model.Query[models.Ticket]()
	if user.IsSuperAdmin {
		return query, nil
	}
	ids, err := accessibleUnitIDs(r, user)
	if err != nil {
		return nil, err
	}
	return query.WhereIn("unit_id", ids), nil
}

func accessibleUnitIDs(r *web.Request, user *models.User) ([]int64, error) {
	if user.IsSuperAdmin {
		return nil, nil
	}
	return db.Table("user_units").WhereEq("user_id", user.ID).Pluck[int64](r, "unit_id")
}

func ticketTargetUnit(r *web.Request, id int64) (models.Unit, *web.Response) {
	unit, err := model.Query[models.Unit]().Find(r, id)
	if err != nil {
		return models.Unit{}, web.Abort(http.StatusNotFound)
	}
	user := models.CurrentUser(r)
	ids, err := accessibleUnitIDs(r, user)
	if err != nil {
		return models.Unit{}, web.Fail(err)
	}
	if (!user.IsSuperAdmin && !contains(ids, unit.ID)) || !unit.IsActive || !unit.CanReceiveTickets {
		return models.Unit{}, web.Invalid("unit_id", "The selected unit cannot receive tickets.")
	}
	return unit, nil
}

func assigneeInScope(r *web.Request, assignee models.User) (bool, error) {
	memberships, err := db.Table("user_units").WhereEq("user_id", assignee.ID).Pluck[int64](r, "unit_id")
	if err != nil {
		return false, err
	}
	if assignee.NationalID != nil {
		people, err := model.Query[models.Person]().WhereEq("n_code", *assignee.NationalID).Get(r)
		if err != nil {
			return false, err
		}
		for _, person := range people {
			memberships = append(memberships, person.UID)
		}
	}
	if len(memberships) == 0 {
		return false, nil
	}
	if models.CurrentUser(r).IsSuperAdmin {
		return true, nil
	}
	accessible, err := accessibleUnitIDs(r, models.CurrentUser(r))
	if err != nil {
		return false, err
	}
	for _, id := range memberships {
		if contains(accessible, id) {
			return true, nil
		}
	}
	return false, nil
}

func resourceFor(r *web.Request, ticket models.Ticket, includeContent bool) (ticketResource, error) {
	resource := ticketResource{
		ID: ticket.ID, TicketCode: ticket.TicketCode, Subject: ticket.Subject, Priority: ticket.Priority, Status: ticket.Status,
		StatusName: statusName(ticket.Status), UserID: ticket.UserID, UnitID: ticket.UnitID, CurrentAssigneeID: ticket.CurrentAssigneeID,
		Deadline: ticket.Deadline, AcceptedAt: ticket.AcceptedAt, CompletedAt: ticket.CompletedAt, CreatedAt: ticket.CreatedAt, UpdatedAt: ticket.UpdatedAt,
	}
	if includeContent {
		resource.Content = ticket.Content
	}
	unit, err := model.Query[models.Unit]().Find(r, ticket.UnitID)
	if err != nil {
		return resource, err
	}
	resource.Unit = &unitResource{ID: unit.ID, Name: unit.Name}
	if ticket.UserID != nil {
		resource.User, err = actorFor(r, *ticket.UserID)
		if err != nil {
			return resource, err
		}
	}
	if ticket.CurrentAssigneeID != nil {
		resource.CurrentAssignee, err = actorFor(r, *ticket.CurrentAssigneeID)
		if err != nil {
			return resource, err
		}
	}
	return resource, nil
}

func actorFor(r *web.Request, id int64) (*actorResource, error) {
	user, err := model.Query[models.User]().Find(r, id)
	if err != nil {
		return nil, err
	}
	return &actorResource{ID: user.ID, Name: user.Name, NCode: user.NationalID}, nil
}

func newTicketCode() (string, error) {
	bytes := make([]byte, 5)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "T-" + ticketCodeEncoding.EncodeToString(bytes), nil
}

func statusName(status string) string {
	names := map[string]string{
		models.TicketStatusCreated: "جدید", models.TicketStatusForwarded: "ارجاع شده",
		models.TicketStatusAccepted: "در حال پیگیری", models.TicketStatusCompleted: "پایان یافته", models.TicketStatusRejected: "رد شده",
	}
	if name, ok := names[status]; ok {
		return name
	}
	return status
}

func oneOf(value string, options ...string) bool {
	for _, option := range options {
		if value == option {
			return true
		}
	}
	return false
}
func contains(values []int64, target int64) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
func parseBoolean(value string) (bool, bool) {
	switch strings.ToLower(value) {
	case "1", "true", "on", "yes":
		return true, true
	case "0", "false", "off", "no":
		return false, true
	default:
		return false, false
	}
}
