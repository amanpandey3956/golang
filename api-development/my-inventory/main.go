package main

import (
	"log"
)

func main() {
	app := App{}
	if err := app.Initialize(); err != nil {
		log.Fatal(err)
	}

	// Register HTTP routes.
	app.handleRoutes()

	// Start the server on localhost at port 3000.
	app.Run("localhost:3000")
}
