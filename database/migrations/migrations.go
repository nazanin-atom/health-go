package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_04_000000_add_national_id_to_users_table", Run: addNationalIDToUsersTable},
	{Name: "2026_12_04_000001_add_is_super_admin_to_users_table", Run: addIsSuperAdminToUsersTable},
	{Name: "2026_12_06_000000_add_optional_mobile_to_users_table", Run: addOptionalMobileToUsersTable},
	{Name: "2026_12_11_000000_create_units_table", Run: createUnitsTable},
	{Name: "2026_12_11_000001_create_user_units_table", Run: createUserUnitsTable},
	{Name: "2026_12_11_000002_create_api_tokens_table", Run: createAPITokensTable},
	{Name: "2026_12_12_000000_create_todos_table", Run: createTodosTable},
	{Name: "2026_12_12_000001_add_abilities_to_api_tokens_table", Run: addAbilitiesToAPITokensTable},
	{Name: "2026_12_12_000002_add_calendar_permission_to_users_table", Run: addCalendarPermissionToUsersTable},
	{Name: "2026_12_14_000000_create_persons_table", Run: createPersonsTable},
	{Name: "2026_12_14_000001_create_hardwares_table", Run: createHardwaresTable},
	{Name: "2026_12_15_000000_create_hardware_audits_table", Run: createHardwareAuditsTable},
	{Name: "2026_12_16_000000_add_ticket_support", Run: addTicketSupport},
	{Name: "2026_12_16_000001_create_attachments_table", Run: createAttachmentsTable},
	{Name: "2026_12_16_000002_create_ticket_comments", Run: createTicketComments},
	{Name: "2026_12_16_000003_create_notifications_table", Run: createNotificationsTable},
	{Name: "2026_12_16_000004_add_hr_fields_to_persons_table", Run: addHRFieldsToPersonsTable},
	{Name: "2026_12_16_000005_add_zabbix_permission_to_users_table", Run: addZabbixPermissionToUsersTable},
	{Name: "2026_12_16_000006_create_zabbix_devices_table", Run: createZabbixDevicesTable},
	{Name: "2026_12_19_000000_add_api_token_families", Run: addAPITokenFamilies},
}
