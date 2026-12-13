package main

import (
	"pulse/internal/pulsekit"

	"github.com/phucle996/velda-pack/go/velda"
)

type SearchHandler struct {
	svc *SearchService
}

func (h *SearchHandler) RegisterRoutes(app *velda.App) {
	app.Use(velda.CORS("*"))
	app.GET("/healthz", h.Health)
	app.GET("/api/social/search", h.Search)
	app.GET("/api/social/search/trending", h.Trending)
}

func (h *SearchHandler) Health(c *velda.Ctx) {
	c.JSON(200, `{"status":"ok","service":"pulse-search","runtime":"velda-pack"}`)
}

func (h *SearchHandler) Search(c *velda.Ctx) {
	q := pulsekit.URLDecode(c.Query("q"))
	limit := pulsekit.ClampInt(c.Query("limit"), 20, 1, 50)
	st, out, cacheState := h.svc.Search(q, limit)
	if cacheState != "" {
		c.ResHeader("x-pulse-cache", cacheState)
	}
	c.JSON(st, out)
}

func (h *SearchHandler) Trending(c *velda.Ctx) {
	st, out, cacheState := h.svc.Trending()
	if st == 200 {
		c.ResHeader("cache-control", "public, max-age=15")
	}
	if cacheState != "" {
		c.ResHeader("x-pulse-cache", cacheState)
	}
	c.JSON(st, out)
}
