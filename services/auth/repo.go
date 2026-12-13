package main

import (
	"strconv"

	"pulse/internal/pulsekit"
)

type AuthRepo struct{}

func (r *AuthRepo) InsertUser(username, pwHash, displayName, bio string) (string, bool) {
	const sql = `
		WITH ins AS (
			INSERT INTO auth.users (username, password_hash, display_name, bio, role, verified)
			VALUES ($1, $2, convert_from(decode($3, 'base64'), 'UTF8'), convert_from(decode($4, 'base64'), 'UTF8'), 'member', FALSE)
			ON CONFLICT (username) DO NOTHING
			RETURNING id, username, display_name, bio, role, verified, created_at
		)
		SELECT json_build_object(
			'id', id,
			'username', username,
			'display_name', display_name,
			'bio', bio,
			'role', role,
			'verified', verified,
			'follower_count', 0,
			'following_count', 0,
			'is_following', false,
			'created_at', to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		)::text AS payload FROM ins`

	return pulsekit.PGQueryPayload("pulse-pg-auth", sql, username, pwHash, pulsekit.B64Param(displayName), pulsekit.B64Param(bio))
}

func (r *AuthRepo) FindCredentials(username string) (string, bool) {
	const sql = `
		SELECT json_build_object(
			'username', username,
			'password_hash', password_hash,
			'role', role
		)::text AS payload
		FROM auth.users WHERE username = $1 LIMIT 1`
	return pulsekit.PGQueryPayload("pulse-pg-auth", sql, username)
}

func (r *AuthRepo) FindProfile(target, viewer string) (string, bool) {
	const sql = `
		SELECT json_build_object(
			'id', u.id,
			'username', u.username,
			'display_name', u.display_name,
			'bio', u.bio,
			'role', u.role,
			'verified', u.verified,
			'follower_count', (SELECT count(*) FROM auth.follows f WHERE f.followee_username = u.username),
			'following_count', (SELECT count(*) FROM auth.follows f WHERE f.follower_username = u.username),
			'is_following', EXISTS(SELECT 1 FROM auth.follows f WHERE f.follower_username = $2 AND f.followee_username = u.username),
			'created_at', to_char(u.created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		)::text AS payload
		FROM auth.users u WHERE u.username = $1 LIMIT 1`
	return pulsekit.PGQueryPayload("pulse-pg-auth", sql, target, viewer)
}

func (r *AuthRepo) UpdateProfile(username, displayName, bio string) bool {
	const sql = `
		UPDATE auth.users
		SET display_name = convert_from(decode($2, 'base64'), 'UTF8'),
		    bio = convert_from(decode($3, 'base64'), 'UTF8')
		WHERE username = $1`
	return pulsekit.PGExec("pulse-pg-auth", sql, username, pulsekit.B64Param(displayName), pulsekit.B64Param(bio))
}

func (r *AuthRepo) ListSuggested(viewer string, limit int) (string, bool) {
	const sql = `
		WITH ranked AS (
			SELECT
				u.username,
				u.display_name,
				u.bio,
				u.verified,
				(SELECT count(*) FROM auth.follows f WHERE f.followee_username = u.username) AS follower_count,
				EXISTS(SELECT 1 FROM auth.follows f WHERE f.follower_username = $1 AND f.followee_username = u.username) AS is_following
			FROM auth.users u
			WHERE ($1 = '' OR u.username <> $1)
			ORDER BY follower_count DESC, u.id ASC
			LIMIT $2::int
		)
		SELECT json_build_object(
			'users', coalesce((SELECT json_agg(row_to_json(ranked)) FROM ranked), '[]'::json)
		)::text AS payload`
	return pulsekit.PGQueryPayload("pulse-pg-auth", sql, viewer, strconv.Itoa(limit))
}

func (r *AuthRepo) ToggleFollow(actor, target string) (string, bool) {
	const sql = `
		WITH target_exists AS (
			SELECT username FROM auth.users WHERE username = $2
		),
		del AS (
			DELETE FROM auth.follows
			WHERE follower_username = $1 AND followee_username = $2
			RETURNING followee_username
		),
		ins AS (
			INSERT INTO auth.follows (follower_username, followee_username)
			SELECT $1, username FROM target_exists
			WHERE NOT EXISTS (SELECT 1 FROM del)
			ON CONFLICT DO NOTHING
			RETURNING followee_username
		),
		notif AS (
			INSERT INTO notify.notifications (recipient, actor, kind, post_id, message, is_read)
			SELECT $2, $1, 'follow', 0, $1 || ' started following you', FALSE
			WHERE EXISTS (SELECT 1 FROM ins)
		)
		SELECT json_build_object(
			'target_username', te.username,
			'following', EXISTS (SELECT 1 FROM ins),
			'follower_count', (
				SELECT count(*) FROM auth.follows f WHERE f.followee_username = te.username
			) + (SELECT count(*) FROM ins) - (SELECT count(*) FROM del)
		)::text AS payload
		FROM target_exists te`
	return pulsekit.PGQueryPayload("pulse-pg-auth", sql, actor, target)
}
