package main

import (
	"complex/internal/ui"
	"log"
)

func main() {
	if err := ui.Run("Client"); err != nil {
		log.Fatal(err)
	}
}
