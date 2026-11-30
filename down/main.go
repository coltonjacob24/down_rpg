package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/coltonjacob24/down_rpg/internal/ui"
)

func main() {
	app := ui.NewModel()

	if _, err := tea.NewProgram(app).Run(); err != nil {
		_ = app.Close()

		fmt.Fprintf(os.Stderr, "Error running application: %v\n", err)
		os.Exit(1)
	}

	if err := app.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: closing audio: %v\n", err)
	}
}
