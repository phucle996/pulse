package main

import "github.com/phucle996/velda-pack/go/velda"

func main() {
	app := velda.New()

	repo := &AuthRepo{}
	svc := &AuthService{repo: repo}
	h := &AuthHandler{svc: svc}
	h.RegisterRoutes(app)

	app.Run(velda.Container)
}
