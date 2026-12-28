// Has Kokoro's voices read a text: voices SPEECHFOLDER OUTFOLDER
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	sherpa "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"
)

const text = "The probe slipped behind Titan just before dawn, and for a while nobody spoke. \"Are you still there?\" Wren asked. Twenty-three minutes later, the answer came back from Enceladus."

func main() {
	d := filepath.Join(os.Args[1], "say")
	for _, gb := range []bool{false, true} {
		c := sherpa.OfflineTtsConfig{MaxNumSentences: 1, SilenceScale: .2}
		k := &c.Model.Kokoro
		k.Model, k.Voices, k.Tokens, k.DataDir = d+"/model.onnx", d+"/voices.bin", d+"/tokens.txt", d+"/espeak-ng-data"
		k.Lexicon, k.Lang, k.LengthScale = d+"/lexicon-us-en.txt", "en-us", 1
		ids := map[int]string{3: "heart", 2: "bella", 6: "nicole", 9: "sarah", 5: "kore", 1: "aoede", 16: "michael", 14: "fenrir", 18: "puck"}
		if gb {
			k.Lexicon, k.Lang = d+"/lexicon-gb-en.txt", "en-gb-x-rp"
			ids = map[int]string{21: "emma", 22: "isabella", 26: "george", 25: "fable"}
		}
		c.Model.NumThreads, c.Model.Provider = 8, "cpu"
		t := time.Now()
		s := sherpa.NewOfflineTts(&c)
		if s == nil {
			fmt.Println("FAILED to open, gb", gb)
			continue
		}
		fmt.Printf("gb %v: open in %.1f s, %d voices, %d Hz\n", gb, time.Since(t).Seconds(), s.NumSpeakers(), s.SampleRate())
		for id, n := range ids {
			t = time.Now()
			a := s.Generate(text, id, 1)
			if a == nil || len(a.Samples) == 0 {
				fmt.Println(n, "FAILED")
				continue
			}
			fmt.Printf("%s: %.1f s of speech in %.1f s\n", n, float64(len(a.Samples))/float64(a.SampleRate), time.Since(t).Seconds())
			a.Save(filepath.Join(os.Args[2], n+".wav"))
		}
		t = time.Now()
		s.Generate(strings.SplitAfter(text, ". ")[0], 3, 1)
		fmt.Printf("one sentence: %.1f s\n", time.Since(t).Seconds())
		sherpa.DeleteOfflineTts(s)
	}
}
