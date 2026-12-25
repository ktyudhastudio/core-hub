package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_23_000000_create_auth_access_tokens_table", Run: createAuthAccessTokensTable},
	{Name: "2026_12_23_000001_create_auth_refresh_tokens_table", Run: createAuthRefreshTokensTable},
	{Name: "2026_12_23_000002_create_auth_one_time_passwords_table", Run: createAuthOneTimePasswordsTable},
	{Name: "2026_12_23_000003_create_auth_fcm_tokens_table", Run: createAuthFCMTokensTable},
	{Name: "2026_12_24_000000_add_label_to_auth_access_tokens_table", Run: addLabelToAuthAccessTokensTable},
	{Name: "2026_12_24_000001_make_auth_access_tokens_expiry_nullable", Run: makeAuthAccessTokensExpiryNullable},
	{Name: "2026_12_24_000002_create_access_tables", Run: createAccessTables},
	{Name: "2026_12_25_000000_create_whatsapp_chats_table", Run: createWhatsAppChatsTable},
	{Name: "2026_12_25_000001_create_whatsapp_messages_table", Run: createWhatsAppMessagesTable},
	{Name: "2026_12_25_000002_create_whatsapp_message_events_table", Run: createWhatsAppMessageEventsTable},
}
