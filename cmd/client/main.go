package main

import (
	"complex/internal/app"
	"os"
)

func main() {
	if err := app.Run("Client", os.Args[1:], os.Stdout); err != nil {
		app.ReportError(os.Args[1:], err)
		os.Exit(1)
	}
}
