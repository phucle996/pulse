package main

import (
	"pulse/internal/pulsekit"

	"github.com/phucle996/velda-pack/go/velda"
)

type NotifyHandler struct {
	svc *NotifyService
}

func (h *NotifyHandler) RegisterRoutes(app *velda.App) {
	app.Use(velda.CORS("*"))
	app.GET("/healthz", h.Health)
	app.GET("/api/social/notifications", h.List)
	app.POST("/api/social/notifications/read", h.MarkRead)
	app.GET("/api/social/notifications/stream", h.Stream)
}

func (h *NotifyHandler) Health(c *velda.Ctx) {
	c.JSON(200, `{"status":"ok","service":"pulse-notify","runtime":"velda-pack"}`)
}

func (h *NotifyHandler) List(c *velda.Ctx) {
	user, ok := pulsekit.ResolveUser(c)
	if !ok {
		pulsekit.WriteError(c, 401, "missing or invalid bearer token")
		return
	}
	limit := pulsekit.ClampInt(c.Query("limit"), 20, 1, 50)
	st, out := h.svc.ListInbox(user, limit)
	c.JSON(st, out)
}

func (h *NotifyHandler) MarkRead(c *velda.Ctx) {
	user, ok := pulsekit.ResolveUser(c)
	if !ok {
		pulsekit.WriteError(c, 401, "missing or invalid bearer token")
		return
	}
	st, out := h.svc.MarkAllRead(user)
	c.JSON(st, out)
}

func (h *NotifyHandler) Stream(c *velda.Ctx) {
	if _, ok := pulsekit.ResolveUser(c); !ok {
		pulsekit.WriteError(c, 401, "missing or invalid bearer token")
		return
	}
	c.ResHeader("cache-control", "no-cache")
	c.Raw(200, "text/event-stream", []byte(": connected\n\n"))
}
