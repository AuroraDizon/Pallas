// Pallas for Windows: say it, or give it a recording, and it writes it down. Everything is
// heard on this computer; only the speech files themselves are downloaded, once.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

var appVersion = "0.4.1"

const firstPort = 47971

type session struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
}

func main() {
	dir := flag.String("data", "", "folder to keep notes in")
	docs := flag.String("documents", "", "the Documents folder")
	speech := flag.String("speech", "", "folder of the speech files")
	noWindow := flag.Bool("no-window", false, "don't open a window; write its address to address.txt (for testing)")
	pretend := flag.String("pretend-mic", "", "play this sound file as the microphone (for testing)")
	test := flag.String("selftest", "", "write down every sound file in this folder, into selftest.txt there")
	people := flag.Int("people", -1, "with -selftest: tell this many voices apart, 0 when not known")
	hint := flag.Float64("hint", float64(hintScore), "with -selftest: how strongly to expect the words in My words")
	works := flag.Bool("works", false, "only see whether Pallas starts at all (used by updates)")
	flag.Parse()
	own := *dir == ""
	cache, err := os.UserCacheDir()
	if err != nil {
		stopWith("Pallas couldn't find where Windows keeps settings. " + err.Error())
	}
	cache = filepath.Join(cache, "Pallas")
	if err := loadParts(cache); err != nil {
		if *works {
			os.Exit(1)
		}
		stopWith("Pallas couldn't start its speech engine. " + err.Error())
	}
	if *works {
		return
	}
	if own {
		c, err := os.UserConfigDir()
		if err != nil {
			stopWith("Pallas couldn't find where Windows keeps settings. " + err.Error())
		}
		*dir = filepath.Join(c, "Pallas")
	} else {
		cache = *dir
	}
	if *docs == "" {
		*docs = documents()
	}
	if *speech == "" {
		*speech = filepath.Join(cache, "speech")
	}
	if *test != "" {
		hintScore = float32(*hint)
		selftest(*test, *speech, *people)
		return
	}
	if err := os.MkdirAll(*dir, 0o700); err != nil {
		stopWith("Pallas couldn't make the folder for its notes. " + err.Error())
	}
	profile := filepath.Join(cache, "window")

	// already running? Bring it forward, or give it a window again.
	sesFile := filepath.Join(*dir, "session.json")
	if b, err := os.ReadFile(sesFile); err == nil {
		var s session
		if json.Unmarshal(b, &s) == nil && s.Port > 0 {
			if v, ok := s.ping(); ok {
				if v.Open {
					bringForward()
				} else if !*noWindow {
					openWindow(v.URL, profile)
				}
				return
			}
		}
	}

	tmp := filepath.Join(cache, "sound")
	os.RemoveAll(tmp) // recordings left behind if the PC went off half-way
	a := newApp(*dir, *speech, *docs, tmp)
	a.pretend = *pretend
	var ln net.Listener
	for p := firstPort; p < firstPort+20; p++ {
		if ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p)); err == nil {
			a.port = p
			break
		}
	}
	if ln == nil {
		stopWith("Pallas couldn't start. " + err.Error())
	}
	b, _ := json.Marshal(session{a.port, a.token})
	os.WriteFile(sesFile, b, 0o600)
	go http.Serve(ln, a)
	go a.update.watch(own)
	url := a.ticket()
	if *noWindow {
		os.WriteFile(filepath.Join(*dir, "address.txt"), []byte(url), 0o600)
		fmt.Println(url)
		select {}
	}
	if err := openWindow(url, profile); err != nil {
		os.Remove(sesFile)
		stopWith("Pallas couldn't open its window. It needs Microsoft Edge (part of Windows) or Google Chrome.")
	}
	nameWindows()
	// when the last window has been closed for a little while, stop
	for !a.idle(6 * time.Second) {
		if _, again := a.update.waiting(); again && a.idle(time.Second) {
			break
		}
		a.quietDown()
		time.Sleep(time.Second)
	}
	os.Remove(sesFile)
	ready, again := a.update.waiting()
	if !ready {
		return
	}
	ln.Close()
	err = a.update.install()
	if again {
		if err != nil {
			showError("Pallas " + a.update.To + " couldn't be put in place, so the version you had is back. " + err.Error())
		}
		var args []string
		if !own {
			args = []string{"-data", *dir}
		}
		exec.Command(filepath.Join(a.update.home, updateFiles[0]), args...).Start()
	}
}

func stopWith(msg string) {
	showError(msg)
	os.Exit(1)
}
