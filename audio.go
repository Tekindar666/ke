package ke

import (
	"errors"

	"github.com/veandco/go-sdl2/mix"
)

var errAudioNotOpen = errors.New("ke: audio is not open yet; load music and sounds in Game.Start")

var audioOpen bool

func openAudio() error {
	if err := mix.Init(mix.INIT_OGG | mix.INIT_MP3); err != nil {
		return err
	}
	if err := mix.OpenAudio(44100, mix.DEFAULT_FORMAT, 2, 1024); err != nil {
		mix.Quit()
		return err
	}
	audioOpen = true
	return nil
}

func closeAudio() {
	audioOpen = false
	mix.CloseAudio()
	mix.Quit()
}

// mixVolume turns a 0.0–1.0 volume into SDL_mixer's 0–128 scale.
func mixVolume(v float64) int {
	return int(min(max(v, 0), 1) * mix.MAX_VOLUME)
}
