package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// A recording made in two goes is one sound with one list of words, whole even if Pallas is cut off
func TestTape(t *testing.T) {
	d := t.TempDir()
	n := notes{dir: filepath.Join(d, "notes"), docs: filepath.Join(d, "docs"), sounds: filepath.Join(d, "sounds")}
	tone := make([]float32, rate)
	for i := range tone {
		tone[i] = float32(math.Sin(float64(i) / 9))
	}
	for go_ := range 2 {
		tp, err := n.tape("abcdef12")
		if err != nil {
			t.Fatal(err)
		}
		for range 6 {
			tp.add(tone)
		}
		if b, _ := os.ReadFile(n.sound("abcdef12")); !bytes.Equal(b[40:44], wavHeader(int64(go_*12+12)*rate)[40:44]) {
			t.Error("cut off now, it couldn't be played")
		}
		tp.heard([]word{{2.5, "moon"}, {1, "The"}})
		if err := tp.close(); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(n.sound("abcdef12"))
	if len(b) != wavHead+12*rate*2 || !bytes.Equal(b[:wavHead], wavHeader(12*rate*2)) {
		t.Error("the sound isn't whole", len(b))
	}
	var l [][2]any
	w, _ := os.ReadFile(filepath.Join(n.sounds, "abcdef12.words"))
	json.Unmarshal(w, &l)
	if len(l) != 4 || l[0][1] != "The" || l[2][0] != 7.0 || l[3][0] != 8.5 {
		t.Error(string(w))
	}
	s, err := openSound(n.sound("abcdef12"))
	if err != nil || s.frames != 12*rate {
		t.Error("it doesn't open", err)
	}
	if err == nil {
		s.close()
	}
	one, err1 := n.saveSound("abcdef12", `The: moon`)
	two, err2 := n.saveSound("abcdef12", `The: moon`)
	if err1 != nil || err2 != nil || filepath.Base(one) != "The  moon.wav" || filepath.Base(two) != "The  moon (2).wav" {
		t.Error(one, two, err1, err2)
	}
	// a recording that was opened is never added to
	for _, x := range []string{"opened01.mp3", "opened02.wav"} {
		os.WriteFile(filepath.Join(n.sounds, x), []byte("RIFF, but not one of ours, and long enough to have a head of its own"), 0o600)
		if _, err := n.tape(x[:8]); !errors.Is(err, errOtherSound) {
			t.Error(x, err)
		}
	}
	if n.dropSound("abcdef12") != nil || n.sound("abcdef12") != "" {
		t.Error("it's still there")
	}
}
