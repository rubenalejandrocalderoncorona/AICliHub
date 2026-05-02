package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/rubenalejandrocalderoncorona/aicilhub/tui/internal/tui"
	"github.com/rubenalejandrocalderoncorona/aicilhub/tui/internal/tui/client"
)

func main() {
	serverURL := os.Getenv("AICILHUB_SERVER")
	if serverURL == "" {
		serverURL = "http://localhost:8766"
	}

	c := client.New(serverURL)

	p := tea.NewProgram(
		tui.New(c),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		log.Fatal(err)
	}
}
