package ticketcomments

import (
	"context"
	"errors"
	"net/http"
	"strconv"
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

const (
	defaultPerPage    = 20
	maxPerPage        = 100
	maxThreadReplies  = 10
	maxCommentDepth   = 3
	maxCommentBodyLen = 10000
)

var (
	errInvalidParent = errors.New("invalid comment parent")
	errThreadDepth   = errors.New("maximum comment thread depth reached")
	errMissing       = errors.New("comment no longer exists")
	errForbidden     = errors.New("comment action forbidden")
)

var reactionCodes = []string{"+1", "-1", "heart", "tada", "rocket", "eyes"}

type CommentFilters struct {
	Threaded string `json:"threaded"`
	PerPage  string `json:"per_page"`
}

type StoreComment struct {
	Body     string `json:"body"`
	ParentID *int64 `json:"parent_id"`
}

func (f *StoreComment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(maxCommentBodyLen)),
		rule.Field(&f.ParentID, rule.Min(1)),
	)
}

type UpdateComment struct {
	Body string `json:"body"`
}

func (f *UpdateComment) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(maxCommentBodyLen)))
}

type ReactionRequest struct {
	Reaction string `json:"reaction"`
}

func (f *ReactionRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reaction, rule.Required, rule.In(reactionCodes...)),
	)
}

type CommentUserResource struct {
	ID    int64   `json:"id"`
	NCode *string `json:"n_code"`
}

type ReplyPersonResource struct {
	ID    int64  `json:"id"`
	NCode string `json:"n_code"`
	FName string `json:"f_name"`
	LName string `json:"l_name"`
}

type ReplyUserResource struct {
	ID     int64                `json:"id"`
	NCode  *string              `json:"n_code"`
	Person *ReplyPersonResource `json:"person"`
}

type ReactionResource struct {
	ID        int64     `json:"id"`
	CommentID int64     `json:"comment_id"`
	UserID    int64     `json:"user_id"`
	Reaction  string    `json:"reaction"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CommentResource struct {
	ID          int64              `json:"id"`
	TicketID    int64              `json:"ticket_id"`
	ParentID    *int64             `json:"parent_id"`
	UserID      int64              `json:"user_id"`
	Body        string             `json:"body"`
	IsSystem    bool               `json:"is_system"`
	SystemEvent *string            `json:"system_event"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	User        any                `json:"user"`
	Reactions   []ReactionResource `json:"reactions"`
	Children    *[]CommentResource `json:"children,omitempty"`
}

type ReactionGroup struct {
	Count int                   `json:"count"`
	Users []CommentUserResource `json:"users"`
}

type CommentReactionGroups map[string]ReactionGroup

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReadTickets()); err != nil {
		return web.Fail(err)
	}
	ticket, response := scopedTicket(r)
	if response != nil {
		return response
	}

	var filters CommentFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	perPage := defaultPerPage
	if filters.PerPage != "" {
		value, err := strconv.Atoi(filters.PerPage)
		if err != nil || value < 1 || value > maxPerPage {
			return web.Invalid("per_page", "The per_page field must be between 1 and 100.")
		}
		perPage = value
	}
	threaded, _ := parseBoolean(filters.Threaded)

	query := model.Query[models.TicketComment]().
		WhereEq("ticket_id", ticket.ID).
		WhereNull("parent_id").
		WhereNull("deleted_at").
		OrderByDesc("created_at").
		OrderByDesc("id")
	page, err := query.Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	roots := page.Items()
	comments := append([]models.TicketComment(nil), roots...)
	childRowsByParent := make(map[int64][]models.TicketComment)
	if threaded && len(roots) > 0 {
		rootIDs := make([]int64, 0, len(roots))
		for _, root := range roots {
			rootIDs = append(rootIDs, root.ID)
		}
		children, err := model.Query[models.TicketComment]().
			WhereEq("ticket_id", ticket.ID).
			WhereIn("parent_id", rootIDs).
			WhereNull("deleted_at").
			OrderBy("parent_id").
			OrderBy("id").
			Limit(maxThreadReplies).
			LimitPer("parent_id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, child := range children {
			if child.ParentID != nil {
				childRowsByParent[*child.ParentID] = append(childRowsByParent[*child.ParentID], child)
			}
			comments = append(comments, child)
		}
	}

	personAuthors := make(map[int64]bool)
	if threaded {
		for _, childRows := range childRowsByParent {
			for _, child := range childRows {
				personAuthors[child.ID] = true
			}
		}
	}
	resources, err := resourcesFor(r, comments, personAuthors)
	if err != nil {
		return web.Fail(err)
	}
	byID := make(map[int64]CommentResource, len(resources))
	for _, resource := range resources {
		byID[resource.ID] = resource
	}
	rootResources := make([]CommentResource, 0, len(roots))
	for _, root := range roots {
		resource := byID[root.ID]
		if threaded {
			childResources := make([]CommentResource, 0, len(childRowsByParent[root.ID]))
			for _, child := range childRowsByParent[root.ID] {
				childResources = append(childResources, byID[child.ID])
			}
			resource.Children = &childResources
		}
		rootResources = append(rootResources, resource)
	}

	return web.JSON(map[string]any{
		"data": rootResources,
		"meta": map[string]any{
			"current_page": page.CurrentPage(),
			"last_page":    page.LastPage(),
			"per_page":     page.PerPage(),
			"total":        page.Total(),
		},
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
	comment, response := scopedComment(r, ticket)
	if response != nil {
		return response
	}
	children, err := model.Query[models.TicketComment]().
		WhereEq("ticket_id", ticket.ID).
		WhereEq("parent_id", comment.ID).
		WhereNull("deleted_at").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	comments := append([]models.TicketComment{comment}, children...)
	personAuthors := make(map[int64]bool, len(children))
	for _, child := range children {
		personAuthors[child.ID] = true
	}
	resources, err := resourcesFor(r, comments, personAuthors)
	if err != nil {
		return web.Fail(err)
	}
	resource := resources[0]
	childResources := append([]CommentResource(nil), resources[1:]...)
	resource.Children = &childResources
	return web.JSON(map[string]any{"data": resource})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.WriteTickets()); err != nil {
		return web.Fail(err)
	}
	ticket, response := scopedTicket(r)
	if response != nil {
		return response
	}
	form, err := r.Validate[StoreComment]()
	if err != nil {
		return web.Fail(err)
	}

	var comment models.TicketComment
	err = db.Transaction(r, func(ctx context.Context) error {
		if form.ParentID != nil {
			parents, err := model.Query[models.TicketComment]().
				WhereEq("id", *form.ParentID).
				WhereEq("ticket_id", ticket.ID).
				WhereNull("deleted_at").
				LockForUpdate().
				Get(ctx)
			if err != nil {
				return err
			}
			if len(parents) == 0 {
				return errInvalidParent
			}
			depth, err := threadDepth(ctx, parents[0])
			if err != nil {
				return err
			}
			if depth >= maxCommentDepth {
				return errThreadDepth
			}
		}
		comment = models.TicketComment{
			TicketID: ticket.ID,
			ParentID: form.ParentID,
			UserID:   models.CurrentUser(ctx).ID,
			Body:     form.Body,
			IsSystem: false,
		}
		return model.Create(ctx, &comment)
	})
	if errors.Is(err, errInvalidParent) {
		return web.Invalid("parent_id", "The selected parent comment is invalid for this ticket.")
	}
	if errors.Is(err, errThreadDepth) {
		return web.Invalid("parent_id", "Maximum thread depth reached (3).")
	}
	if err != nil {
		return web.Fail(err)
	}
	resources, err := resourcesFor(r, []models.TicketComment{comment}, nil)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"success": true, "data": resources[0]})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.WriteTickets()); err != nil {
		return web.Fail(err)
	}
	ticket, response := scopedTicket(r)
	if response != nil {
		return response
	}
	comment, response := scopedComment(r, ticket)
	if response != nil {
		return response
	}
	if !editableBy(comment, models.CurrentUser(r).ID, date.Now(r)) {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[UpdateComment]()
	if err != nil {
		return web.Fail(err)
	}

	var updated models.TicketComment
	err = db.Transaction(r, func(ctx context.Context) error {
		locked, found, err := lockComment(ctx, ticket.ID, comment.ID)
		if err != nil || !found {
			if err == nil {
				return errMissing
			}
			return err
		}
		if !editableBy(locked, models.CurrentUser(ctx).ID, date.Now(ctx)) {
			return errForbidden
		}
		if err := model.Update(ctx, &locked, db.Values{"body": form.Body}); err != nil {
			return err
		}
		updated = locked
		return nil
	})
	if errors.Is(err, errMissing) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, errForbidden) {
		return web.Abort(http.StatusForbidden)
	}
	if err != nil {
		return web.Fail(err)
	}
	resources, err := resourcesFor(r, []models.TicketComment{updated}, nil)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true, "data": resources[0]})
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.WriteTickets()); err != nil {
		return web.Fail(err)
	}
	ticket, response := scopedTicket(r)
	if response != nil {
		return response
	}
	comment, response := scopedComment(r, ticket)
	if response != nil {
		return response
	}
	user := models.CurrentUser(r)
	if comment.UserID != user.ID && !user.IsSuperAdmin {
		return web.Abort(http.StatusForbidden)
	}

	err := db.Transaction(r, func(ctx context.Context) error {
		locked, found, err := lockComment(ctx, ticket.ID, comment.ID)
		if err != nil || !found {
			if err == nil {
				return errMissing
			}
			return err
		}
		if locked.UserID != models.CurrentUser(ctx).ID && !models.CurrentUser(ctx).IsSuperAdmin {
			return errForbidden
		}
		ids, err := descendantIDs(ctx, ticket.ID, locked.ID)
		if err != nil {
			return err
		}
		now := date.Now(ctx)
		_, err = db.Table("ticket_comments").WhereIn("id", ids).WhereNull("deleted_at").Update(ctx, db.Values{
			"deleted_at": now,
			"updated_at": now,
		})
		return err
	})
	if errors.Is(err, errMissing) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, errForbidden) {
		return web.Abort(http.StatusForbidden)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true})
}

func React(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.WriteTickets()); err != nil {
		return web.Fail(err)
	}
	ticket, response := scopedTicket(r)
	if response != nil {
		return response
	}
	comment, response := scopedComment(r, ticket)
	if response != nil {
		return response
	}
	form, err := r.Validate[ReactionRequest]()
	if err != nil {
		return web.Fail(err)
	}

	var reaction models.TicketCommentReaction
	err = db.Transaction(r, func(ctx context.Context) error {
		locked, found, err := lockComment(ctx, ticket.ID, comment.ID)
		if err != nil || !found {
			if err == nil {
				return errMissing
			}
			return err
		}
		_ = locked
		actorID := models.CurrentUser(ctx).ID
		now := date.Now(ctx)
		_, err = db.Table("ticket_comment_reactions").InsertOrIgnore(ctx, db.Values{
			"comment_id": comment.ID,
			"user_id":    actorID,
			"reaction":   form.Reaction,
			"created_at": now,
			"updated_at": now,
		})
		if err != nil {
			return err
		}
		reaction, err = model.Query[models.TicketCommentReaction]().
			WhereEq("comment_id", comment.ID).
			WhereEq("user_id", actorID).
			WhereEq("reaction", form.Reaction).
			First(ctx)
		return err
	})
	if errors.Is(err, errMissing) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true, "data": reaction})
}

func Unreact(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.WriteTickets()); err != nil {
		return web.Fail(err)
	}
	ticket, response := scopedTicket(r)
	if response != nil {
		return response
	}
	comment, response := scopedComment(r, ticket)
	if response != nil {
		return response
	}
	form, err := r.Validate[ReactionRequest]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = db.Table("ticket_comment_reactions").
		WhereEq("comment_id", comment.ID).
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereEq("reaction", form.Reaction).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true})
}

func Reactions(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReadTickets()); err != nil {
		return web.Fail(err)
	}
	ticket, response := scopedTicket(r)
	if response != nil {
		return response
	}
	comment, response := scopedComment(r, ticket)
	if response != nil {
		return response
	}
	reactions, err := model.Query[models.TicketCommentReaction]().
		WhereEq("comment_id", comment.ID).
		OrderBy("reaction").
		OrderBy("user_id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	groups := CommentReactionGroups{}
	if len(reactions) > 0 {
		userIDs := make([]int64, 0, len(reactions))
		for _, reaction := range reactions {
			userIDs = append(userIDs, reaction.UserID)
		}
		users, err := model.Query[models.User]().WhereIn("id", userIDs).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		usersByID := make(map[int64]models.User, len(users))
		for _, user := range users {
			usersByID[user.ID] = user
		}
		for _, reaction := range reactions {
			group := groups[reaction.Reaction]
			group.Count++
			if user, ok := usersByID[reaction.UserID]; ok {
				group.Users = append(group.Users, CommentUserResource{ID: user.ID, NCode: user.NationalID})
			}
			groups[reaction.Reaction] = group
		}
	}
	return web.JSON(map[string]any{"data": groups})
}

func scopedTicket(r *web.Request) (models.Ticket, *web.Response) {
	ticket, err := model.Query[models.Ticket]().FromRoute(r, "ticket")
	if err != nil {
		return models.Ticket{}, web.Fail(err)
	}
	user := models.CurrentUser(r)
	if user.IsSuperAdmin {
		return ticket, nil
	}
	unitIDs, err := db.Table("user_units").WhereEq("user_id", user.ID).Pluck[int64](r, "unit_id")
	if err != nil {
		return models.Ticket{}, web.Fail(err)
	}
	if !contains(unitIDs, ticket.UnitID) {
		return models.Ticket{}, web.Abort(http.StatusForbidden)
	}
	return ticket, nil
}

func scopedComment(r *web.Request, ticket models.Ticket) (models.TicketComment, *web.Response) {
	comment, err := model.Query[models.TicketComment]().FromRoute(r, "comment")
	if err != nil {
		return models.TicketComment{}, web.Fail(err)
	}
	if comment.DeletedAt != nil {
		return models.TicketComment{}, web.Abort(http.StatusNotFound)
	}
	if comment.TicketID != ticket.ID {
		return models.TicketComment{}, web.Abort(http.StatusForbidden)
	}
	return comment, nil
}

func lockComment(ctx context.Context, ticketID, commentID int64) (models.TicketComment, bool, error) {
	comments, err := model.Query[models.TicketComment]().
		WhereEq("id", commentID).
		WhereEq("ticket_id", ticketID).
		WhereNull("deleted_at").
		LockForUpdate().
		Get(ctx)
	if err != nil {
		return models.TicketComment{}, false, err
	}
	if len(comments) == 0 {
		return models.TicketComment{}, false, nil
	}
	return comments[0], true, nil
}

func threadDepth(ctx context.Context, parent models.TicketComment) (int, error) {
	depth := 0
	current := parent
	seen := map[int64]bool{current.ID: true}
	for current.ParentID != nil {
		parentID := *current.ParentID
		if seen[parentID] {
			return maxCommentDepth, nil
		}
		seen[parentID] = true
		ancestors, err := model.Query[models.TicketComment]().
			WhereEq("id", parentID).
			WhereEq("ticket_id", current.TicketID).
			WhereNull("deleted_at").
			Get(ctx)
		if err != nil {
			return 0, err
		}
		if len(ancestors) == 0 {
			return maxCommentDepth, nil
		}
		depth++
		current = ancestors[0]
	}
	return depth, nil
}

func descendantIDs(ctx context.Context, ticketID, rootID int64) ([]int64, error) {
	all := []int64{rootID}
	seen := map[int64]bool{rootID: true}
	frontier := []int64{rootID}
	for len(frontier) > 0 {
		children, err := model.Query[models.TicketComment]().
			WhereEq("ticket_id", ticketID).
			WhereIn("parent_id", frontier).
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return nil, err
		}
		next := make([]int64, 0, len(children))
		for _, child := range children {
			if !seen[child.ID] {
				seen[child.ID] = true
				next = append(next, child.ID)
				all = append(all, child.ID)
			}
		}
		frontier = next
	}
	return all, nil
}

func resourcesFor(ctx context.Context, comments []models.TicketComment, includePerson map[int64]bool) ([]CommentResource, error) {
	resources := make([]CommentResource, 0, len(comments))
	if len(comments) == 0 {
		return resources, nil
	}
	userIDs := make([]int64, 0, len(comments))
	commentIDs := make([]int64, 0, len(comments))
	seenUsers := make(map[int64]bool)
	for _, comment := range comments {
		commentIDs = append(commentIDs, comment.ID)
		if !seenUsers[comment.UserID] {
			seenUsers[comment.UserID] = true
			userIDs = append(userIDs, comment.UserID)
		}
	}
	users, err := model.Query[models.User]().WhereIn("id", userIDs).Get(ctx)
	if err != nil {
		return nil, err
	}
	usersByID := make(map[int64]models.User, len(users))
	personCodes := make([]string, 0, len(users))
	seenCodes := make(map[string]bool)
	for _, user := range users {
		usersByID[user.ID] = user
		if user.NationalID != nil && !seenCodes[*user.NationalID] {
			seenCodes[*user.NationalID] = true
			personCodes = append(personCodes, *user.NationalID)
		}
	}
	peopleByCode := make(map[string]models.Person)
	if len(personCodes) > 0 {
		people, err := model.Query[models.Person]().WhereIn("n_code", personCodes).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, person := range people {
			peopleByCode[person.NCode] = person
		}
	}
	reactionRows, err := model.Query[models.TicketCommentReaction]().
		WhereIn("comment_id", commentIDs).
		OrderBy("comment_id").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	reactionsByComment := make(map[int64][]ReactionResource)
	for _, reaction := range reactionRows {
		reactionsByComment[reaction.CommentID] = append(reactionsByComment[reaction.CommentID], ReactionResource{
			ID: reaction.ID, CommentID: reaction.CommentID, UserID: reaction.UserID,
			Reaction: reaction.Reaction, CreatedAt: reaction.CreatedAt, UpdatedAt: reaction.UpdatedAt,
		})
	}
	for _, comment := range comments {
		resource := CommentResource{
			ID: comment.ID, TicketID: comment.TicketID, ParentID: comment.ParentID, UserID: comment.UserID,
			Body: comment.Body, IsSystem: comment.IsSystem, SystemEvent: comment.SystemEvent,
			CreatedAt: comment.CreatedAt, UpdatedAt: comment.UpdatedAt,
			Reactions: reactionsByComment[comment.ID],
		}
		if resource.Reactions == nil {
			resource.Reactions = make([]ReactionResource, 0)
		}
		if user, ok := usersByID[comment.UserID]; ok {
			if includePerson[comment.ID] {
				var personResource *ReplyPersonResource
				if user.NationalID != nil {
					if person, ok := peopleByCode[*user.NationalID]; ok {
						personResource = &ReplyPersonResource{ID: person.ID, NCode: person.NCode, FName: person.FName, LName: person.LName}
					}
				}
				resource.User = ReplyUserResource{ID: user.ID, NCode: user.NationalID, Person: personResource}
			} else {
				resource.User = CommentUserResource{ID: user.ID, NCode: user.NationalID}
			}
		}
		resources = append(resources, resource)
	}
	return resources, nil
}

func editableBy(comment models.TicketComment, userID int64, now time.Time) bool {
	if comment.UserID != userID {
		return false
	}
	age := now.Sub(comment.CreatedAt)
	if age < 0 {
		age = -age
	}
	return age/time.Minute <= 15
}

func parseBoolean(value string) (bool, bool) {
	switch value {
	case "1", "true", "on", "yes":
		return true, true
	case "0", "false", "off", "no", "":
		return false, true
	default:
		return false, false
	}
}

func contains(values []int64, target int64) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
