package main

import (
	"strconv"

	"pulse/internal/pulsekit"
)

type NotifyRepo struct{}

func (r *NotifyRepo) ListInbox(user string, limit int) (string, bool) {
	const sql = `
		WITH items AS (
			SELECT
				id,
				recipient,
				actor,
				kind,
				post_id,
				message,
				is_read AS read,
				to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') AS created_at
			FROM notify.notifications
			WHERE recipient = $1
			ORDER BY id DESC
			LIMIT $2::int
		)
		SELECT json_build_object(
			'user', $1,
			'unread_count', (SELECT count(*) FROM notify.notifications WHERE recipient = $1 AND NOT is_read),
			'items', coalesce((SELECT json_agg(row_to_json(items)) FROM items), '[]'::json)
		)::text AS payload`

	return pulsekit.PGQueryPayload("pulse-pg-notify", sql, user, strconv.Itoa(limit))
}

func (r *NotifyRepo) MarkAllRead(user string) (string, bool) {
	const sql = `
		WITH upd AS (
			UPDATE notify.notifications SET is_read = TRUE
			WHERE recipient = $1 AND NOT is_read
			RETURNING id
		)
		SELECT json_build_object('marked_read', (SELECT count(*) FROM upd))::text AS payload`

	return pulsekit.PGQueryPayload("pulse-pg-notify", sql, user)
}
