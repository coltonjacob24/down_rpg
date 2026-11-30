package ui

import (
	"math/rand"
	"time"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/coltonjacob24/down_rpg/internal/audio"
	"github.com/coltonjacob24/down_rpg/internal/game"
	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

const (
	minWidth  = 70
	minHeight = 20
)

type Screen int

const (
	MainMenu Screen = iota
	CharacterSelect
	CustomCharacter
	Playing
)

var mainMenuOptions = []string{
	"New Game",
	"Character",
	"Quit",
}

type Model struct {
	screen                Screen
	menuSelection         int
	characterSelection    int
	selectedCharacterIcon string
	customCharacterInput  textinput.Model
	customCharacterError  string

	width  int
	height int

	ready bool

	input        textinput.Model
	movementMode bool
	output       viewport.Model
	messages     []string

	floor                  *world.Floor
	player                 *game.Player
	entities               *game.FloorEntities
	floorNumber            int
	auditoryScheduler      *game.AuditoryScheduler
	auditoryRNG            *rand.Rand
	auditoryCycle          *game.AuditoryEventCycle
	environmentalScheduler *game.EnvironmentalSoundScheduler
	environmentalRNG       *rand.Rand
	environmentalCycle     *game.EnvironmentalSoundCycle
	audioManager           *audio.Manager

	elapsedMinutes int

	mapWidth    int
	statsWidth  int
	inputWidth  int
	outputWidth int

	topHeight       int
	bottomHeight    int
	inventoryHeight int

	visible  [][]bool
	explored [][]bool
}

func NewModel() Model {
	customInput := textinput.New()
	customInput.Placeholder = "Enter one ASCII character"
	customInput.Prompt = ">"
	customInput.SetWidth(5)
	customInput.CharLimit = 1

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

	messages := []string{}

	model := Model{
		screen:                 MainMenu,
		menuSelection:          0,
		characterSelection:     0,
		selectedCharacterIcon:  "@",
		customCharacterInput:   customInput,
		input:                  input,
		output:                 output,
		messages:               messages,
		floorNumber:            1,
		auditoryScheduler:      game.NewAuditoryScheduler(),
		auditoryRNG:            rand.New(rand.NewSource(time.Now().UnixNano())),
		auditoryCycle:          game.NewAuditoryEventCycle(),
		environmentalScheduler: game.NewEnvironmentalSoundScheduler(),
		environmentalRNG:       rand.New(rand.NewSource(time.Now().UnixNano())),
		environmentalCycle:     game.NewEnvironmentalSoundCycle(),
		audioManager:           audio.NewManager("assets/audio"),
	}

	return model
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

// Close releases audio resources after Bubble Tea exits.
func (m Model) Close() error {
	if m.audioManager == nil {
		return nil
	}

	return m.audioManager.Close()
}
