//go:build fake

package main

// A stand-in that "hears" made-up words, to try the window without the speech files.

import (
	"strings"
	"time"
)

var script = strings.Fields("The probe slipped behind Titan just before dawn. Wren counted the seconds aloud, waiting for the signal to come back. Nothing yet. Then the static thinned, and somewhere under it a voice was humming.")

type engine struct{}

var hintScore float32

func loadEngine(*models, []string) (*engine, error) {
	time.Sleep(300 * time.Millisecond)
	return &engine{}, nil
}
func heardWords(n int) string {
	k := n / rate * 5 / 2
	var out []string
	for i := 0; i < k; i++ {
		out = append(out, script[i%len(script)])
	}
	return strings.Join(out, " ")
}
func (e *engine) expect([]string) {}
func (e *engine) passage(a []float32) ([]word, string) {
	time.Sleep(200 * time.Millisecond)
	t := heardWords(len(a))
	var ws []word
	for i, w := range strings.Fields(t) {
		ws = append(ws, word{float64(i) * .4, w})
	}
	return ws, t
}
func (e *engine) turns(a []float32, _ int, _ float32) (out []turn) {
	for i := 0; i*6*rate < len(a); i++ {
		out = append(out, turn{float64(i * 6), float64(i*6 + 6), i % 2})
	}
	return
}
func (e *engine) print(a []float32) []float32 { return []float32{1, float32(len(a) % 2)} }

type listener struct{ n int }

func (e *engine) listen() *listener         { return &listener{} }
func (l *listener) hear(a []float32) string { l.n += len(a); return strings.ToLower(heardWords(l.n)) }
func (l *listener) paused() bool            { return l.n > rate*6 }
func (l *listener) reset()                  { l.n = 0 }
func (l *listener) finish() string          { return strings.ToLower(heardWords(l.n)) }
func (l *listener) close()                  {}
