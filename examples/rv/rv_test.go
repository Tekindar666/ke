package main

import (
	"math"
	"testing"

	"github.com/Tekindar666/ke"
)

func testRV(speed float64) rv {
	return rv{speed: speed, acc: 128, brake: 256, drag: 64, maxSpeed: 200, minSteer: 20, maxSteer: 120}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestUpdateSpeed(t *testing.T) {
	tests := []struct {
		name     string
		speed    float64
		throttle float64
		braking  bool
		want     float64
	}{
		{"throttle speeds up", 100, 1, false, 100 + 128*ke.Dt},
		{"half throttle", 100, 0.5, false, 100 + 64*ke.Dt},
		{"brake slows down", 100, 0, true, 100 - 256*ke.Dt},
		{"brake wins over throttle", 100, 1, true, 100 - 256*ke.Dt},
		{"drag when coasting", 100, 0, false, 100 - 64*ke.Dt},
		{"never below 0", 0.1, 0, true, 0},
		{"never above maxSpeed", 199.9, 1, false, 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := testRV(tt.speed)
			r.updateSpeed(tt.throttle, tt.braking)
			if !near(r.speed, tt.want) {
				t.Errorf("speed = %v, want %v", r.speed, tt.want)
			}
		})
	}
}

func TestOverlapsWall(t *testing.T) {
	m, err := parseMap("...\n.#.\n...")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		r    ke.Rect
		want bool
	}{
		{"on grass", ke.Rect{X: 0, Y: 0, W: 16, H: 16}, false},
		{"touching the wall's edge", ke.Rect{X: 0, Y: 16, W: 16, H: 16}, false},
		{"one pixel into the wall", ke.Rect{X: 1, Y: 16, W: 16, H: 16}, true},
		{"corner overlaps the wall", ke.Rect{X: 30, Y: 30, W: 4, H: 4}, true},
		{"off the map", ke.Rect{X: -1, Y: 0, W: 4, H: 4}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := m.overlapsWall(tt.r); got != tt.want {
				t.Errorf("overlapsWall(%+v) = %v, want %v", tt.r, got, tt.want)
			}
		})
	}
}

func TestDriveStopsAtWall(t *testing.T) {
	m, err := parseMap("#\n.\n.\n.\n.")
	if err != nil {
		t.Fatal(err)
	}
	r := testRV(200)
	r.Rect = ke.Rect{X: 0, Y: 48, W: 16, H: 32}

	for range ke.TickRate {
		r.drive(1, false, 0, m)
	}
	if r.Y < 16 {
		t.Errorf("RV went into the wall: Y = %v", r.Y)
	}
	if r.speed != 0 {
		t.Errorf("speed = %v after hitting the wall, want 0", r.speed)
	}
}

func TestDriveSlidesAlongWall(t *testing.T) {
	m, err := parseMap("#..\n...\n...")
	if err != nil {
		t.Fatal(err)
	}
	r := testRV(0)
	r.Rect = ke.Rect{X: 0, Y: 16, W: 16, H: 16}

	r.drive(1, false, 1, m)
	if r.X <= 0 {
		t.Errorf("RV didn't slide sideways: X = %v", r.X)
	}
}

func TestVelocity(t *testing.T) {
	tests := []struct {
		name   string
		speed  float64
		steer  float64
		dx, dy float64
	}{
		{"straight", 100, 0, 0, -100},
		{"stopped still steers a little", 0, 1, 20, 0},
		{"full speed steers most", 200, -1, -120, -200},
		{"half speed steers halfway", 100, 1, 70, -100},
		{"steer is clamped", 0, 5, 20, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := testRV(tt.speed)
			dx, dy := r.velocity(tt.steer)
			if !near(dx, tt.dx) || !near(dy, tt.dy) {
				t.Errorf("velocity = (%v, %v), want (%v, %v)", dx, dy, tt.dx, tt.dy)
			}
		})
	}
}
