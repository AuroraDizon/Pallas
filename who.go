package main

// Who is talking: which words belong to which voice.

import (
	"fmt"
	"math"
	"strings"
	"time"
)

type word struct {
	at float64 // seconds
	s  string
}

type turn struct {
	from, to float64
	who      int
}

type part struct {
	who  int
	text string
}

// apart is how different two voices must be to count as two people.
var apart float32 = 0.8

// Within one passage of dictation, rather too many than too few: recognize brings the same voice together again.
var apartLive float32 = 0.55

// split gives every word to a voice. Changes in the middle of a sentence, right beside its end, are moved there.
func split(ws []word, ts []turn) []part {
	if len(ws) == 0 {
		return nil
	}
	who := make([]int, len(ws))
	for i, w := range ws {
		best := math.Inf(1)
		t := w.at + .12
		for _, s := range ts {
			d := math.Max(0, math.Max(s.from-t, t-s.to))
			if d < best {
				best, who[i] = d, s.who
			}
		}
	}
	for i := 1; i+1 < len(ws); i++ { // a single stray word
		if who[i] != who[i-1] && who[i-1] == who[i+1] && !(ends(ws[i-1].s) && ends(ws[i].s)) {
			who[i] = who[i-1]
		}
	}
	for i := 1; i < len(ws); i++ {
		if who[i] == who[i-1] || ends(ws[i-1].s) {
			continue
		}
		was, is := who[i-1], who[i]
		moved := false
		for k := 1; k <= 3 && i-1-k >= 0 && who[i-k] == was; k++ { // the sentence began a little earlier
			if ends(ws[i-1-k].s) {
				for j := i - k; j < i; j++ {
					who[j] = is
				}
				moved = true
				break
			}
		}
		for k := 0; !moved && k < 3 && i+k < len(ws) && who[i+k] == is; k++ { // or ends a little later
			if ends(ws[i+k].s) {
				for j := i; j <= i+k; j++ {
					who[j] = was
				}
				moved = true
			}
		}
	}
	var out []part
	for i, w := range ws {
		if len(out) == 0 || out[len(out)-1].who != who[i] {
			out = append(out, part{who[i], w.s})
		} else {
			out[len(out)-1].text += " " + w.s
		}
	}
	return out
}

// company is the people in one note, numbered in the order they first speak.
type company struct {
	before int // numbers the note had already
	most   int // how many people there are, or 0
	now    int // who spoke last
	voices []voice
	order  map[int]int
}

type voice struct {
	n   int
	sum []float32
}

// write lays out a whole recording.
func (c *company) write(ps []part) string {
	c.order = map[int]int{}
	var out strings.Builder
	for i, p := range ps {
		n, ok := c.order[p.who]
		if !ok {
			n = len(c.order) + 1
			c.order[p.who] = n
		}
		if i > 0 {
			out.WriteString("\n\n")
		}
		fmt.Fprintf(&out, "Speaker %d: %s", n, p.text)
	}
	return out.String()
}

// label does the same for one passage of dictation, recognizing the voices from the passages before.
func (c *company) label(e *engine, a []float32, ws []word, text string) string {
	if len(ws) == 0 {
		return text
	}
	ts := e.turns(a, 0, apartLive)
	sound := map[int][]float32{}
	for _, t := range ts {
		i, j := int(t.from*rate), int(t.to*rate)
		i, j = max(0, min(i, len(a))), max(0, min(j, len(a)))
		if j > i {
			sound[t.who] = append(sound[t.who], a[i:j]...)
		}
	}
	ps := split(ws, ts)
	number := map[int]int{}
	var out strings.Builder
	for _, p := range ps {
		n, ok := number[p.who]
		if !ok {
			n = c.recognize(e, sound[p.who])
			number[p.who] = n
		}
		if n != c.now {
			c.now = n
			fmt.Fprintf(&out, "\n\nSpeaker %d: %s", n, capital(p.text))
		} else if out.Len() > 0 {
			out.WriteString(" " + p.text)
		} else {
			out.WriteString(p.text)
		}
	}
	return out.String()
}

var alike = 0.5 // the least likeness for the same person

func (c *company) recognize(e *engine, a []float32) int {
	var v []float32
	if len(a) > rate/3 {
		v = unit(e.print(a))
	}
	best, at := -1.0, -1
	for i, k := range c.voices {
		if d := dot(unit(k.sum), v); d > best {
			best, at = d, i
		}
	}
	short := len(a) < rate*3/2 // too little to tell a new person by
	full := c.most > 0 && c.before+len(c.voices) >= c.most
	if at >= 0 && (best >= alike || short || full) {
		if best >= alike && !short {
			for i := range v {
				c.voices[at].sum[i] += v[i]
			}
		}
		if short && best < alike/2 && c.now > 0 {
			return c.now
		}
		return c.voices[at].n
	}
	n := c.before + len(c.voices) + 1
	if v != nil {
		c.voices = append(c.voices, voice{n, v})
	}
	return n
}

func unit(v []float32) []float32 {
	var s float64
	for _, x := range v {
		s += float64(x) * float64(x)
	}
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = float32(float64(x) / (math.Sqrt(s) + 1e-9))
	}
	return out
}

func dot(a, b []float32) (s float64) {
	for i := range min(len(a), len(b)) {
		s += float64(a[i]) * float64(b[i])
	}
	return
}

// listenOnce gives back one thing said, up to six seconds, or nil when nothing was.
func listenOnce(src source, level func([]float32), stop <-chan struct{}) []float32 {
	var a []float32
	buf := make([]float32, rate/2)
	an := newBands()
	floor, begun, calmFor := 0.003, -1, 0
	limit := time.After(10 * time.Second)
	for {
		select {
		case <-stop:
			return nil
		case <-limit:
			if begun < 0 {
				return nil
			}
			return a[max(0, begun-rate/3):]
		case <-time.After(33 * time.Millisecond):
		}
		n, err := src.read(buf)
		if err != nil {
			return nil
		}
		if n == 0 {
			continue
		}
		var s float64
		for _, v := range buf[:n] {
			s += float64(v) * float64(v)
		}
		loud := math.Sqrt(s / float64(n))
		level(an.of(buf[:n]))
		if begun < 0 && len(a) < rate/2 {
			floor = math.Max(floor, math.Min(loud, .02))
		}
		a = append(a, buf[:n]...)
		if loud > floor*3 {
			if begun < 0 {
				begun = len(a) - n
			}
			calmFor = 0
		} else if begun >= 0 {
			if calmFor += n; calmFor > rate*9/10 {
				return a[max(0, begun-rate/3):]
			}
		}
		if begun >= 0 && len(a)-begun > 6*rate {
			return a[max(0, begun-rate/3):]
		}
	}
}
