package main

import "github.com/phucle996/velda-pack/go/velda"

func init() {
	velda.Register(func(app *velda.App) {
		repo := &AuthRepo{}
		svc := &AuthService{repo: repo}
		h := &AuthHandler{svc: svc}
		h.RegisterRoutes(app)
	})
}

func main() {
	velda.Run("127.0.0.1:9101")
}
