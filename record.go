package main

// Keeping the sound of a dictation, when "Record" is switched on (it's off to begin with): it's written beside the
// note while it's said, sounds/ID.wav, with the time of each word in ID.words, just like a recording that was opened.
// Talking on in the same note goes on at the end of the same recording.

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

const wavHead = 44

type tape struct {
	mu    sync.Mutex
	f     *os.File
	notes notes
	id    string
	size  int64 // bytes of sound in it
	from  float64
	words []word
	fresh int // since the length in its head was last put right
	bad   error
}

var errOtherSound = errors.New("other")

func wavHeader(size int64) []byte {
	h := make([]byte, wavHead)
	copy(h, "RIFF")
	binary.LittleEndian.PutUint32(h[4:], uint32(size+36))
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)
	binary.LittleEndian.PutUint16(h[20:], 1)
	binary.LittleEndian.PutUint16(h[22:], 1)
	binary.LittleEndian.PutUint32(h[24:], rate)
	binary.LittleEndian.PutUint32(h[28:], rate*2)
	binary.LittleEndian.PutUint16(h[32:], 2)
	binary.LittleEndian.PutUint16(h[34:], 16)
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], uint32(size))
	return h
}

// ours says whether a file is a recording made here, and so can go on
func ours(at string) bool {
	f, err := os.Open(at)
	if err != nil {
		return false
	}
	defer f.Close()
	h := make([]byte, wavHead)
	if _, err := io.ReadFull(f, h); err != nil {
		return false
	}
	want := wavHeader(0)
	copy(h[4:8], want[4:8])
	copy(h[40:], want[40:])
	return string(h) == string(want)
}

func (n notes) tape(id string) (*tape, error) {
	if !goodID.MatchString(id) {
		return nil, errors.New("bad name")
	}
	t := &tape{notes: n, id: id}
	at := n.sound(id)
	if at != "" && !(filepath.Ext(at) == ".wav" && ours(at)) {
		return nil, errOtherSound // the note came from a sound file: that one stays as it is
	}
	if at == "" {
		at = filepath.Join(n.sounds, id+".wav")
	} else if b, err := os.ReadFile(filepath.Join(n.sounds, id+".words")); err == nil {
		var l [][2]any
		json.Unmarshal(b, &l)
		for _, w := range l {
			a, _ := w[0].(float64)
			s, _ := w[1].(string)
			t.words = append(t.words, word{a, s})
		}
	}
	if err := os.MkdirAll(n.sounds, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(at, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	i, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	t.f, t.size = f, max(0, i.Size()-wavHead)&^1
	t.from = float64(t.size) / 2 / rate
	if _, err = f.WriteAt(wavHeader(t.size), 0); err == nil {
		_, err = f.Seek(wavHead+t.size, io.SeekStart)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return t, nil
}

func (t *tape) add(a []float32) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.bad != nil || t.size > 3<<30 { // a wav can't be much longer: that's more than a day
		return
	}
	b := make([]byte, 0, len(a)*2)
	for _, v := range a {
		b = binary.LittleEndian.AppendUint16(b, uint16(int16(max(-1, min(1, v))*32767)))
	}
	n, err := t.f.Write(b)
	t.size += int64(n)
	if err != nil {
		t.bad = err
	}
	if t.fresh += len(a); t.fresh > 5*rate { // if the PC goes off now, all but the last seconds can be played
		t.fresh = 0
		t.f.WriteAt(wavHeader(t.size), 0)
	}
}

// heard notes when words were said, in seconds since this dictation began
func (t *tape) heard(ws []word) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, w := range ws {
		t.words = append(t.words, word{w.at + t.from, w.s})
	}
	t.save()
}

func (t *tape) save() error {
	sort.SliceStable(t.words, func(i, j int) bool { return t.words[i].at < t.words[j].at })
	return t.notes.keepWords(t.id, t.words)
}

func (t *tape) close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	_, err := t.f.WriteAt(wavHeader(t.size&^1), 0)
	if e := t.f.Close(); err == nil {
		err = e
	}
	if e := t.save(); err == nil {
		err = e
	}
	if t.bad != nil {
		err = t.bad
	}
	return err
}

// taped is a source that is recorded while it's listened to
type taped struct {
	source
	t *tape
}

func (s taped) read(b []float32) (int, error) {
	n, err := s.source.read(b)
	if n > 0 {
		s.t.add(b[:n])
	}
	return n, err
}

// saveSound puts a copy of a note's recording in Documents\Pallas
func (n notes) saveSound(id, title string) (string, error) {
	from := n.sound(id)
	if !goodID.MatchString(id) || from == "" {
		return "", errors.New("there's no recording with this note")
	}
	in, err := os.Open(from)
	if err != nil {
		return "", err
	}
	defer in.Close()
	if err := os.MkdirAll(n.docs, 0o755); err != nil {
		return "", err
	}
	at := ""
	for i := 1; ; i++ {
		name := cleanName(title)
		if i > 1 {
			name = fmt.Sprintf("%s (%d)", name, i)
		}
		at = filepath.Join(n.docs, name+filepath.Ext(from))
		if _, err := os.Lstat(at); os.IsNotExist(err) {
			break
		}
	}
	out, err := os.OpenFile(at, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(out, in)
	if e := out.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(at)
	}
	return at, err
}

func (n notes) dropSound(id string) error {
	if at := n.sound(id); at != "" {
		if err := os.Remove(at); err != nil {
			return err
		}
	}
	os.Remove(filepath.Join(n.sounds, id+".words"))
	return nil
}
