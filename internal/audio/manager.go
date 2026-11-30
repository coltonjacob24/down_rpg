package audio

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/ebitengine/oto/v3"
)

const (
	sampleRate = 44100
	channels   = 2
)

var ErrUnsupportedWAV = errors.New(
	"unsupported WAV: expected 16-bit PCM, 44100 Hz, mono or stereo",
)

// Manager owns the audio output context and active players.
type Manager struct {
	mu          sync.Mutex
	root        string
	ctx         *oto.Context
	players     []*oto.Player
	ambient     map[string]*oto.Player
	music       *oto.Player
	sfxVolume   float64
	musicVolume float64
	closed      bool
	initErr     error
}

func NewManager(assetRoot string) *Manager {
	m := &Manager{
		root:        assetRoot,
		ambient:     make(map[string]*oto.Player),
		sfxVolume:   0.8,
		musicVolume: 0.55,
	}

	// Don't initialize the audio device until assets exist.
	if !containsWAV(assetRoot) {
		return m
	}

	ctx, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:      sampleRate,
		ChannelCount:    channels,
		Format:          oto.FormatSignedInt16LE,
		ApplicationName: "DOWN",
	})
	if err != nil {
		m.initErr = err
		return m
	}

	<-ready

	if err := ctx.Err(); err != nil {
		m.initErr = err
		return m
	}

	m.ctx = ctx
	return m
}

func containsWAV(root string) bool {
	found := false

	_ = filepath.WalkDir(root, func(
		path string,
		entry os.DirEntry,
		err error,
	) error {
		if err != nil {
			return nil
		}

		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".wav" {
			found = true
			return filepath.SkipAll
		}

		return nil
	})

	return found
}

// Err reports an audio initialization error.
func (m *Manager) Err() error {
	if m == nil {
		return nil
	}
	return m.initErr
}

func (m *Manager) SetSFXVolume(volume float64) {
	if m == nil {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.sfxVolume = clamp(volume, 0, 1)
}

func (m *Manager) SetMusicVolume(volume float64) {
	if m == nil {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.musicVolume = clamp(volume, 0, 1)
}

// PlayEffect plays a one-shot effect from effects/.
func (m *Manager) PlayEffect(id string) {
	m.play(filepath.Join("effects", id+".wav"), false, false, 1)
}

// PlayFootstep plays a footstep sound.
func (m *Manager) PlayFootstep(id string) {
	m.play(
		filepath.Join("effects", "footsteps", id+".wav"),
		false,
		false,
		1,
	)
}

// PlayEnemy plays an enemy-specific sound.
func (m *Manager) PlayEnemy(id string) {
	m.play(
		filepath.Join("effects", "enemies", id+".wav"),
		false,
		false,
		1,
	)
}

// PlayPsychological plays a sanity-related sound.
func (m *Manager) PlayPsychological(id string) {
	m.play(
		filepath.Join("effects", "psychological", id+".wav"),
		false,
		false,
		1,
	)
}

// PlayEnvironment plays an environmental sound with distance attenuation
// and stereo panning.
//
// horizontalOffset is sourceX-listenerX.
// Positive values pan right; negative values pan left.
func (m *Manager) PlayEnvironment(
	id string,
	distance int,
	horizontalOffset int,
) {
	attenuation := 1.0 / (1.0 + float64(max(0, distance))*0.12)
	pan := clamp(float64(horizontalOffset)/8, -1, 1)

	m.play(
		filepath.Join("effects", "environment", id+".wav"),
		false,
		false,
		attenuation,
		pan,
	)
}

// PlayAmbient starts a looping ambient sound.
func (m *Manager) PlayAmbient(id string) {
	m.play(filepath.Join("ambient", id+".wav"), true, false, 1)
}

// PlayMusic replaces the current music track.
func (m *Manager) PlayMusic(id string) {
	if m == nil {
		return
	}

	m.mu.Lock()
	if m.music != nil {
		m.music.PauseAndStopReading()
		m.music = nil
	}
	m.mu.Unlock()

	m.play(filepath.Join("music", id+".wav"), true, true, 1)
}

func (m *Manager) StopAmbient(id string) {
	if m == nil {
		return
	}

	key := filepath.Join("ambient", id+".wav")

	m.mu.Lock()
	defer m.mu.Unlock()

	if player := m.ambient[key]; player != nil {
		player.PauseAndStopReading()
		delete(m.ambient, key)
	}
}

func (m *Manager) StopMusic() {
	if m == nil {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.music != nil {
		m.music.PauseAndStopReading()
		m.music = nil
	}
}

// play loads and starts audio asynchronously so it doesn't block
// the Bubble Tea update loop.
func (m *Manager) play(
	relative string,
	loop bool,
	music bool,
	attenuation float64,
	pan ...float64,
) {
	if m == nil {
		return
	}

	go func() {
		path := filepath.Join(m.root, filepath.Clean(relative))

		pcm, err := loadWAV(path)
		if err != nil {
			// Missing or unsupported assets are intentionally silent.
			return
		}

		if len(pan) > 0 {
			applyPan(pcm, pan[0])
		}

		m.mu.Lock()
		defer m.mu.Unlock()

		if m.closed || m.ctx == nil {
			return
		}

		m.prunePlayersLocked()

		var reader interface {
			Read([]byte) (int, error)
		} = bytes.NewReader(pcm)

		if loop {
			reader = &loopReader{data: pcm}
		}

		player := m.ctx.NewPlayer(reader)

		volume := m.sfxVolume
		if music {
			volume = m.musicVolume
		}

		player.SetVolume(clamp(volume*attenuation, 0, 1))
		player.Play()

		m.players = append(m.players, player)

		if music {
			m.music = player
		}

		if loop && !music {
			m.ambient[relative] = player
		}
	}()
}

func (m *Manager) prunePlayersLocked() {
	active := m.players[:0]

	for _, player := range m.players {
		if player.IsPlaying() {
			active = append(active, player)
		}
	}

	m.players = active
}

// Close stops all audio players and releases the manager's references.
// Oto contexts do not expose a Close method and live for the process lifetime.
func (m *Manager) Close() error {
	if m == nil {
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return nil
	}

	m.closed = true

	for _, player := range m.players {
		player.PauseAndStopReading()
	}

	m.players = nil
	m.ambient = nil
	m.music = nil
	m.ctx = nil

	return nil
}

func clamp(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func (m *Manager) String() string {
	if m == nil {
		return "audio disabled"
	}

	if m.initErr != nil {
		return fmt.Sprintf("audio unavailable: %v", m.initErr)
	}

	if m.ctx == nil {
		return "audio idle (no WAV assets found)"
	}

	return "audio ready"
}
