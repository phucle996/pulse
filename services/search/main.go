package main

import "github.com/phucle996/velda-pack/go/velda"

func main() {
	app := velda.New()

	repo := &SearchRepo{}
	svc := &SearchService{repo: repo}
	h := &SearchHandler{svc: svc}
	h.RegisterRoutes(app)

	app.Run(velda.Container)
}
