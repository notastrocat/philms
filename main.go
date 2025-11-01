package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	// "net/http"

	// tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	// pastel red
	ErrStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#ff6f91"))

	// pastel blue
	InfoStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#6ec1e4"))

	// pastel yellow
	WarnStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#fff685"))

	// pastel green
	SuccessStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#b5ead7"))
)

// [TODO] provide a test for COLORTERM variable and its effects
// something like a colored block of generic terminal color (256 colors) and right next to it another block of color that uses truecolor values.

// func testTrueColorSupport()

var (
	_type = flag.String("type", "", "playing/popular/top/upcoming")
)

func main() {
	colorTerm, isSet := os.LookupEnv("COLORTERM")
	if !isSet || colorTerm != "truecolor" {
		fmt.Println(WarnStyle.Render("This application requires a terminal that supports true color."))
		fmt.Println(InfoStyle.Render("Trying to set COLORTERM variable to 'truecolor'."))

		err := os.Setenv("COLORTERM", "truecolor")
		if err != nil {
			fmt.Println(ErrStyle.Render(fmt.Sprintf("Failed to set COLORTERM variable: %v", err)))
		}

		fmt.Println(InfoStyle.Render("COLORTERM variable set to 'truecolor'. If the effects do not take place, please set it manually."))
	}

	fmt.Println()
	fmt.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("#fafafa")).Background(lipgloss.Color("#7d56f4")).Italic(true).Render("Welcome to philms!"))
	fmt.Println()

	InitClient()

	flag.Parse()

	if *_type != "" {
		switch strings.ToLower(*_type) {
		case "playing":
			NowPlaying()
		case "popular":
			Populars()
		case "top":
			TopRated()
		case "upcoming":
			Upcoming()
		default:
			fmt.Println(ErrStyle.Render("Invalid type provided. Please specify from popular/playing/top/upcoming."))
		}
	} else if *_type == "" || _type == nil {
		fmt.Println(ErrStyle.Render("No type provided. Please use the -type flag to specify a list of movies from popular/playing/top/upcoming."))
	}

	// if _, err := tea.NewProgram(InitialTextModel()).Run(); err != nil {
	// 	fmt.Printf("could not start program: %s\n", err)
	// 	os.Exit(1)
	// }

	if MovieInput != "" && MovieInput != " " {
		// Search(MovieInput)
	}

	// GetMovie(297802)
}
