package ke

import (
	"errors"
	"testing"
)

func TestMixVolume(t *testing.T) {
	tests := []struct {
		in   float64
		want int
	}{
		{0, 0},
		{0.5, 64},
		{1, 128},
		{-1, 0},
		{2, 128},
	}
	for _, tt := range tests {
		if got := mixVolume(tt.in); got != tt.want {
			t.Errorf("mixVolume(%v) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestLoadBeforeAudioOpen(t *testing.T) {
	if _, err := LoadMusic("song.ogg"); !errors.Is(err, errAudioNotOpen) {
		t.Errorf("LoadMusic before Run: err = %v, want errAudioNotOpen", err)
	}
	if _, err := LoadSound("hit.wav"); !errors.Is(err, errAudioNotOpen) {
		t.Errorf("LoadSound before Run: err = %v, want errAudioNotOpen", err)
	}
}
