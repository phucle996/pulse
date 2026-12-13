package main

import "github.com/phucle996/velda-pack/go/velda"

func main() {
	app := velda.New()

	repo := &NotifyRepo{}
	svc := &NotifyService{repo: repo}
	h := &NotifyHandler{svc: svc}
	h.RegisterRoutes(app)

	app.Run(velda.Container)
}
