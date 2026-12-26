package main

import "github.com/Tekindar666/ke"

type rv struct {
	ke.Rect
	speed float64 // forward speed in pixels per second, never below 0

	// all per second
	acc      float64
	brake    float64
	drag     float64
	maxSpeed float64
	minSteer float64
	maxSteer float64
}

var (
	rvBodyColor  = ke.Color{R: 0xE5, G: 0xE9, B: 0xF0}
	rvFrontColor = ke.Color{R: 0xBF, G: 0x61, B: 0x6A}
)

func (r *rv) draw(s *ke.Screen, cam camera) {
	x, y := cam.toScreen(r.X, r.Y)
	w, h := int(r.W), int(r.H)
	s.FillRect(x, y, w, h, rvBodyColor)
	s.FillRect(x+3, y+3, w-6, 6, rvFrontColor)
}

func (r *rv) drive(throttle float64, braking bool, steer float64, world *tileMap) {
	r.updateSpeed(throttle, braking)
	dx, dy := r.velocity(steer)

	_, blockedY := world.slide(&r.Rect, dx*ke.Dt, dy*ke.Dt)
	if blockedY {
		r.speed = 0
	}
}

func (r *rv) updateSpeed(throttle float64, braking bool) {
	switch {
	case braking:
		r.speed -= r.brake * ke.Dt
	case throttle > 0:
		r.speed += r.acc * min(throttle, 1) * ke.Dt
	default:
		r.speed -= r.drag * ke.Dt
	}
	r.speed = min(max(r.speed, 0), r.maxSpeed)
}

func (r *rv) velocity(steer float64) (dx, dy float64) {
	steer = min(max(steer, -1), 1)
	fraction := 0.0
	if r.maxSpeed > 0 {
		fraction = r.speed / r.maxSpeed
	}
	sideways := r.minSteer + (r.maxSteer-r.minSteer)*fraction
	return steer * sideways, -r.speed
}
