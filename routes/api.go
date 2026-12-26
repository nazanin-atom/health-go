package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/adminusers"
	"app/handlers/apitokens"
	"app/handlers/calendarpermissions"
	"app/handlers/hardware"
	"app/handlers/hardwareaudits"
	"app/handlers/hr"
	"app/handlers/notifications"
	"app/handlers/persons"
	"app/handlers/profile"
	"app/handlers/reports"
	"app/handlers/ticketattachments"
	"app/handlers/ticketcomments"
	"app/handlers/tickets"
	"app/handlers/todos"
	"app/handlers/units"
	"app/handlers/zabbix"
	"app/handlers/zabbixpermissions"
	appmiddleware "app/middleware"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/tokens", apitokens.Store).
		Name("api.tokens.store").
		Middleware(appmiddleware.NormalizeNationalID{}, middleware.ThrottlePerMinute(5).WithBucket("api-token-issuance"))

	api := route.Middleware(auth.Via(apitokens.User))
	notificationThrottle := middleware.ThrottlePerMinute(60).WithBucket("api-user")
	api.Post("/token/refresh", apitokens.Refresh).Name("api.token.refresh")
	api.Get("/me", profile.Show).Name("api.me")
	api.Get("/admin/users", adminusers.APIIndex).Name("api.admin.users.index")
	api.Post("/admin/users", adminusers.APIStore).Name("api.admin.users.store").Middleware(appmiddleware.NormalizeNationalID{}, middleware.ThrottlePerMinute(10).WithBucket("api-admin-user-creation"))
	api.Get("/persons", persons.Index).Name("api.persons.index")
	api.Get("/persons/{person}", persons.Show).Name("api.persons.show")
	api.Post("/persons", persons.Store).Name("api.persons.store")
	api.Put("/persons/{person}", persons.Update).Name("api.persons.update")
	api.Delete("/persons/{person}", persons.Destroy).Name("api.persons.destroy")
	api.Get("/hr/org-chart", hr.OrgChart).Name("api.hr.org-chart")
	api.Get("/hr/org-chart/expandable", hr.OrgChartExpandable).Name("api.hr.org-chart.expandable")
	api.Get("/hr/org-chart/subtree/{unitId}", hr.OrgChartSubtree).Name("api.hr.org-chart.subtree")
	api.Get("/hr/vacancies", hr.Vacancies).Name("api.hr.vacancies")
	api.Get("/hr/personnel", hr.Personnel).Name("api.hr.personnel")
	api.Get("/hr/personnel/{n_code}", hr.PersonDetail).Name("api.hr.personnel.show")
	api.Get("/hr/analytics/headcount-trend", hr.HeadcountTrend).Name("api.hr.analytics.headcount-trend")
	api.Get("/hr/analytics/vacancy-trend", hr.VacancyTrend).Name("api.hr.analytics.vacancy-trend")
	api.Get("/hr/stats", hr.Stats).Name("api.hr.stats")
	api.Get("/hardware", hardware.Index).Name("api.hardware.index")
	api.Get("/hardware/stats", hardware.Stats).Name("api.hardware.stats")
	api.Get("/hardware/{hardware}/audits", hardwareaudits.Index).Name("api.hardware.audits.index")
	api.Get("/hardware/{hardware}/audits/export", hardwareaudits.Export).Name("api.hardware.audits.export")
	api.Get("/hardware/{hardware}/audits/{audit}", hardwareaudits.Show).Name("api.hardware.audits.show")
	api.Post("/hardware/{hardware}/audits/{audit}/rollback", hardwareaudits.Rollback).Name("api.hardware.audits.rollback")
	api.Post("/hardware/audits/{audit}/restore-record", hardwareaudits.RestoreRecord).Name("api.hardware.audits.restore-record")
	api.Get("/hardware/{hardware}", hardware.Show).Name("api.hardware.show")
	api.Post("/hardware", hardware.Store).Name("api.hardware.store")
	api.Put("/hardware/{hardware}", hardware.Update).Name("api.hardware.update")
	api.Patch("/hardware/{hardware}", hardware.Update).Name("api.hardware.patch")
	api.Delete("/hardware/{hardware}", hardware.Destroy).Name("api.hardware.destroy")
	api.Post("/hardware/bulk-mark", hardware.BulkMark).Name("api.hardware.bulk-mark")
	api.Post("/hardware/bulk-delete", hardware.BulkDelete).Name("api.hardware.bulk-delete")
	api.Get("/units", units.Index).Name("api.units.index")
	api.Get("/units/{unit}", units.Show).Name("api.units.show")
	api.Post("/units", units.Store).Name("api.units.store")
	api.Put("/units/{unit}", units.Update).Name("api.units.update")
	api.Delete("/units/{unit}", units.Destroy).Name("api.units.destroy")
	api.Get("/todos", todos.Index).Name("api.todos.index")
	api.Get("/todos/{todo}", todos.Show).Name("api.todos.show")
	api.Post("/todos", todos.Store).Name("api.todos.store")
	api.Put("/todos/{todo}", todos.Update).Name("api.todos.update")
	api.Delete("/todos/{todo}", todos.Destroy).Name("api.todos.destroy")
	api.Post("/todos/{todo}/toggle-complete", todos.ToggleComplete).Name("api.todos.toggle-complete")
	api.Get("/reports/todos", reports.Todos).Name("api.reports.todos")
	api.Get("/reports/tickets", reports.Tickets).Name("api.reports.tickets")
	api.Get("/notifications", notifications.Index).Name("api.notifications.index").Middleware(notificationThrottle)
	api.Get("/notifications/unread-count", notifications.UnreadCount).Name("api.notifications.unread-count").Middleware(notificationThrottle)
	api.Post("/notifications/{id}/read", notifications.MarkAsRead).Name("api.notifications.read").Middleware(notificationThrottle)
	api.Post("/notifications/read-all", notifications.MarkAllRead).Name("api.notifications.read-all").Middleware(notificationThrottle)
	api.Get("/tickets", tickets.Index).Name("api.tickets.index")
	api.Get("/tickets/{ticket}", tickets.Show).Name("api.tickets.show")
	api.Get("/tickets/{ticket}/attachments/{attachment}", ticketattachments.Show).Name("api.tickets.attachments.download")
	api.Post("/tickets", tickets.Store).Name("api.tickets.store")
	api.Put("/tickets/{ticket}", tickets.Update).Name("api.tickets.update")
	api.Delete("/tickets/{ticket}", tickets.Destroy).Name("api.tickets.destroy")
	api.Post("/tickets/{ticket}/assign", tickets.Assign).Name("api.tickets.assign")
	api.Post("/tickets/{ticket}/accept", tickets.Accept).Name("api.tickets.accept")
	api.Post("/tickets/{ticket}/complete", tickets.Complete).Name("api.tickets.complete")
	api.Get("/tickets/{ticket}/comments", ticketcomments.Index).Name("api.tickets.comments.index")
	api.Get("/tickets/{ticket}/comments/{comment}", ticketcomments.Show).Name("api.tickets.comments.show")
	api.Get("/tickets/{ticket}/comments/{comment}/reactions", ticketcomments.Reactions).Name("api.tickets.comments.reactions")
	api.Post("/tickets/{ticket}/comments", ticketcomments.Store).Name("api.tickets.comments.store")
	api.Put("/tickets/{ticket}/comments/{comment}", ticketcomments.Update).Name("api.tickets.comments.update")
	api.Patch("/tickets/{ticket}/comments/{comment}", ticketcomments.Update).Name("api.tickets.comments.patch")
	api.Delete("/tickets/{ticket}/comments/{comment}", ticketcomments.Destroy).Name("api.tickets.comments.destroy")
	api.Post("/tickets/{ticket}/comments/{comment}/react", ticketcomments.React).Name("api.tickets.comments.react")
	api.Delete("/tickets/{ticket}/comments/{comment}/react", ticketcomments.Unreact).Name("api.tickets.comments.unreact")
	api.Get("/admin/users/{user}/calendar-permission", calendarpermissions.Show).Name("api.admin.users.calendar-permission.show")
	api.Put("/admin/users/{user}/calendar-permission", calendarpermissions.Update).Name("api.admin.users.calendar-permission.update")
	api.Get("/admin/users/{user}/zabbix-permission", zabbixpermissions.Show).Name("api.admin.users.zabbix-permission.show")
	api.Put("/admin/users/{user}/zabbix-permission", zabbixpermissions.Update).Name("api.admin.users.zabbix-permission.update")
	api.Get("/zabbix/traffic", zabbix.Traffic).Name("api.zabbix.traffic").Middleware(notificationThrottle)
	api.Get("/zabbix/multi-latest", zabbix.MultiLatest).Name("api.zabbix.multi-latest").Middleware(notificationThrottle)
	api.Delete("/tokens/current", apitokens.Destroy).Name("api.tokens.destroy")
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
