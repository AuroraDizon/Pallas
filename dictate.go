package main

// Dictating, and writing down files.

import (
	"io"
	"math"
	"math/cmplx"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	groupGood = 14 * rate // at a pause, a passage this long is finished
	groupMost = 26 * rate // with no pause at all, cut it here at the quietest spot
	calm      = 5 * rate / 2
	lead      = 5 * rate / 2 // words show up a moment after they are said: keep this much from before
)

// event is one line to the window.
type event struct {
	K     string    `json:"k"`
	ID    int       `json:"id,omitempty"`
	Firm  string    `json:"firm,omitempty"`  // passage: already listened to twice
	Loose string    `json:"loose,omitempty"` // passage: as heard just now
	Text  string    `json:"text,omitempty"`
	Para  bool      `json:"para,omitempty"`
	Bands []float32 `json:"b,omitempty"`
	At    float64   `json:"at,omitempty"`
	Of    float64   `json:"of,omitempty"`
}

// passage is a stretch of dictation. At each short pause all of it is listened to again as a
// whole, so a pause in the middle of a sentence doesn't leave a full stop there.
type passage struct {
	id    int
	start int // where in the whole dictation its sound begins, in samples
	audio []float32
	firm  string
	loose string
	round int
}

type again struct {
	p      *passage
	start  int
	audio  []float32
	round  int
	backup string // what was heard live
	last   bool
}

type dictation struct {
	e    *engine
	src  source
	tell func(event)
	fix  func(string) string
	who  *company // nil when voices needn't be told apart
	stop chan struct{}
	once sync.Once
	done chan struct{}

	mu     sync.Mutex
	nextID int
	heard  int          // samples listened to so far
	keep   func([]word) // nil, or wants to know when each word was said
	jobs   chan again
}

func (d *dictation) end() { d.once.Do(func() { close(d.stop) }) }

func startDictation(e *engine, src source, fix func(string) string, who *company, keep func([]word), tell func(event)) *dictation {
	d := &dictation{e: e, src: src, tell: tell, fix: fix, who: who, keep: keep, stop: make(chan struct{}), done: make(chan struct{}), jobs: make(chan again, 1000)}
	go d.run()
	return d
}

func (d *dictation) begin(audio []float32) *passage {
	d.nextID++ // audio is always the last of what was heard
	return &passage{id: d.nextID, start: d.heard - len(audio), audio: audio}
}

func (d *dictation) show(p *passage) {
	d.tell(event{K: "live", ID: p.id, Firm: d.fix(commands(p.firm)), Loose: d.fix(p.loose)})
}

// listenAgain is called with d.mu held.
func (d *dictation) listenAgain(p *passage, last bool) {
	p.firm, p.loose = join(p.firm, p.loose), ""
	p.round++
	d.jobs <- again{p, p.start, append([]float32(nil), p.audio...), p.round, p.firm, last}
}

func (d *dictation) refine(finished chan struct{}) {
	defer close(finished)
	for j := range d.jobs {
		d.mu.Lock()
		stale := !j.last && j.round != j.p.round
		d.mu.Unlock()
		if stale {
			continue
		}
		ws, t := careful(d.e.passage, j.audio)
		if len(strings.Fields(t))*4 < len(strings.Fields(j.backup))*3 || (t != "" && len(ws) == 0) {
			// the second listening lost words: keep the first, with a guess at when each was said
			if len(strings.Fields(t)) < len(strings.Fields(j.backup)) {
				t = j.backup
			}
			ws = spread(t, len(j.audio))
		}
		if j.last && d.who != nil {
			t = d.who.label(d.e, j.audio, ws, t)
		}
		if j.last && d.keep != nil {
			said := make([]word, len(ws))
			for i, w := range ws {
				said[i] = word{w.at + float64(j.start)/rate, w.s}
			}
			d.keep(said)
		}
		d.mu.Lock()
		if j.last {
			d.tell(event{K: "done", ID: j.p.id, Text: d.fix(commands(t))})
		} else if j.round == j.p.round {
			j.p.firm = t
			d.show(j.p)
		}
		d.mu.Unlock()
	}
}

// careful listens to a passage, and once more to any stretch in it where somebody talks but no
// words were written: Parakeet sometimes skips one after a pause or a change of voice.
func careful(hear func([]float32) ([]word, string), a []float32) ([]word, string) {
	ws, t := hear(a)
	if len(a) < 3*rate || (len(ws) == 0 && t != "") {
		return ws, t
	}
	loud := voiced(a)
	end := float64(len(a)) / rate
	var out []word
	again := false
	for i := 0; i <= len(ws); i++ {
		from, to := 0.0, end
		if i > 0 {
			from = ws[i-1].at + .5
			out = append(out, ws[i-1])
		}
		if i < len(ws) {
			to = ws[i].at
		}
		said := 0
		for k := int(from * 10); k < int(to*10) && k < len(loud); k++ {
			if loud[k] {
				said++
			}
		}
		if said < 14 { // 1.4 seconds of voice
			continue
		}
		lo, hi := max(0, int((from-.2)*rate)), min(len(a), int((to+.1)*rate))
		if hi-lo > len(a)*9/10 { // nearly all of it: hear it in two halves instead
			continue
		}
		more, _ := hear(a[lo:hi])
		for _, w := range more {
			if w.at += float64(lo) / rate; w.at >= from-.1 && w.at < to-.05 && !echoes(ws, i, w.s) {
				out = append(out, w)
				again = true
			}
		}
	}
	if !again {
		return ws, t
	}
	var b []string
	for _, w := range out {
		b = append(b, w.s)
	}
	return out, strings.Join(b, " ")
}

// echoes: the word right before or after the gap, heard a second time at its edge.
func echoes(ws []word, i int, s string) bool {
	k := strings.ToLower(plain(s))
	return i > 0 && strings.ToLower(plain(ws[i-1].s)) == k || i < len(ws) && strings.ToLower(plain(ws[i].s)) == k
}

// voiced says for every tenth of a second whether somebody is talking.
func voiced(a []float32) []bool {
	const step = rate / 10
	var e []float64
	for i := 0; i+step <= len(a); i += step {
		var s float64
		for _, v := range a[i : i+step] {
			s += float64(v) * float64(v)
		}
		e = append(e, math.Sqrt(s/step))
	}
	if len(e) == 0 {
		return nil
	}
	o := append([]float64(nil), e...)
	sort.Float64s(o)
	limit := math.Max(.004, o[len(o)*8/10]*.22)
	out := make([]bool, len(e))
	for i, v := range e {
		out[i] = v > limit
	}
	return out
}

func spread(t string, samples int) (ws []word) {
	f := strings.Fields(t)
	for i, w := range f {
		ws = append(ws, word{float64(samples) / rate * (float64(i) + .2) / float64(len(f)), w})
	}
	return
}

func (d *dictation) run() {
	defer close(d.done)
	finished := make(chan struct{})
	go d.refine(finished)
	l := d.e.listen()
	p := d.begin(nil)
	open := false // p has words in it and is on the page
	quiet, silent := 0, 0
	buf := make([]float32, rate/2)
	an := newBands()
	warned := false
	lost := false
	tick := time.NewTicker(33 * time.Millisecond)
	defer tick.Stop()
loop:
	for {
		select {
		case <-d.stop:
			break loop
		case <-tick.C:
		}
		for {
			n, err := d.src.read(buf)
			if err != nil {
				lost = true
				break loop
			}
			if n == 0 {
				break
			}
			a := buf[:n]
			if !warned {
				if silence(a) {
					if silent += n; silent > 3*rate {
						warned = true
						d.tell(event{K: "deaf"})
					}
				} else {
					silent = 0
				}
			}
			d.tell(event{K: "level", Bands: an.of(a)})
			said := l.hear(a)
			d.mu.Lock()
			p.audio = append(p.audio, a...)
			d.heard += n
			if said != "" {
				quiet = 0
				if said != p.loose {
					p.loose, open = said, true
					d.show(p)
				}
			} else if quiet += n; quiet >= calm && open {
				d.jobsLast(p)
				p, open = d.begin(tail(p.audio, 3*rate/2)), false
			}
			if !open && len(p.audio) > lead+rate { // nothing said yet: keep only the last moments
				p.audio = tail(p.audio, lead)
				p.start = d.heard - len(p.audio)
			}
			switch {
			case l.paused():
				if p.loose != "" {
					l.reset()
					quiet = 0
					if len(p.audio) >= groupGood {
						// the pause was a moment ago, and the next words may have begun since
						at := quietest(p.audio, len(p.audio)-2*rate, len(p.audio))
						rest := append([]float32(nil), p.audio[at:]...)
						p.audio = p.audio[:at]
						d.jobsLast(p)
						p, open = d.begin(rest), false
					} else {
						d.listenAgain(p, false)
					}
				} else {
					l.reset()
				}
			case len(p.audio) > groupMost && p.loose != "":
				at := quietest(p.audio, len(p.audio)-8*rate, len(p.audio)-rate/2)
				rest := append([]float32(nil), p.audio[at:]...)
				p.audio = p.audio[:at]
				d.jobsLast(p)
				p, open = d.begin(rest), false
				l.close()
				l = d.e.listen()
				if p.loose = l.hear(rest); p.loose != "" {
					open = true
					d.show(p)
				}
			}
			d.mu.Unlock()
		}
	}
	d.src.close()
	d.tell(event{K: "level"})
	said := l.finish()
	l.close()
	d.mu.Lock()
	if said != "" {
		p.loose, open = said, true
	}
	if open {
		d.jobsLast(p)
	}
	d.mu.Unlock()
	close(d.jobs)
	<-finished
	if lost {
		d.tell(event{K: "lost"})
	}
}

func (d *dictation) jobsLast(p *passage) {
	d.listenAgain(p, true)
	d.show(p)
}

func tail(a []float32, n int) []float32 {
	return append([]float32(nil), a[max(0, len(a)-n):]...)
}

func silence(a []float32) bool {
	for _, v := range a {
		if v > 1e-5 || v < -1e-5 {
			return false
		}
	}
	return true
}

// quietest finds the middle of the calmest 0.3 seconds between two places.
func quietest(a []float32, from, to int) int {
	const step, width = rate / 50, 15
	from, to = max(0, from), min(len(a), to)
	var e []float64
	for i := from; i+step <= to; i += step {
		var s float64
		for _, v := range a[i : i+step] {
			s += float64(v) * float64(v)
		}
		e = append(e, math.Sqrt(s/step))
	}
	if len(e) <= width {
		return (from + to) / 2
	}
	best, at := math.Inf(1), 0
	var sum float64
	for i, v := range e {
		sum += v
		if i >= width {
			sum -= e[i-width]
		}
		if i >= width-1 && sum <= best {
			best, at = sum, i-width/2
		}
	}
	return from + at*step + step/2
}

// calmAround is how long, in samples, it stays quiet around a place.
func calmAround(a []float32, at int) int {
	const step = rate / 50
	level := func(i int) float64 {
		var s float64
		for _, v := range a[i : i+step] {
			s += float64(v) * float64(v)
		}
		return math.Sqrt(s / step)
	}
	var all float64
	n := 0
	for i := 0; i+step <= len(a); i += step {
		all += level(i)
		n++
	}
	if n == 0 {
		return 0
	}
	limit := all / float64(n) * 0.25
	lo, hi := at, at
	for lo-step >= 0 && level(lo-step) < limit {
		lo -= step
	}
	for hi+step <= len(a) && level(hi) < limit {
		hi += step
	}
	return hi - lo
}

// transcribe writes a whole file down, a passage at a time, cutting at pauses. With people >= 0
// the voices are told apart at the end, and the text is laid out again (0: work out how many).
// It gives back when each word was said.
func transcribe(e *engine, src source, frames int64, people int, stop <-chan struct{}, fix func(string) string, tell func(event)) (ws []word, err error) {
	defer src.close()
	const least, most = 12 * rate, 28 * rate
	var a, whole []float32
	buf := make([]float32, rate)
	at, para, total := 0, 0, float64(frames)/rate
	eof, fresh := false, false
	stopped := func() bool {
		select {
		case <-stop:
			return true
		default:
			return false
		}
	}
	for !eof || len(a) > 0 {
		for !eof && len(a) < most {
			n, err := src.read(buf)
			if err == io.EOF {
				eof = true
			} else if err != nil {
				return ws, err
			}
			a = append(a, buf[:n]...)
		}
		if stopped() {
			return ws, nil
		}
		cut, gap := len(a), 0
		if len(a) >= most {
			cut = quietest(a, least, most)
			gap = calmAround(a, cut)
		}
		if cut == 0 {
			break
		}
		t := ""
		if cut > rate/10 && !silence(a[:cut]) {
			var w []word
			w, t = careful(e.passage, a[:cut])
			for i := range w {
				w[i].at += float64(at) / rate
			}
			ws = append(ws, w...)
		}
		if people >= 0 {
			whole = append(whole, a[:cut]...)
		}
		at += cut
		if stopped() { // while it listened
			return ws, nil
		}
		tell(event{K: "file", Text: fix(commands(t)), Para: fresh && t != "", At: float64(at) / rate, Of: math.Max(total, float64(at)/rate)})
		if t != "" {
			if fresh {
				para, fresh = 0, false
			}
			para += len(t)
		}
		if ends(t) && (gap > rate*7/10 && para > 400 || para > 900) {
			fresh = true
		}
		a = append([]float32(nil), a[cut:]...)
	}
	if people >= 0 && len(ws) > 0 {
		tell(event{K: "voices"})
		parts := split(ws, e.turns(whole, people, apart))
		if stopped() {
			return ws, nil
		}
		var c company
		tell(event{K: "again", Text: fix(commands(c.write(parts)))})
	}
	return ws, nil
}

// bands is how loud each part of the voice is, low to high, for the light in the window.
type bands struct {
	last [512]float32
	win  [512]float64
}

const nBands = 24

func newBands() *bands {
	b := &bands{}
	for i := range b.win {
		b.win[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/511)
	}
	return b
}

func (b *bands) of(a []float32) []float32 {
	if len(a) >= 512 {
		copy(b.last[:], a[len(a)-512:])
	} else {
		copy(b.last[:], b.last[len(a):])
		copy(b.last[512-len(a):], a)
	}
	var x [512]complex128
	for i, v := range b.last {
		x[i] = complex(float64(v)*b.win[i], 0)
	}
	fft(x[:])
	out := make([]float32, nBands)
	for k := range out {
		lo := 80 * math.Pow(6000.0/80, float64(k)/nBands)
		hi := 80 * math.Pow(6000.0/80, float64(k+1)/nBands)
		i, j := int(lo/rate*512), int(hi/rate*512)
		var s float64
		for q := i; q <= max(i, j); q++ {
			s = math.Max(s, cmplx.Abs(x[q]))
		}
		db := 20*math.Log10(s/128+1e-7) + 6*float64(k)/nBands
		out[k] = float32(math.Round(math.Max(0, math.Min(1, (db+58)/46))*100) / 100)
	}
	return out
}

func fft(x []complex128) {
	n := len(x)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			x[i], x[j] = x[j], x[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		w := cmplx.Exp(complex(0, -2*math.Pi/float64(size)))
		for i := 0; i < n; i += size {
			t := complex(1, 0)
			for j := 0; j < size/2; j++ {
				u, v := x[i+j], x[i+j+size/2]*t
				x[i+j], x[i+j+size/2] = u+v, u-v
				t *= w
			}
		}
	}
}
