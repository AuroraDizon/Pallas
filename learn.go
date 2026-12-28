package main

// "My words": names and unusual words. Whatever Pallas is known to hear instead is put right.

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
	"unicode"
)

type entry struct {
	Word  string   `json:"word"`
	Heard []string `json:"heard"` // what Pallas writes when it gets the word wrong
}

type wordList struct {
	at   string
	mu   sync.Mutex
	list []entry
}

func openWords(at string) *wordList {
	w := &wordList{at: at, list: []entry{}}
	if b, err := os.ReadFile(at); err == nil {
		json.Unmarshal(b, &w.list)
	}
	return w
}

func (w *wordList) all() []entry {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]entry{}, w.list...)
}

func (w *wordList) set(l []entry) error {
	out := []entry{}
	for _, e := range l {
		if e.Word = strings.Join(strings.Fields(e.Word), " "); e.Word == "" || len(e.Word) > 80 {
			continue
		}
		seen := map[string]bool{}
		hs := []string{}
		for _, h := range e.Heard {
			h = plain(h)
			if k := strings.ToLower(h); h != "" && len(h) <= 80 && !seen[k] && k != strings.ToLower(e.Word) {
				seen[k] = true
				hs = append(hs, h)
			}
		}
		e.Heard = hs
		out = append(out, e)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	b, _ := json.MarshalIndent(out, "", " ")
	if err := writeWhole(w.at, b); err != nil {
		return err
	}
	w.list = out
	return nil
}

// hints are the words Parakeet can be told about: plain letters only.
func (w *wordList) hints() (out []string) {
	for _, e := range w.all() {
		ok := len(e.Word) >= 3
		for _, r := range e.Word {
			ok = ok && (r < 128 && unicode.IsLetter(r) || r == ' ' || r == '\'')
		}
		if ok {
			out = append(out, e.Word)
		}
	}
	return
}

// plain takes the sentence off a word: "Palace." is "Palace".
func plain(s string) string {
	return strings.TrimFunc(strings.Join(strings.Fields(s), " "), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

type piece struct {
	from, to int // in the text
	low      string
}

func pieces(s string) (out []piece) {
	in := -1
	end := func(i int) {
		if in >= 0 {
			t := strings.TrimRight(s[in:i], "'’")
			out = append(out, piece{in, in + len(t), strings.ReplaceAll(strings.ToLower(t), "’", "'")})
			in = -1
		}
	}
	for i, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || (in >= 0 && (r == '\'' || r == '’')) {
			if in < 0 {
				in = i
			}
		} else {
			end(i)
		}
	}
	end(len(s))
	return
}

// near finds a long word that is one letter off, such as Idrasova for Idrisova.
func near(list []entry, s string) (int, string, string) {
	own := ""
	if t := strings.TrimSuffix(strings.TrimSuffix(s, "'s"), "’s"); t != s {
		s, own = t, s[len(t):]
	}
	a := []rune(strings.ToLower(s))
	for _, e := range list {
		b := []rune(strings.ToLower(e.Word))
		if len(a) != len(b) || len(a) < 7 || a[0] != b[0] {
			continue
		}
		off := 0
		for i := range a {
			if a[i] != b[i] {
				off++
			}
		}
		if off == 1 {
			return 1, own, e.Word
		}
	}
	return 0, "", ""
}

// fix puts right what was misheard: whole words only, and "palace's" becomes "Pallas's".
func (w *wordList) fix(s string) string {
	type rule struct {
		seq  []string
		word string
	}
	first := map[string][]rule{}
	for _, e := range w.all() {
		for _, h := range append([]string{e.Word}, e.Heard...) {
			var q []string
			for _, p := range pieces(h) {
				q = append(q, p.low)
			}
			if len(q) > 0 {
				k := strings.TrimSuffix(q[0], "'s")
				first[k] = append(first[k], rule{q, e.Word})
			}
		}
	}
	if len(first) == 0 || s == "" {
		return s
	}
	list := w.all()
	ps := pieces(s)
	var out strings.Builder
	done := 0
	for i := 0; i < len(ps); {
		best, tail, word := 0, "", ""
		for _, r := range first[strings.TrimSuffix(ps[i].low, "'s")] {
			n := len(r.seq)
			if n <= best || i+n > len(ps) {
				continue
			}
			ok, own := true, ""
			for j, q := range r.seq {
				p := ps[i+j]
				if j > 0 && strings.Trim(s[ps[i+j-1].to:p.from], " -") != "" {
					ok = false // a comma or full stop in between
				} else if p.low == q {
				} else if j == n-1 && p.low == q+"'s" {
					own = s[p.to-len(p.low[len(q):]) : p.to]
					if !strings.HasSuffix(own, "s") && !strings.HasSuffix(own, "S") || strings.ContainsRune(s[p.from:p.to], '’') {
						own = "’s"
					}
				} else {
					ok = false
				}
				if !ok {
					break
				}
			}
			if ok {
				best, tail, word = n, own, r.word
			}
		}
		if best == 0 {
			if best, tail, word = near(list, s[ps[i].from:ps[i].to]); best == 0 {
				i++
				continue
			}
		}
		out.WriteString(s[done:ps[i].from])
		out.WriteString(word + tail)
		done = ps[i+best-1].to
		i += best
	}
	out.WriteString(s[done:])
	return out.String()
}
