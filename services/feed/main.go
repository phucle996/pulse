package main

import "github.com/phucle996/velda-pack/go/velda"

func main() {
	app := velda.New()

	repo := &FeedRepo{}
	svc := &FeedService{repo: repo}
	h := &FeedHandler{svc: svc}
	h.RegisterRoutes(app)

	app.Run(velda.Container)
}
