package main

import (
	"strconv"

	"pulse/internal/pulsekit"

	"github.com/phucle996/velda-pack/go/velda"
)

type FeedRepo struct{}

func (r *FeedRepo) GetCache(key string) (string, bool) {
	res := velda.ETP("pulse-redis-feed").Get(key)
	if !res.OK || len(res.Body) <= 2 {
		return "", false
	}
	return res.Body, true
}

func (r *FeedRepo) SetCache(key, val, ttlSecs string) {
	_ = velda.ETP("pulse-redis-feed").SetEX(key, val, ttlSecs)
}

func (r *FeedRepo) InvalidateFeedCaches() {
	_ = velda.ETP("pulse-redis-feed").Del("pulse:feed:::15:0")
	_ = velda.ETP("pulse-redis-feed").Del("pulse:trending")
}

func (r *FeedRepo) QueryFeed(limit, offset int, tag, author string) (string, bool) {
	const sql = `
		WITH filtered AS (
			SELECT
				p.id,
				p.author,
				p.title,
				p.body,
				p.tags,
				(SELECT count(*) FROM feed.post_likes l WHERE l.post_id = p.id) AS like_count,
				(SELECT count(*) FROM feed.comments cm WHERE cm.post_id = p.id) AS comment_count,
				to_char(p.created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') AS created_at
			FROM feed.posts p
			WHERE ($3 = '' OR (',' || lower(p.tags) || ',') LIKE ('%,' || lower($3) || ',%'))
			  AND ($4 = '' OR lower(p.author) = lower($4))
		),
		tot AS (SELECT count(*) AS cnt FROM filtered),
		page AS (
			SELECT * FROM filtered
			ORDER BY id DESC
			LIMIT $1::int OFFSET $2::int
		)
		SELECT json_build_object(
			'replica', 'pulse-feed-wasm',
			'source', 'postgres_etp',
			'limit', $1::int,
			'offset', $2::int,
			'cursor', $2::int,
			'next_cursor', $2::int + (SELECT count(*) FROM page),
			'has_more', ($2::int + (SELECT count(*) FROM page)) < (SELECT cnt FROM tot),
			'total', (SELECT cnt FROM tot),
			'items', coalesce((SELECT json_agg(row_to_json(page)) FROM page), '[]'::json)
		)::text AS payload`

	return pulsekit.PGQueryPayload("pulse-pg-feed", sql, strconv.Itoa(limit), strconv.Itoa(offset), tag, author)
}

func (r *FeedRepo) FindPostDetail(id int64) (string, bool) {
	const sql = `
		SELECT json_build_object(
			'id', p.id,
			'author', p.author,
			'title', p.title,
			'body', p.body,
			'tags', p.tags,
			'like_count', (SELECT count(*) FROM feed.post_likes l WHERE l.post_id = p.id),
			'comment_count', (SELECT count(*) FROM feed.comments cm WHERE cm.post_id = p.id),
			'created_at', to_char(p.created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
			'comments', coalesce((
				SELECT json_agg(json_build_object(
					'id', cm.id,
					'post_id', cm.post_id,
					'author', cm.author,
					'body', cm.body,
					'created_at', to_char(cm.created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
				) ORDER BY cm.id ASC)
				FROM feed.comments cm WHERE cm.post_id = p.id
			), '[]'::json)
		)::text AS payload
		FROM feed.posts p WHERE p.id = $1::bigint LIMIT 1`

	return pulsekit.PGQueryPayload("pulse-pg-feed", sql, strconv.FormatInt(id, 10))
}

func (r *FeedRepo) InsertPost(author, title, body, tags string) (string, bool) {
	const sql = `
		WITH ins AS (
			INSERT INTO feed.posts (author, title, body, tags)
			VALUES ($1, convert_from(decode($2, 'base64'), 'UTF8'), convert_from(decode($3, 'base64'), 'UTF8'), convert_from(decode($4, 'base64'), 'UTF8'))
			RETURNING id, author, title, body, tags, created_at
		),
		idx AS (
			INSERT INTO search.indexed_posts (post_id, author, title, body, tags, created_at)
			SELECT id, author, title, body, tags, created_at FROM ins
			ON CONFLICT (post_id) DO UPDATE SET
				title = EXCLUDED.title, body = EXCLUDED.body, tags = EXCLUDED.tags
		),
		notif AS (
			INSERT INTO notify.notifications (recipient, actor, kind, post_id, message, is_read)
			SELECT author, author, 'post_published', id, 'Published post #' || id || ': ' || title, FALSE FROM ins
		)
		SELECT json_build_object(
			'id', id,
			'author', author,
			'title', title,
			'body', body,
			'tags', tags,
			'like_count', 0,
			'comment_count', 0,
			'created_at', to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		)::text AS payload FROM ins`

	return pulsekit.PGQueryPayload("pulse-pg-feed", sql, author, pulsekit.B64Param(title), pulsekit.B64Param(body), pulsekit.B64Param(tags))
}

func (r *FeedRepo) ToggleLike(postID int64, actor string) (string, bool) {
	const sql = `
		WITH target AS (
			SELECT id, author FROM feed.posts WHERE id = $1::bigint
		),
		del AS (
			DELETE FROM feed.post_likes
			WHERE post_id = $1::bigint AND username = $2
			RETURNING post_id
		),
		ins AS (
			INSERT INTO feed.post_likes (post_id, username)
			SELECT id, $2 FROM target
			WHERE NOT EXISTS (SELECT 1 FROM del)
			ON CONFLICT DO NOTHING
			RETURNING post_id
		),
		notif AS (
			INSERT INTO notify.notifications (recipient, actor, kind, post_id, message, is_read)
			SELECT t.author, $2, 'like', t.id, $2 || ' liked your post #' || t.id, FALSE
			FROM target t
			WHERE EXISTS (SELECT 1 FROM ins) AND t.author <> $2
		)
		SELECT json_build_object(
			'post_id', t.id,
			'post_author', t.author,
			'liked', EXISTS (SELECT 1 FROM ins),
			'like_count', (SELECT count(*) FROM feed.post_likes l WHERE l.post_id = t.id)
				+ (SELECT count(*) FROM ins) - (SELECT count(*) FROM del)
		)::text AS payload
		FROM target t`

	return pulsekit.PGQueryPayload("pulse-pg-feed", sql, strconv.FormatInt(postID, 10), actor)
}

func (r *FeedRepo) InsertComment(postID int64, actor, body string) (string, bool) {
	const sql = `
		WITH target AS (
			SELECT id, author FROM feed.posts WHERE id = $1::bigint
		),
		ins AS (
			INSERT INTO feed.comments (post_id, author, body)
			SELECT t.id, $2, convert_from(decode($3, 'base64'), 'UTF8') FROM target t
			RETURNING id, post_id, author, body, created_at
		),
		notif AS (
			INSERT INTO notify.notifications (recipient, actor, kind, post_id, message, is_read)
			SELECT t.author, $2, 'comment', t.id, $2 || ' commented on post #' || t.id, FALSE
			FROM target t
			WHERE EXISTS (SELECT 1 FROM ins) AND t.author <> $2
		)
		SELECT json_build_object(
			'id', id,
			'post_id', post_id,
			'author', author,
			'body', body,
			'created_at', to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		)::text AS payload FROM ins`

	return pulsekit.PGQueryPayload("pulse-pg-feed", sql, strconv.FormatInt(postID, 10), actor, pulsekit.B64Param(body))
}

func (r *FeedRepo) DeletePost(postID int64, actor string) (string, bool) {
	const sql = `
		WITH target AS (
			SELECT id, author FROM feed.posts WHERE id = $1::bigint
		),
		del_post AS (
			DELETE FROM feed.posts WHERE id = $1::bigint AND lower(author) = lower($2) RETURNING id
		),
		del_idx AS (
			DELETE FROM search.indexed_posts WHERE post_id IN (SELECT id FROM del_post)
		)
		SELECT json_build_object(
			'found', EXISTS (SELECT 1 FROM target),
			'deleted', EXISTS (SELECT 1 FROM del_post)
		)::text AS payload`

	return pulsekit.PGQueryPayload("pulse-pg-feed", sql, strconv.FormatInt(postID, 10), actor)
}
