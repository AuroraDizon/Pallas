//go:build fake

package main

import "math"

type reader struct{}

func openReader(*models, bool) *reader { return &reader{} }
func (r *reader) say(text string, voice int, speed float32) ([]float32, int) {
	a := make([]float32, int(float32(len(text))*24000/40/speed))
	for i := range a {
		a[i] = float32(math.Sin(float64(i)*.06) * .1)
	}
	return a, 24000
}
func (r *reader) close() {}
