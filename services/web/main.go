package main

import "github.com/phucle996/velda-pack/go/velda"

func init() {
	velda.Register(func(app *velda.App) {
		h := &WebHandler{}
		h.RegisterRoutes(app)
	})
}

func main() {
	velda.Run("127.0.0.1:9100")
}
