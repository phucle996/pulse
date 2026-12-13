package main

import (
	"strconv"
	"strings"

	"pulse/internal/pulsekit"
)

type FeedService struct {
	repo *FeedRepo
}

func (s *FeedService) ListFeed(viewer string, limit, offset int, tag, author string) (int, string, string) {
	cacheKey := "pulse:feed:" + pulsekit.SanitizeCachePart(tag) + ":" + pulsekit.SanitizeCachePart(author) + ":" + strconv.Itoa(limit) + ":" + strconv.Itoa(offset)
	if viewer == "" {
		if cached, hit := s.repo.GetCache(cacheKey); hit {
			return 200, cached, "HIT"
		}
	}
	payload, ok := s.repo.QueryFeed(limit, offset, tag, author)
	if !ok || payload == "" {
		return 500, `{"error":"failed to load feed"}`, ""
	}
	if viewer == "" {
		s.repo.SetCache(cacheKey, payload, "8")
		return 200, payload, "MISS"
	}
	return 200, payload, ""
}

func (s *FeedService) PrefetchFeed(cursor, limit int, tag string) (int, string) {
	payload, ok := s.repo.QueryFeed(limit, cursor, tag, "")
	if !ok || payload == "" {
		return 500, `{"error":"failed to prefetch feed"}`
	}
	return 200, payload
}

func (s *FeedService) GetPost(id int64) (int, string) {
	payload, ok := s.repo.FindPostDetail(id)
	if !ok {
		return 500, `{"error":"failed to load post"}`
	}
	if payload == "" {
		return 404, `{"error":"post not found"}`
	}
	return 200, payload
}

func (s *FeedService) CreatePost(author, title, body, tags string) (int, string) {
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	tags = strings.TrimSpace(tags)
	if title == "" || body == "" {
		return 400, `{"error":"title and body are required"}`
	}
	payload, ok := s.repo.InsertPost(author, title, body, tags)
	if !ok || payload == "" {
		return 500, `{"error":"failed to create post"}`
	}
	s.repo.InvalidateFeedCaches()
	return 201, payload
}

func (s *FeedService) ToggleLike(postID int64, actor string) (int, string) {
	payload, ok := s.repo.ToggleLike(postID, actor)
	if !ok {
		return 500, `{"error":"failed to toggle like"}`
	}
	if payload == "" {
		return 404, `{"error":"post not found"}`
	}
	s.repo.InvalidateFeedCaches()
	return 200, payload
}

func (s *FeedService) AddComment(postID int64, actor, body string) (int, string) {
	body = strings.TrimSpace(body)
	if body == "" {
		return 400, `{"error":"comment body is required"}`
	}
	payload, ok := s.repo.InsertComment(postID, actor, body)
	if !ok {
		return 500, `{"error":"failed to create comment"}`
	}
	if payload == "" {
		return 404, `{"error":"post not found"}`
	}
	s.repo.InvalidateFeedCaches()
	return 201, payload
}

func (s *FeedService) DeletePost(postID int64, actor string) (int, string) {
	payload, ok := s.repo.DeletePost(postID, actor)
	if !ok || payload == "" {
		return 500, `{"error":"failed to delete post"}`
	}
	if strings.Contains(payload, `"found":false`) || strings.Contains(payload, `"found" : false`) {
		return 404, `{"error":"post not found"}`
	}
	if strings.Contains(payload, `"deleted":false`) || strings.Contains(payload, `"deleted" : false`) {
		return 403, `{"error":"not post author"}`
	}
	s.repo.InvalidateFeedCaches()
	return 204, ""
}
