package main

// "-selftest FOLDER": hears every sound file there both ways, and notes the words and the time taken.

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// rushed gives a file to the dictation as fast as it takes it.
type rushed struct {
	f    *soundFile
	left int
	end  func()
}

func (r *rushed) read(b []float32) (int, error) {
	n, err := r.f.read(b[:rate/10])
	if err != nil {
		if r.left -= rate / 10; r.left < 0 {
			r.end()
			return 0, nil
		}
		clear(b[:rate/10])
		return rate / 10, nil
	}
	return n, nil
}
func (r *rushed) close() { r.f.close() }

func selftest(dir, speech string, people int) {
	out, err := os.Create(filepath.Join(dir, "selftest.txt"))
	if err != nil {
		stopWith(err.Error())
	}
	defer out.Close()
	say := func(f string, v ...any) { fmt.Fprintf(io.MultiWriter(out, os.Stdout), f+"\r\n", v...) }
	m := &models{dir: speech, files: modelFiles}
	t := time.Now()
	if !m.ready() && !fake {
		say("getting the speech files")
		if err := m.fetch(func() {}); err != nil {
			say("FAILED: %v", err)
			return
		}
		say("got and checked them in %.0f s", time.Since(t).Seconds())
	}
	t = time.Now()
	wl := openWords(filepath.Join(dir, "words.json"))
	say("words it knows: %q", wl.hints())
	e, err := loadEngine(m, wl.hints())
	if err != nil {
		say("FAILED: %v", err)
		return
	}
	say("awake in %.1f s", time.Since(t).Seconds())
	names, std := mics()
	say("microphones: %d, one is Windows' own choice: %v", len(names), std != "")
	fs, _ := filepath.Glob(filepath.Join(dir, "*.*"))
	for _, p := range fs {
		if x := strings.ToLower(filepath.Ext(p)); x != ".wav" && x != ".mp3" && x != ".flac" {
			continue
		}
		s, err := openSound(p)
		if err != nil {
			say("\r\n== %s: %v", filepath.Base(p), err)
			continue
		}
		secs := float64(s.frames) / rate
		say("\r\n== %s, %.1f s", filepath.Base(p), secs)
		t := time.Now()
		var text string
		_, err = transcribe(e, s, s.frames, people, nil, wl.fix, func(v event) {
			if v.K == "again" {
				say("WHO\r\n%s", strings.ReplaceAll(v.Text, "\n", "\r\n"))
				return
			}
			if v.Para {
				text += "\r\n"
			}
			text = join(text, v.Text)
		})
		say("FILE  %.1f s %v\r\n%s", time.Since(t).Seconds(), err, text)

		s, _ = openSound(p)
		src := &rushed{f: s, left: 4 * rate}
		var mu sync.Mutex
		done, first := []string{}, []string{}
		t = time.Now()
		ready := make(chan struct{})
		var d *dictation
		src.end = func() { <-ready; d.end() }
		var who *company
		if people >= 0 {
			who = &company{most: people}
		}
		d = startDictation(e, src, wl.fix, who, nil, func(v event) {
			mu.Lock()
			defer mu.Unlock()
			if v.K == "live" && v.Loose != "" {
				first = append(first, v.Loose)
			}
			if v.K == "done" {
				done = append(done, fmt.Sprintf("[%d] %s", v.ID, v.Text))
			}
		})
		close(ready)
		<-d.done
		say("LIVE  %.1f s, %d updates\r\n%s", time.Since(t).Seconds(), len(first), strings.Join(done, "\r\n"))
		if len(first) > 0 {
			say("as first heard, the longest: %s", longest(first))
		}
	}
	if b, err := os.ReadFile(filepath.Join(dir, "read.txt")); err == nil {
		saytest(dir, speech, strings.TrimSpace(string(b)), e, say)
	}
	say("\r\nfinished")
}

func longest(a []string) (m string) {
	for _, s := range a {
		if len(s) > len(m) {
			m = s
		}
	}
	return
}

// saytest has every voice read a text, and listens to what it said.
func saytest(dir, speech, text string, e *engine, say func(string, ...any)) {
	s := &speaker{m: &models{dir: speech, files: sayFiles}}
	t := time.Now()
	if !s.m.ready() {
		if err := s.m.fetch(func() {}); err != nil {
			say("FAILED: %v", err)
			return
		}
		say("\r\ngot the voices in %.0f s", time.Since(t).Seconds())
	}
	os.MkdirAll(filepath.Join(dir, "read"), 0o755)
	for i, v := range sayVoices {
		t := time.Now()
		a, hz := s.say(speakable(text), v.ID, 1, func() bool { return false })
		if hz == 0 {
			say("== %s FAILED", v.Name)
			continue
		}
		took := time.Since(t).Seconds()
		p := filepath.Join(dir, "read", v.ID+".wav")
		os.WriteFile(p, wav(a, hz), 0o644)
		f, err := openSound(p)
		if err != nil {
			say("== %s: %v", v.Name, err)
			continue
		}
		heard := ""
		transcribe(e, f, f.frames, -1, nil, func(s string) string { return s }, func(v event) { heard = join(heard, v.Text) })
		if i == 0 {
			ws, _ := e.passage(resample(a, hz))
			say("when each word is said: %v", ws)
		}
		say("== %s: %.1f s of speech in %.1f s\r\n%s", v.Name, float64(len(a))/float64(hz), took, heard)
	}
}
