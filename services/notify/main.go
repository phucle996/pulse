package main

import "github.com/phucle996/velda-pack/go/velda"

func init() {
	velda.Register(func(app *velda.App) {
		repo := &NotifyRepo{}
		svc := &NotifyService{repo: repo}
		h := &NotifyHandler{svc: svc}
		h.RegisterRoutes(app)
	})
}

func main() {
	velda.Run("127.0.0.1:9105")
}
