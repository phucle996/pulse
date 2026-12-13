package main

import (
	"strconv"
	"strings"

	"pulse/internal/pulsekit"

	"github.com/phucle996/velda-pack/go/velda"
)

type FeedHandler struct {
	svc *FeedService
}

func (h *FeedHandler) RegisterRoutes(app *velda.App) {
	app.Use(velda.CORS("*"))
	app.GET("/healthz", h.Health)

	app.GET("/api/social/feed", h.ListFeed)
	app.GET("/api/social/feed/prefetch", h.PrefetchFeed)

	posts := app.Group("/api/social/posts")
	posts.POST("", h.CreatePost)
	posts.GET("/:id", h.GetPost)
	posts.POST("/:id/like", h.ToggleLike)
	posts.POST("/:id/comments", h.AddComment)
	posts.DELETE("/:id", h.DeletePost)
}

func (h *FeedHandler) Health(c *velda.Ctx) {
	c.JSON(200, `{"status":"ok","service":"pulse-feed","runtime":"velda-pack"}`)
}

func (h *FeedHandler) ListFeed(c *velda.Ctx) {
	limit := pulsekit.ClampInt(c.Query("limit"), 15, 1, 50)
	offset := pulsekit.ClampInt(c.Query("offset"), 0, 0, 10000)
	tag := strings.TrimSpace(pulsekit.URLDecode(c.Query("tag")))
	author := strings.TrimSpace(pulsekit.URLDecode(c.Query("author")))
	viewer, _ := pulsekit.ResolveUser(c)

	c.ResHeader("x-social-replica", "pulse-feed-wasm")
	c.ResHeader("vary", "Accept-Encoding, Authorization")

	st, out, cacheState := h.svc.ListFeed(viewer, limit, offset, tag, author)
	if cacheState != "" {
		c.ResHeader("cache-control", "public, max-age=8")
		c.ResHeader("x-pulse-cache", cacheState)
	} else if st == 200 {
		c.ResHeader("cache-control", "private, max-age=4")
	}
	c.JSON(st, out)
}

func (h *FeedHandler) PrefetchFeed(c *velda.Ctx) {
	cursor := pulsekit.ClampInt(c.Query("cursor"), 0, 0, 10000)
	limit := pulsekit.ClampInt(c.Query("limit"), 15, 1, 30)
	tag := strings.TrimSpace(pulsekit.URLDecode(c.Query("tag")))

	c.ResHeader("cache-control", "no-store")
	c.ResHeader("x-social-replica", "pulse-feed-wasm")
	st, out := h.svc.PrefetchFeed(cursor, limit, tag)
	c.JSON(st, out)
}

func (h *FeedHandler) GetPost(c *velda.Ctx) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		pulsekit.WriteError(c, 400, "invalid post id")
		return
	}
	c.ResHeader("x-social-replica", "pulse-feed-wasm")
	st, out := h.svc.GetPost(id)
	c.JSON(st, out)
}

func (h *FeedHandler) CreatePost(c *velda.Ctx) {
	author, ok := pulsekit.ResolveUser(c)
	if !ok {
		pulsekit.WriteError(c, 401, "missing or invalid bearer token")
		return
	}
	raw := c.Body()
	c.ResHeader("x-social-replica", "pulse-feed-wasm")
	st, out := h.svc.CreatePost(
		author,
		pulsekit.ExtractJSONString(raw, "title"),
		pulsekit.ExtractJSONString(raw, "body"),
		pulsekit.ExtractJSONString(raw, "tags"),
	)
	c.JSON(st, out)
}

func (h *FeedHandler) ToggleLike(c *velda.Ctx) {
	actor, ok := pulsekit.ResolveUser(c)
	if !ok {
		pulsekit.WriteError(c, 401, "missing or invalid bearer token")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		pulsekit.WriteError(c, 400, "invalid post id")
		return
	}
	c.ResHeader("x-social-replica", "pulse-feed-wasm")
	st, out := h.svc.ToggleLike(id, actor)
	c.JSON(st, out)
}

func (h *FeedHandler) AddComment(c *velda.Ctx) {
	actor, ok := pulsekit.ResolveUser(c)
	if !ok {
		pulsekit.WriteError(c, 401, "missing or invalid bearer token")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		pulsekit.WriteError(c, 400, "invalid post id")
		return
	}
	c.ResHeader("x-social-replica", "pulse-feed-wasm")
	st, out := h.svc.AddComment(id, actor, pulsekit.ExtractJSONString(c.Body(), "body"))
	c.JSON(st, out)
}

func (h *FeedHandler) DeletePost(c *velda.Ctx) {
	actor, ok := pulsekit.ResolveUser(c)
	if !ok {
		pulsekit.WriteError(c, 401, "missing or invalid bearer token")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		pulsekit.WriteError(c, 400, "invalid post id")
		return
	}
	st, out := h.svc.DeletePost(id, actor)
	if st == 204 {
		c.NoContent()
		return
	}
	c.JSON(st, out)
}
