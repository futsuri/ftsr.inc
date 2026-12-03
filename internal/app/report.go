package app

import (
	"complex/internal/ui"
	"log"
	"strconv"
	"strings"
)

// NonInteractive определяет запрошенный CLI/тестовый режим и не открывает диалог при ошибке его запуска.
func NonInteractive(args []string) bool {
	values := map[string]bool{}
	for _, arg := range args {
		if arg == "--" {
			break
		}
		if !strings.HasPrefix(arg, "-") {
			continue
		}
		name, value, explicit := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		switch name {
		case "headless", "demo-helper", "version":
			enabled := true
			if explicit {
				parsed, err := strconv.ParseBool(value)
				if err == nil {
					enabled = parsed
				}
			}
			values[name] = enabled
		case "help", "h":
			return true
		}
	}
	return values["headless"] || values["demo-helper"] || values["version"]
}

// ReportError сохраняет диагностику в stderr и показывает собственный диалог только для GUI-запуска.
func ReportError(args []string, err error) {
	log.Print(err)
	if !NonInteractive(args) {
		ui.ShowStartupError(err)
	}
}
