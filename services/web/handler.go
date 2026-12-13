package main

import (
	"path"
	"strings"

	"github.com/phucle996/velda-pack/go/velda"
)

type WebHandler struct{}

func (h *WebHandler) RegisterRoutes(app *velda.App) {
	app.GET("/healthz", h.Health)
	app.GET("/", h.ServeAsset)
	app.GET("/*filepath", h.ServeAsset)
}

func (h *WebHandler) Health(c *velda.Ctx) {
	c.JSON(200, `{"status":"ok","service":"pulse-web","runtime":"velda-pack"}`)
}

func (h *WebHandler) ServeAsset(c *velda.Ctx) {
	reqPath := c.Path()
	clean := strings.TrimPrefix(path.Clean("/"+reqPath), "/")
	if strings.Contains(clean, "..") {
		c.Text(400, "bad path")
		return
	}
	if clean == "" {
		clean = "index.html"
	}

	if asset, ok := staticAssets[clean]; ok {
		if asset.gzip {
			c.ResHeader("content-encoding", "gzip")
			c.ResHeader("vary", "Accept-Encoding")
		}
		if strings.HasPrefix(clean, "_next/static/") {
			c.ResHeader("cache-control", "public, max-age=31536000, immutable")
		} else {
			c.ResHeader("cache-control", "no-cache")
		}
		c.Raw(200, contentTypeFor(clean), asset.data)
		return
	}

	if !strings.Contains(path.Base(clean), ".") {
		if idx, ok := staticAssets["index.html"]; ok {
			c.ResHeader("cache-control", "no-cache")
			c.Raw(200, "text/html; charset=utf-8", idx.data)
			return
		}
	}

	if nf, ok := staticAssets["404.html"]; ok {
		c.Raw(404, "text/html; charset=utf-8", nf.data)
		return
	}
	c.Text(404, "not found")
}

func contentTypeFor(p string) string {
	switch {
	case strings.HasSuffix(p, ".html"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(p, ".js"):
		return "application/javascript; charset=utf-8"
	case strings.HasSuffix(p, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(p, ".json"):
		return "application/json; charset=utf-8"
	case strings.HasSuffix(p, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(p, ".png"):
		return "image/png"
	case strings.HasSuffix(p, ".ico"):
		return "image/x-icon"
	case strings.HasSuffix(p, ".txt"):
		return "text/plain; charset=utf-8"
	default:
		return "application/octet-stream"
	}
}
