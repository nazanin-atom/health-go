package ticketattachments

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

var inlineExtensions = map[string]struct{}{
	".jpg":  {},
	".jpeg": {},
	".png":  {},
	".pdf":  {},
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReadTickets()); err != nil {
		return web.Fail(err)
	}

	ticket, err := model.FromRoute[models.Ticket](r, "ticket")
	if err != nil {
		return web.Fail(err)
	}
	if response := authorizeTicketScope(r, ticket); response != nil {
		return response
	}

	attachment, err := model.Query[models.Attachment]().
		WhereEq("ticket_id", ticket.ID).
		FromRoute(r, "attachment")
	if err != nil {
		return web.Fail(err)
	}
	if !safeAttachmentPath(attachment.FilePath) {
		return web.Abort(http.StatusNotFound)
	}

	name := downloadName(attachment.FileName, attachment.FilePath)
	contentDisposition := mime.FormatMediaType("attachment", map[string]string{"filename": name})
	response := web.DiskDownload(storage.Use("local"), attachment.FilePath, name)
	if _, ok := inlineExtensions[strings.ToLower(path.Ext(attachment.FilePath))]; ok {
		contentDisposition = mime.FormatMediaType("inline", map[string]string{"filename": name})
		response = web.DiskFile(storage.Use("local"), attachment.FilePath)
	}
	if contentDisposition == "" {
		contentDisposition = "attachment; filename=attachment"
	}

	return response.
		WithHeader("Content-Disposition", contentDisposition).
		WithHeader("Cache-Control", "private, no-store, max-age=0").
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("X-Frame-Options", "DENY")
}

func authorizeTicketScope(r *web.Request, ticket models.Ticket) *web.Response {
	user := models.CurrentUser(r)
	if user.IsSuperAdmin {
		return nil
	}

	unitIDs, err := db.Table("user_units").WhereEq("user_id", user.ID).Pluck[int64](r, "unit_id")
	if err != nil {
		return web.Fail(err)
	}
	for _, unitID := range unitIDs {
		if unitID == ticket.UnitID {
			return nil
		}
	}
	return web.Abort(http.StatusForbidden)
}

func safeAttachmentPath(filePath string) bool {
	return !strings.Contains(filePath, `\`) &&
		fs.ValidPath(filePath) &&
		strings.HasPrefix(filePath, "attachments/")
}

func downloadName(name, filePath string) string {
	name = path.Base(strings.ReplaceAll(name, `\`, "/"))
	if name == "." || name == "/" || name == "" || strings.ContainsAny(name, "\r\n\x00") {
		name = path.Base(filePath)
	}
	if name == "." || name == "/" || name == "" || strings.ContainsAny(name, "\r\n\x00") {
		return "attachment"
	}
	return name
}
