package main

import (
	"complex/internal/ui"
	"log"
)

func main() {
	if err := ui.Run("Server"); err != nil {
		log.Fatal(err)
	}
}
