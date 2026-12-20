package ke

import (
	"fmt"

	"github.com/veandco/go-sdl2/mix"
)

// Music is a long track, like a background song. It is streamed from
// its file while playing, so it doesn't sit in memory all at once.
//
// Only one piece of music plays at a time. The package functions
// [PauseMusic], [ResumeMusic], [StopMusic] and [SetMusicVolume] act on
// whichever music is playing.
type Music struct {
	m *mix.Music
}

// LoadMusic loads a music file (OGG, MP3 or WAV).
// Call it from [Game.Start] or later, once audio is open.
func LoadMusic(path string) (*Music, error) {
	if !audioOpen {
		return nil, errAudioNotOpen
	}
	m, err := mix.LoadMUS(path)
	if err != nil {
		return nil, fmt.Errorf("ke: load music %q: %w", path, err)
	}
	return &Music{m: m}, nil
}

// Play starts m from the beginning and loops it forever,
// replacing any music that is already playing.
func (m *Music) Play() {
	m.m.Play(-1)
}

// PauseMusic pauses the playing music. [ResumeMusic] continues it.
func PauseMusic() {
	mix.PauseMusic()
}

// ResumeMusic continues music paused with [PauseMusic].
func ResumeMusic() {
	mix.ResumeMusic()
}

// StopMusic stops the playing music. Play starts it again from the beginning.
func StopMusic() {
	mix.HaltMusic()
}

// SetMusicVolume sets the music volume from 0.0 (silent) to 1.0 (full).
// Values outside that range are clamped.
func SetMusicVolume(v float64) {
	mix.VolumeMusic(mixVolume(v))
}
