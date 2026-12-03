package main

import (
	"complex/internal/app"
	"log"
	"os"
)

func main() {
	if err := app.Run("Client", os.Args[1:], os.Stdout); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
