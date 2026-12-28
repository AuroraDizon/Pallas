package main

// What was dictated: one small file per note, and text copies in Documents.

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type note struct {
	ID      string            `json:"id"`
	Title   string            `json:"title"`
	Text    string            `json:"text"`
	Created int64             `json:"created"` // milliseconds
	Changed int64             `json:"changed"`
	From    string            `json:"from,omitempty"` // the sound file's name
	Secs    float64           `json:"secs,omitempty"`
	Sound   bool              `json:"sound,omitempty"` // the recording is kept
	Names   map[string]string `json:"names,omitempty"` // who the speakers are
}

type notes struct{ dir, docs, sounds string }

var goodID = regexp.MustCompile(`^[a-z0-9]{6,40}$`)

func (n notes) path(id string) string { return filepath.Join(n.dir, id+".json") }

func (n notes) all() []note {
	out := []note{}
	fs, _ := filepath.Glob(filepath.Join(n.dir, "*.json"))
	for _, f := range fs {
		var v note
		if b, err := os.ReadFile(f); err == nil && json.Unmarshal(b, &v) == nil && goodID.MatchString(v.ID) {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Created > out[j].Created })
	return out
}

func (n notes) put(v note) error {
	if !goodID.MatchString(v.ID) {
		return fmt.Errorf("bad name")
	}
	b, _ := json.MarshalIndent(v, "", " ")
	return writeWhole(n.path(v.ID), b)
}

// writeWhole never leaves half a file behind.
func writeWhole(at string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(at), ".new-*")
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if e := f.Sync(); err == nil {
		err = e
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(f.Name(), at)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}

var badName = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]+`)
var reserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com\d|lpt\d)(\.|$)`)

// saveText writes Documents\Pallas\title.txt, beside an older one rather than over it.
func (n notes) saveText(title, text string) (string, error) {
	name := strings.Trim(badName.ReplaceAllString(title, " "), " .")
	if r := []rune(name); len(r) > 80 {
		name = strings.TrimSpace(string(r[:80]))
	}
	if name == "" || reserved.MatchString(name) {
		name = strings.TrimSpace("Dictation " + name)
	}
	if err := os.MkdirAll(n.docs, 0o755); err != nil {
		return "", err
	}
	b := []byte(strings.ReplaceAll(text, "\n", "\r\n"))
	for i := 1; ; i++ {
		at := filepath.Join(n.docs, name+".txt")
		if i > 1 {
			at = filepath.Join(n.docs, fmt.Sprintf("%s (%d).txt", name, i))
		}
		f, err := os.OpenFile(at, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if os.IsExist(err) {
			if old, e := os.ReadFile(at); e == nil && string(old) == string(b) {
				return at, nil
			}
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(b)
		if e := f.Close(); err == nil {
			err = e
		}
		return at, err
	}
}

type exported struct{ Title, Text string }

// export writes several notes at once: each its own file in a new folder, or one after the other in
// a single file.
func (n notes) export(l []exported, one bool) (string, error) {
	name := "Pallas export " + time.Now().Format("2006-01-02 15.04")
	if one {
		var b strings.Builder
		for i, v := range l {
			if i > 0 {
				b.WriteString("\n\n\n")
			}
			b.WriteString(v.Title + "\n" + strings.Repeat("-", min(len([]rune(v.Title)), 60)) + "\n\n" + strings.TrimSpace(v.Text) + "\n")
		}
		return n.saveText(name, b.String())
	}
	at := filepath.Join(n.docs, name)
	for i := 2; ; i++ {
		if err := os.MkdirAll(n.docs, 0o755); err != nil {
			return "", err
		}
		err := os.Mkdir(at, 0o755)
		if err == nil {
			break
		}
		if !os.IsExist(err) {
			return "", err
		}
		at = filepath.Join(n.docs, fmt.Sprintf("%s (%d)", name, i))
	}
	for _, v := range l {
		if _, err := (notes{docs: at}).saveText(v.Title, v.Text); err != nil {
			return at, err
		}
	}
	return at, nil
}

// A recording is kept beside its note, with the time of every word, so it can be played along with
// the text: sounds/ID.mp3 and sounds/ID.words.
func (n notes) sound(id string) string {
	l, _ := filepath.Glob(filepath.Join(n.sounds, id+".*"))
	for _, p := range l {
		if filepath.Ext(p) != ".words" {
			return p
		}
	}
	return ""
}

func (n notes) keepWords(id string, ws []word) error {
	type timed [2]any
	l := []timed{}
	for _, w := range ws {
		l = append(l, timed{math.Round(w.at*100) / 100, w.s})
	}
	b, _ := json.Marshal(l)
	return writeWhole(filepath.Join(n.sounds, id+".words"), b)
}

// sweep takes away the recordings of notes that were deleted. Only at the start: until then a
// deletion can be undone.
func (n notes) sweep() {
	l, _ := filepath.Glob(filepath.Join(n.sounds, "*.*"))
	for _, p := range l {
		if strings.HasPrefix(filepath.Base(p), ".new-") {
			os.Remove(p) // the PC went off half-way
			continue
		}
		id, _, _ := strings.Cut(filepath.Base(p), ".")
		if !goodID.MatchString(id) {
			continue
		}
		if _, err := os.Stat(n.path(id)); os.IsNotExist(err) {
			os.Remove(p)
		}
	}
}
