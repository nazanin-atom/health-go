package notifications

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/models"
)

const pageSize = 20

type collection struct {
	Data  []models.Notification `json:"data"`
	Links collectionLinks       `json:"links"`
	Meta  collectionMeta        `json:"meta"`
}

type collectionLinks struct {
	First string  `json:"first"`
	Last  string  `json:"last"`
	Prev  *string `json:"prev"`
	Next  *string `json:"next"`
}

type collectionMeta struct {
	CurrentPage int        `json:"current_page"`
	From        *int       `json:"from"`
	LastPage    int        `json:"last_page"`
	Links       []pageLink `json:"links"`
	Path        string     `json:"path"`
	PerPage     int        `json:"per_page"`
	To          *int       `json:"to"`
	Total       int        `json:"total"`
}

type pageLink struct {
	URL    *string `json:"url"`
	Label  string  `json:"label"`
	Page   *int    `json:"page"`
	Active bool    `json:"active"`
}

func Index(r *web.Request) *web.Response {
	user, denied := authorize(r, models.ReadNotifications())
	if denied != nil {
		return denied
	}

	page, err := model.Query[models.Notification]().
		WhereEq("user_id", user.ID).
		Latest("created_at").
		Latest("id").
		Paginate(r, r.Page(pageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resourceCollection(page.WithQueryString(), r.URL))
}

func UnreadCount(r *web.Request) *web.Response {
	user, denied := authorize(r, models.ReadNotifications())
	if denied != nil {
		return denied
	}

	count, err := db.Table("notifications").
		WhereEq("user_id", user.ID).
		WhereEq("is_read", false).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]int{"count": count})
}

func MarkAsRead(r *web.Request) *web.Response {
	user, denied := authorize(r, models.WriteNotifications())
	if denied != nil {
		return denied
	}

	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	now := date.Now(r)
	updated, err := db.Table("notifications").
		WhereEq("id", id).
		WhereEq("user_id", user.ID).
		Update(r, db.Values{
			"is_read":    true,
			"read_at":    now,
			"updated_at": now,
		})
	if err != nil {
		return web.Fail(err)
	}
	if updated == 0 {
		return web.Abort(http.StatusNotFound)
	}

	return web.JSON(map[string]bool{"success": true})
}

func MarkAllRead(r *web.Request) *web.Response {
	user, denied := authorize(r, models.WriteNotifications())
	if denied != nil {
		return denied
	}

	now := date.Now(r)
	if _, err := db.Table("notifications").
		WhereEq("user_id", user.ID).
		WhereEq("is_read", false).
		Update(r, db.Values{
			"is_read":    true,
			"read_at":    now,
			"updated_at": now,
		}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]bool{"success": true})
}

func authorize(r *web.Request, ability auth.Ability[models.User]) (*models.User, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, web.Abort(http.StatusUnauthorized)
	}
	if err := auth.Authorize(r, ability); err != nil {
		return nil, web.Fail(err)
	}

	return user, nil
}

func resourceCollection(page *pagination.Paginator[models.Notification], requestURL interface{ String() string }) collection {
	items := page.Items()
	if items == nil {
		items = []models.Notification{}
	}
	var from, to *int
	if len(items) > 0 {
		first := (page.CurrentPage()-1)*page.PerPage() + 1
		last := first + len(items) - 1
		from, to = &first, &last
	}

	links := make([]pageLink, 0, len(page.Links()))
	for _, link := range page.Links() {
		encoded := pageLink{
			Label:  strings.NewReplacer("«", "&laquo;", "»", "&raquo;").Replace(link.Label),
			Active: link.Active,
		}
		if link.URL != "" {
			pageURL, pageNumber := link.URL, link.Page
			encoded.URL, encoded.Page = &pageURL, &pageNumber
		}
		links = append(links, encoded)
	}

	var previous, next *string
	if value := page.PreviousPageURL(); value != "" {
		previous = &value
	}
	if value := page.NextPageURL(); value != "" {
		next = &value
	}

	urlText := requestURL.String()
	path := strings.SplitN(urlText, "?", 2)[0]
	return collection{
		Data: items,
		Links: collectionLinks{
			First: page.URL(1),
			Last:  page.URL(page.LastPage()),
			Prev:  previous,
			Next:  next,
		},
		Meta: collectionMeta{
			CurrentPage: page.CurrentPage(),
			From:        from,
			LastPage:    page.LastPage(),
			Links:       links,
			Path:        path,
			PerPage:     page.PerPage(),
			To:          to,
			Total:       page.Total(),
		},
	}
}
