package main

import (
	"strconv"

	"pulse/internal/pulsekit"

	"github.com/phucle996/velda-pack/go/velda"
)

type SearchRepo struct{}

func (r *SearchRepo) GetCache(key string) (string, bool) {
	res := velda.ETP("pulse-redis-search").Get(key)
	if !res.OK || len(res.Body) <= 2 {
		return "", false
	}
	return res.Body, true
}

func (r *SearchRepo) SetCache(key, val, ttlSecs string) {
	_ = velda.ETP("pulse-redis-search").SetEX(key, val, ttlSecs)
}

func (r *SearchRepo) SearchPosts(q string, limit int) (string, bool) {
	const sql = `
		WITH q AS (
			SELECT convert_from(decode($1::text, 'base64'), 'UTF8') AS raw_q
		),
		hits AS (
			SELECT
				p.post_id,
				p.author,
				p.title,
				left(p.body, 180) AS snippet,
				p.tags,
				to_char(p.created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') AS created_at,
				ts_rank(p.search_tsv, websearch_to_tsquery('english', (SELECT raw_q FROM q))) AS rank
			FROM search.indexed_posts p
			WHERE p.search_tsv @@ websearch_to_tsquery('english', (SELECT raw_q FROM q))
			   OR p.title ILIKE '%' || (SELECT raw_q FROM q) || '%'
			   OR p.body  ILIKE '%' || (SELECT raw_q FROM q) || '%'
			   OR p.tags  ILIKE '%' || (SELECT raw_q FROM q) || '%'
			   OR p.author ILIKE '%' || (SELECT raw_q FROM q) || '%'
			ORDER BY rank DESC, p.post_id DESC
			LIMIT $2::int
		)
		SELECT json_build_object(
			'query', (SELECT raw_q FROM q),
			'count', (SELECT count(*) FROM hits),
			'elapsed_ms', 1,
			'cached', false,
			'hits', coalesce((
				SELECT json_agg(json_build_object(
					'post_id', post_id,
					'author', author,
					'title', title,
					'snippet', snippet,
					'tags', tags,
					'created_at', created_at
				)) FROM hits
			), '[]'::json)
		)::text AS payload`

	return pulsekit.PGQueryPayload("pulse-pg-search", sql, pulsekit.B64Param(q), strconv.Itoa(limit))
}

func (r *SearchRepo) TrendingTags() (string, bool) {
	const sql = `
		WITH split AS (
			SELECT lower(btrim(t)) AS tag
			FROM search.indexed_posts,
			     LATERAL regexp_split_to_table(tags, ',') AS t
			WHERE btrim(t) <> ''
		),
		top_tags AS (
			SELECT tag, count(*) AS count
			FROM split
			GROUP BY tag
			ORDER BY count DESC, tag ASC
			LIMIT 10
		)
		SELECT json_build_object(
			'tags', coalesce((SELECT json_agg(row_to_json(top_tags)) FROM top_tags), '[]'::json)
		)::text AS payload`

	return pulsekit.PGQueryPayload("pulse-pg-search", sql)
}
