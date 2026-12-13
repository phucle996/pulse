package main

import (
	"pulse/internal/pulsekit"

	"github.com/phucle996/velda-pack/go/velda"
)

type AuthHandler struct {
	svc *AuthService
}

func (h *AuthHandler) RegisterRoutes(app *velda.App) {
	app.Use(velda.CORS("*"))
	app.GET("/healthz", h.Health)

	g := app.Group("/api/social/auth")
	g.POST("/register", h.Register)
	g.POST("/login", h.Login)
	g.GET("/me", h.Me)
	g.PATCH("/me", h.UpdateMe)
	g.GET("/users", h.ListUsers)
	g.GET("/users/:username", h.UserProfile)
	g.POST("/users/:username/follow", h.ToggleFollow)
}

func (h *AuthHandler) Health(c *velda.Ctx) {
	c.JSON(200, `{"status":"ok","service":"pulse-auth","runtime":"velda-pack"}`)
}

func (h *AuthHandler) Register(c *velda.Ctx) {
	secret, ok := pulsekit.JWTSecret(c)
	if !ok {
		pulsekit.WriteError(c, 503, "auth secret not configured")
		return
	}
	body := c.Body()
	st, out := h.svc.Register(
		secret,
		pulsekit.ExtractJSONString(body, "username"),
		pulsekit.ExtractJSONString(body, "password"),
		pulsekit.ExtractJSONString(body, "display_name"),
		pulsekit.ExtractJSONString(body, "bio"),
	)
	c.JSON(st, out)
}

func (h *AuthHandler) Login(c *velda.Ctx) {
	secret, ok := pulsekit.JWTSecret(c)
	if !ok {
		pulsekit.WriteError(c, 503, "auth secret not configured")
		return
	}
	body := c.Body()
	st, out := h.svc.Login(
		secret,
		pulsekit.ExtractJSONString(body, "username"),
		pulsekit.ExtractJSONString(body, "password"),
	)
	c.JSON(st, out)
}

func (h *AuthHandler) Me(c *velda.Ctx) {
	user, ok := pulsekit.ResolveUser(c)
	if !ok {
		pulsekit.WriteError(c, 401, "missing or invalid bearer token")
		return
	}
	st, out := h.svc.GetProfile(user, user)
	c.JSON(st, out)
}

func (h *AuthHandler) UpdateMe(c *velda.Ctx) {
	user, ok := pulsekit.ResolveUser(c)
	if !ok {
		pulsekit.WriteError(c, 401, "missing or invalid bearer token")
		return
	}
	body := c.Body()
	st, out := h.svc.UpdateProfile(
		user,
		pulsekit.ExtractJSONString(body, "display_name"),
		pulsekit.ExtractJSONString(body, "bio"),
	)
	c.JSON(st, out)
}

func (h *AuthHandler) ListUsers(c *velda.Ctx) {
	viewer, _ := pulsekit.ResolveUser(c)
	limit := pulsekit.ClampInt(c.Query("limit"), 5, 1, 20)
	st, out := h.svc.ListSuggested(viewer, limit)
	c.JSON(st, out)
}

func (h *AuthHandler) UserProfile(c *velda.Ctx) {
	viewer, _ := pulsekit.ResolveUser(c)
	st, out := h.svc.GetProfile(c.Param("username"), viewer)
	c.JSON(st, out)
}

func (h *AuthHandler) ToggleFollow(c *velda.Ctx) {
	actor, ok := pulsekit.ResolveUser(c)
	if !ok {
		pulsekit.WriteError(c, 401, "missing or invalid bearer token")
		return
	}
	st, out := h.svc.ToggleFollow(actor, c.Param("username"))
	c.JSON(st, out)
}
