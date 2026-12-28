package main

import "testing"

func TestCommands(t *testing.T) {
	for in, want := range map[string]string{
		"First part. New paragraph. then more": "First part.\n\nThen more",
		"She drew a new line on the map.":      "She drew a new line on the map.",
		"one, new line, two":                   "one\nTwo",
		"New paragraph":                        "\n\n",
		"the new paragraph, new paragraph go":  "the new paragraph\n\nGo",
	} {
		if got := commands(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestFix(t *testing.T) {
	w := &wordList{list: []entry{{"Pallas", []string{"palace", "pal us"}}, {"Terra Nova", []string{"tara nova"}}, {"Wren", nil}, {"Idrisova", nil}, {"Saturna", nil}}}
	for in, want := range map[string]string{
		"The palace is dark.":           "The Pallas is dark.",
		"A Palace’s light, pal us!":     "A Pallas’s light, Pallas!",
		"palaces stay; wren's nest":     "palaces stay; Wren's nest",
		"Open Tara-Nova. Tara, nova no": "Open Terra Nova. Tara, nova no",
		"Tell idrasova's crew. Saturn.": "Tell Idrisova's crew. Saturn.",
		"":                              "",
	} {
		if got := w.fix(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestSplit(t *testing.T) {
	ws := []word{{0, "Is"}, {.3, "it"}, {.6, "far?"}, {1.4, "Very"}, {1.8, "far."}, {2.5, "Oh."}}
	ps := split(ws, []turn{{0, .5, 7}, {.7, 2.2, 3}, {2.4, 3, 7}})
	if len(ps) != 3 || ps[0].text != "Is it far?" || ps[1].text != "Very far." || ps[2].who != 7 {
		t.Errorf("%+v", ps)
	}
	var c company
	if got := c.write(ps); got != "Speaker 1: Is it far?\n\nSpeaker 2: Very far.\n\nSpeaker 1: Oh." {
		t.Errorf("%q", got)
	}
}

func TestQuietest(t *testing.T) {
	a := make([]float32, 10*rate)
	for i := range a {
		if i < 6*rate || i > 7*rate {
			a[i] = float32(i%7)/7 - .5
		}
	}
	if at := quietest(a, 2*rate, 9*rate); at < 6*rate || at > 7*rate {
		t.Errorf("cut at %.2f s", float64(at)/rate)
	}
	if g := calmAround(a, 6*rate+rate/2); g < rate*9/10 {
		t.Errorf("gap %d", g)
	}
}

func TestCareful(t *testing.T) {
	a := make([]float32, 10*rate) // talk all the way, but for a pause at 4 s
	for i := range a {
		if i < 4*rate || i > 4*rate+rate/2 {
			a[i] = float32(i%9)/9 - .5
		}
	}
	n := 0
	hear := func(b []float32) ([]word, string) {
		if n++; n == 1 {
			return []word{{.1, "One"}, {1, "two"}, {2, "three."}, {3, "Four."}, {8.5, "Nine."}, {9.3, "Ten."}}, "One two three. Four. Nine. Ten."
		}
		return []word{{0, "Four."}, {1.3, "Five"}, {2.5, "six."}}, "Four. Five six."
	}
	if _, s := careful(hear, a); s != "One two three. Four. Five six. Nine. Ten." || n != 2 {
		t.Errorf("%q after %d", s, n)
	}
	n = 0
	if _, s := careful(func(b []float32) ([]word, string) { n++; return []word{{4, "Late."}}, "Late." }, make([]float32, 9*rate)); s != "Late." || n != 1 {
		t.Errorf("silence was heard again: %q, %d", s, n)
	}
}
