package main

// Reading aloud, in natural voices: Kokoro, on this PC's own processor. Its files are fetched
// once, when somebody first wants something read.

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const sayFrom = "https://huggingface.co/csukuangfj/kokoro-multi-lang-v1_0/resolve/8da34122463e59320677a45b8b86ff182ba07c82/"

var sayFiles = []modelFile{
	{"say", "tokens.txt", sayFrom, 687, "6ebb6bb288f20f3ae8d004d3c2ca27697da27c037d75e81a60e2a6a663f95425"},
	{"say", "espeak-ng-data/en_dict", sayFrom, 166944, "71bd330ba8a2e3e8076e631508208ef49449d6147c17b7bd2b4b1e1468292e35"},
	{"say", "espeak-ng-data/intonations", sayFrom, 2040, "3f8af65fd3eda9759a10f021d61361c120871f463515229c925995c7f90918cc"},
	{"say", "espeak-ng-data/lang/gmw/en", sayFrom, 140, "4605d5330801de3641c6e366d15f129ea1f5ffbce8722642aba01ace07ab9c83"},
	{"say", "espeak-ng-data/lang/gmw/en-GB-x-rp", sayFrom, 249, "d0625af7f58561b1b8cf96fd7f93eee6553bcb3eadb9020ae0757bf96e5115e5"},
	{"say", "espeak-ng-data/lang/gmw/en-US", sayFrom, 257, "41534c2a22df5dd4f1052ff9e1a33a3ea7bff5a26b5c02bdad5ba8ddb7524704"},
	{"say", "espeak-ng-data/phondata", sayFrom, 550424, "4e0288957874029a8c3c9f41a8f517ad4bf18127046decbdd4b9d1d6807ce3a3"},
	{"say", "espeak-ng-data/phonindex", sayFrom, 39074, "3ca7b8fa3b42624e4b0f152707e7a39245fce569aa99ea47c055d9e622fcf0c4"},
	{"say", "espeak-ng-data/phontab", sayFrom, 55796, "886f3fa402cb0ba73d483aa8ad000af47a6b7cc06293c75a97913fba68a530f6"},
	{"say", "lexicon-us-en.txt", sayFrom, 5956885, "7daaab53a181be9885b853a8582bf1838186317e5dadacbcef9c426d6fa0da14"},
	{"say", "lexicon-gb-en.txt", sayFrom, 6366635, "c4cbb37316f62210dff52718a7afcaae24f50c032cc75ab47ae67b831d1049e7"},
	{"say", "voices.bin", sayFrom, 28200960, "1c5a5b983d3d50d8586d437a51f3faa2da7919ce76a013c081e65671a3447c29"},
	{"say", "model.onnx", sayFrom, 325560556, "b40f62b166ac8164b0627ef48a0b358eda0985e272fb03ef5252e7206305da11"},
}

type sayVoice struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	About string `json:"about"`
	n     int    // its place in Kokoro
	gb    bool
}

// the best of Kokoro's English voices, by its makers' own grades
var sayVoices = []sayVoice{
	{"heart", "Heart", "American woman, warm", 3, false},
	{"bella", "Bella", "American woman, lively", 2, false},
	{"nicole", "Nicole", "American woman, almost a whisper", 6, false},
	{"sarah", "Sarah", "American woman", 9, false},
	{"kore", "Kore", "American woman", 5, false},
	{"aoede", "Aoede", "American woman", 1, false},
	{"michael", "Michael", "American man", 16, false},
	{"fenrir", "Fenrir", "American man", 14, false},
	{"puck", "Puck", "American man", 18, false},
	{"emma", "Emma", "British woman", 21, true},
	{"isabella", "Isabella", "British woman", 22, true},
	{"george", "George", "British man", 26, true},
	{"fable", "Fable", "British man", 25, true},
}

func voiceOf(id string) sayVoice {
	for _, v := range sayVoices {
		if v.ID == id {
			return v
		}
	}
	return sayVoices[0]
}

type speaker struct {
	m    *models
	mu   sync.Mutex
	tts  *reader
	gb   bool
	used time.Time
}

// say makes the sound of a sentence. gone tells whether anybody still wants it.
func (s *speaker) say(text, voice string, speed float64, gone func() bool) ([]float32, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if gone() {
		return nil, 0
	}
	v := voiceOf(voice)
	if s.tts != nil && s.gb != v.gb {
		s.tts.close()
		s.tts = nil
	}
	if s.tts == nil {
		if s.tts = openReader(s.m, v.gb); s.tts == nil {
			return nil, 0
		}
		s.gb = v.gb
	}
	s.used = time.Now()
	return s.tts.say(text, v.n, float32(math.Max(.5, math.Min(2, speed))))
}

// rest gives the memory back when nothing was read for a while.
func (s *speaker) rest() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tts != nil && time.Since(s.used) > 5*time.Minute {
		s.tts.close()
		s.tts = nil
	}
}

// speakable leaves out what can't be said.
func speakable(s string) string {
	s = strings.NewReplacer("*", " ", "_", " ", "#", " ", "“", "\"", "”", "\"", "’", "'", "‘", "'", "…", "...").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func wav(a []float32, hz int) []byte {
	b := make([]byte, 0, 44+len(a)*2)
	b = append(b, "RIFF"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(36+len(a)*2))
	b = append(b, "WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(hz))
	b = binary.LittleEndian.AppendUint32(b, uint32(hz*2))
	b = append(b, "\x02\x00\x10\x00data"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(a)*2))
	for _, v := range a {
		b = binary.LittleEndian.AppendUint16(b, uint16(int16(math.Max(-1, math.Min(1, float64(v)))*32767)))
	}
	return b
}

func (a *App) serveSay(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	t := speakable(q.Get("text"))
	if !a.voices.m.ready() && !fake {
		http.Error(w, "no voices yet", 409)
		return
	}
	speed, err := strconv.ParseFloat(q.Get("speed"), 64)
	if err != nil {
		speed = 1
	}
	if len(t) > 2000 {
		http.Error(w, "too long", 400)
		return
	}
	s, hz := a.voices.say(t, q.Get("voice"), speed, func() bool { return r.Context().Err() != nil })
	if hz == 0 {
		http.Error(w, "The voice couldn't be started.", 500)
		return
	}
	// Pallas listens to its own voice to know when each word is said
	a.mu.Lock()
	e := a.engine
	a.mu.Unlock()
	if e != nil && r.Context().Err() == nil {
		l := [][2]any{}
		ws, _ := e.passage(resample(s, hz))
		for _, x := range ws {
			l = append(l, [2]any{math.Round(x.at*100) / 100, x.s})
		}
		b, _ := json.Marshal(l)
		w.Header().Set("X-Words", url.PathEscape(string(b)))
	}
	w.Header().Set("Content-Type", "audio/wav")
	w.Write(wav(s, hz))
}

func resample(a []float32, hz int) []float32 {
	out := make([]float32, len(a)*rate/hz)
	for i := range out {
		x := float64(i) * float64(hz) / rate
		k := int(x)
		if k+1 >= len(a) {
			break
		}
		f := float32(x - float64(k))
		out[i] = a[k]*(1-f) + a[k+1]*f
	}
	return out
}
