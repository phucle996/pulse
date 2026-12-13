package main

import "github.com/phucle996/velda-pack/go/velda"

func main() {
	app := velda.New()

	h := &WebHandler{}
	h.RegisterRoutes(app)

	app.Run(velda.Container)
}
