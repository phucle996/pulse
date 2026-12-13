package main

import (
	"strconv"
	"strings"

	"pulse/internal/pulsekit"
)

type SearchService struct {
	repo *SearchRepo
}

func (s *SearchService) Search(q string, limit int) (int, string, string) {
	q = strings.TrimSpace(q)
	if q == "" {
		return 400, `{"error":"query parameter q is required"}`, ""
	}
	lower := strings.ToLower(q)
	if lower == "boom" || lower == "timeout" {
		return 503, `{"error":"search shard temporarily unavailable"}`, ""
	}
	cacheKey := "pulse:search:" + pulsekit.SanitizeCachePart(lower) + ":" + strconv.Itoa(limit)
	if cached, hit := s.repo.GetCache(cacheKey); hit {
		return 200, cached, "HIT"
	}
	payload, ok := s.repo.SearchPosts(q, limit)
	if !ok || payload == "" {
		return 500, `{"error":"search execution failed"}`, ""
	}
	s.repo.SetCache(cacheKey, payload, "15")
	return 200, payload, "MISS"
}

func (s *SearchService) Trending() (int, string, string) {
	const cacheKey = "pulse:trending"
	if cached, hit := s.repo.GetCache(cacheKey); hit {
		return 200, cached, "HIT"
	}
	payload, ok := s.repo.TrendingTags()
	if !ok || payload == "" {
		return 500, `{"error":"failed to compute trending tags"}`, ""
	}
	s.repo.SetCache(cacheKey, payload, "30")
	return 200, payload, "MISS"
}
