package ui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/coltonjacob24/down_rpg/internal/game"
	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

const (
	minWidth  = 70
	minHeight = 20
)

type Model struct {
	width  int
	height int

	ready bool

	input        textinput.Model
	movementMode bool
	output       viewport.Model
	messages     []string

	floor       *world.Floor
	player      *game.Player
	floorNumber int

	mapWidth    int
	statsWidth  int
	inputWidth  int
	outputWidth int

	topHeight    int
	bottomHeight int
}

func NewModel() Model {
	input := textinput.New()
	input.Placeholder = "Enter a command... (Tab for movement)"
	input.Prompt = "> "
	input.SetWidth(30)
	input.Focus()

	output := viewport.New(
		viewport.WithWidth(1),
		viewport.WithHeight(1),
	)

	output.SoftWrap = true

	messages := []string{
		"Welcome to Down.",
		"",
		"You awaken in the darkness of the underground.",
		"Find your way through the caverns.",
		"",
		"Type 'help' to see available commands.",
		"Press Tab to switch between commands and movement.",
	}

	// Generate the initial dungeon floor.
	config := world.DefaultGeneratorConfig()

	generator, err := world.NewGenerator(config)
	if err != nil {
		messages = append(messages, fmt.Sprintf("World generation error: %v", err))
	}

	var floor *world.Floor
	var player *game.Player

	if generator != nil {
		floor, err = generator.Generate(time.Now().UnixNano())
		if err != nil {
			messages = append(messages, fmt.Sprintf("Floor generation error: %v", err))
		} else {
			player, err = game.NewPlayer(floor)
			if err != nil {
				messages = append(messages, fmt.Sprintf("Player initialization error: %v", err))
			}
		}
	}

	output.SetContent(strings.Join(messages, "\n"))

	return Model{
		input:       input,
		output:      output,
		messages:    messages,
		floor:       floor,
		floorNumber: 1,
		player:      player,
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}
