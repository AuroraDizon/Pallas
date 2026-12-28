//go:build !fake

package main

// The two listeners, both running on this computer's processor through sherpa-onnx:
// Nemotron writes words down while they are being said, and Parakeet, which hears a whole
// passage at once and is more accurate, writes the final text. Two small ones tell voices apart.

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	sherpa "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"
)

type engine struct {
	m      *models
	quick  *sherpa.OnlineRecognizer
	good   *sherpa.OfflineRecognizer
	voice  *sherpa.SpeakerEmbeddingExtractor
	hinted string     // the words Parakeet was told to expect
	mu     sync.Mutex // one passage at a time
	whoMu  sync.Mutex
}

func threads() int { return max(2, min(8, runtime.NumCPU()/2)) }

func loadEngine(m *models, words []string) (*engine, error) {
	e := &engine{m: m}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		c := sherpa.OnlineRecognizerConfig{DecodingMethod: "greedy_search", EnableEndpoint: 1,
			Rule1MinTrailingSilence: 2.4, Rule2MinTrailingSilence: 0.8, Rule3MinUtteranceLength: 3600}
		c.FeatConfig = sherpa.FeatureConfig{SampleRate: rate, FeatureDim: 80}
		t := &c.ModelConfig.Transducer
		t.Encoder, t.Decoder, t.Joiner = m.at("live", "encoder.int8.onnx"), m.at("live", "decoder.int8.onnx"), m.at("live", "joiner.int8.onnx")
		c.ModelConfig.Tokens = m.at("live", "tokens.txt")
		c.ModelConfig.NumThreads = max(2, threads()/2)
		c.ModelConfig.Provider = "cpu"
		e.quick = sherpa.NewOnlineRecognizer(&c)
	}()
	go func() {
		defer wg.Done()
		e.expect(words)
	}()
	wg.Wait()
	if e.quick == nil || e.good == nil {
		return nil, errors.New("the speech files couldn't be opened")
	}
	return e, nil
}

func (e *engine) goodConfig() *sherpa.OfflineRecognizerConfig {
	c := &sherpa.OfflineRecognizerConfig{DecodingMethod: "greedy_search"}
	c.FeatConfig = sherpa.FeatureConfig{SampleRate: rate, FeatureDim: 80}
	t := &c.ModelConfig.Transducer
	t.Encoder, t.Decoder, t.Joiner = e.m.at("final", "encoder.int8.onnx"), e.m.at("final", "decoder.int8.onnx"), e.m.at("final", "joiner.int8.onnx")
	c.ModelConfig.Tokens = e.m.at("final", "tokens.txt")
	c.ModelConfig.ModelType = "nemo_transducer"
	c.ModelConfig.NumThreads = threads()
	c.ModelConfig.Provider = "cpu"
	return c
}

// expect wakes Parakeet, telling it which unusual words may come up. It can only be told while waking.
func (e *engine) expect(words []string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if hintScore <= 0 {
		words = nil
	}
	list := strings.Join(words, "\n")
	if e.good != nil && list == e.hinted {
		return
	}
	if e.good != nil {
		sherpa.DeleteOfflineRecognizer(e.good)
		e.good = nil
	}
	c := e.goodConfig()
	if list != "" {
		at := filepath.Join(e.m.dir, "words.txt")
		if os.WriteFile(at, []byte(list+"\n"), 0o600) == nil {
			c.DecodingMethod, c.MaxActivePaths = "modified_beam_search", 4
			c.HotwordsFile, c.HotwordsScore = at, hintScore
			c.ModelConfig.ModelingUnit, c.ModelConfig.BpeVocab = "bpe", e.m.at("final", "bpe.vocab")
			e.good = sherpa.NewOfflineRecognizer(c)
		}
	}
	if e.good == nil {
		e.good = sherpa.NewOfflineRecognizer(e.goodConfig())
	}
	e.hinted = list
}

// hintScore is how strongly to expect them. Off: in a test with real voices at 2.5, Parakeet wrote
// down expected words that nobody had said. My words are put right afterwards instead (learn.go).
var hintScore float32

// passage writes down up to half a minute of speech as well as possible.
func (e *engine) passage(a []float32) ([]word, string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	s := sherpa.NewOfflineStream(e.good)
	defer sherpa.DeleteOfflineStream(s)
	s.AcceptWaveform(rate, a)
	e.good.Decode(s)
	r := s.GetResult()
	var ws []word
	for i, t := range r.Tokens {
		t = strings.ReplaceAll(t, "\u2581", " ")
		if i >= len(r.Timestamps) {
			break
		}
		if len(ws) == 0 || strings.HasPrefix(t, " ") {
			ws = append(ws, word{at: float64(r.Timestamps[i])})
		}
		ws[len(ws)-1].s += strings.TrimSpace(t)
	}
	return ws, strings.TrimSpace(r.Text)
}

// turns finds who speaks when. people is 0 when it isn't known how many there are.
func (e *engine) turns(a []float32, people int, apart float32) []turn {
	e.whoMu.Lock()
	defer e.whoMu.Unlock()
	c := sherpa.OfflineSpeakerDiarizationConfig{MinDurationOn: .25, MinDurationOff: .4}
	c.Segmentation.Pyannote.Model = e.m.at("who", "model.onnx")
	c.Segmentation.NumThreads, c.Segmentation.Provider = threads(), "cpu"
	c.Embedding = e.voiceConfig()
	c.Clustering.Threshold = apart
	if people > 0 {
		c.Clustering.NumClusters = people
	}
	d := sherpa.NewOfflineSpeakerDiarization(&c)
	if d == nil {
		return nil
	}
	defer sherpa.DeleteOfflineSpeakerDiarization(d)
	var out []turn
	for _, s := range d.Process(a) {
		out = append(out, turn{float64(s.Start), float64(s.End), s.Speaker})
	}
	return out
}

func (e *engine) voiceConfig() sherpa.SpeakerEmbeddingExtractorConfig {
	return sherpa.SpeakerEmbeddingExtractorConfig{Model: e.m.at("who", "nemo_en_titanet_small.onnx"), NumThreads: threads(), Provider: "cpu"}
}

// print turns a voice into numbers that are alike for the same person.
func (e *engine) print(a []float32) []float32 {
	e.whoMu.Lock()
	defer e.whoMu.Unlock()
	if e.voice == nil {
		c := e.voiceConfig()
		if e.voice = sherpa.NewSpeakerEmbeddingExtractor(&c); e.voice == nil {
			return nil
		}
	}
	s := e.voice.CreateStream()
	defer sherpa.DeleteOnlineStream(s)
	s.AcceptWaveform(rate, a)
	s.InputFinished()
	if !e.voice.IsReady(s) {
		return nil
	}
	return e.voice.Compute(s)
}

type listener struct {
	e *engine
	s *sherpa.OnlineStream
}

func (e *engine) listen() *listener { return &listener{e, sherpa.NewOnlineStream(e.quick)} }

// hear takes in more sound and returns the words since the last pause.
func (l *listener) hear(a []float32) string {
	l.s.AcceptWaveform(rate, a)
	return l.words()
}

func (l *listener) words() string {
	for l.e.quick.IsReady(l.s) {
		l.e.quick.Decode(l.s)
	}
	return strings.TrimSpace(l.e.quick.GetResult(l.s).Text)
}

func (l *listener) paused() bool { return l.e.quick.IsEndpoint(l.s) }
func (l *listener) reset()       { l.e.quick.Reset(l.s) }
func (l *listener) finish() string {
	l.s.AcceptWaveform(rate, make([]float32, rate))
	l.s.InputFinished()
	return l.words()
}
func (l *listener) close() { sherpa.DeleteOnlineStream(l.s) }
