package ke

import "testing"

func TestLogicalSize(t *testing.T) {
	tests := []struct {
		name         string
		outW, outH   int
		minHeight    int
		wantW, wantH int
	}{
		{"macbook fullscreen", 3420, 2146, 480, 855, 536},
		{"1080p", 1920, 1080, 480, 960, 540},
		{"1440p", 2560, 1440, 480, 853, 480},
		{"4k", 3840, 2160, 480, 960, 540},
		{"ultrawide", 3440, 1440, 480, 1146, 480},
		{"screen smaller than wanted", 800, 400, 480, 800, 400},
		{"zero min height", 1920, 1080, 0, 1920, 1080},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, h := logicalSize(tt.outW, tt.outH, tt.minHeight)
			if w != tt.wantW || h != tt.wantH {
				t.Errorf("logicalSize(%d, %d, %d) = %dx%d, want %dx%d",
					tt.outW, tt.outH, tt.minHeight, w, h, tt.wantW, tt.wantH)
			}
		})
	}
}
