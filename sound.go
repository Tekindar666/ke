package ke

import (
	"fmt"

	"github.com/veandco/go-sdl2/mix"
)

// Sound is a short sound effect, like a hit or a beep.
// It is fully loaded into memory so it can start instantly,
// and several sounds can play at the same time.
type Sound struct {
	c *mix.Chunk
}

// LoadSound loads a sound file (WAV, OGG or MP3).
// Call it from [Game.Start] or later, once audio is open.
func LoadSound(path string) (*Sound, error) {
	if !audioOpen {
		return nil, errAudioNotOpen
	}
	c, err := mix.LoadWAV(path)
	if err != nil {
		return nil, fmt.Errorf("ke: load sound %q: %w", path, err)
	}
	return &Sound{c: c}, nil
}

// Play plays s once. It returns right away; the sound plays in the
// background and may overlap other sounds. If too many sounds are
// already playing, this one is skipped.
func (s *Sound) Play() {
	s.c.Play(-1, 0)
}

// SetVolume sets the volume of s from 0.0 (silent) to 1.0 (full).
// Values outside that range are clamped.
func (s *Sound) SetVolume(v float64) {
	s.c.Volume(mixVolume(v))
}
