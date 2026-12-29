package main

// New versions. Each release on GitHub carries Pallas-update.json (its version and the SHA-256 of
// its files) and Pallas-update.json.sig, signed with the project's private update key
// (tools/signrelease). Pallas only installs what that key signed. A fork puts its own project name
// and public key here.
//
// An update is fetched quietly into the folder "update" beside the program and waits there until
// Pallas is closed, so it never gets in the way of a dictation. Then the files change places, and
// the new program is asked whether it runs. If it doesn't, the old files are put back.

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	project     = "AuroraDizon/Pallas"
	updateKey   = "801WH8j70t40qUoy+wpKYg8JYneDYy6EmQd+ozgwtMo="
	updateList  = "Pallas-update.json"
	releasesAPI = "https://api.github.com"
)

// Another place to look, for trying an update out: go build -ldflags "-X main.tryAPI=http://127.0.0.1:PORT -X main.tryKey=..."
var tryAPI, tryKey string

// The files an update may replace; the first is the program itself. (Until 0.3.1 two more lay beside it.)
var updateFiles = []string{"Pallas.exe"}

type updater struct {
	mu    sync.Mutex
	file  string // the switch, kept in the notes' folder
	home  string // where Pallas.exe is
	bad   string // where the version that didn't run here is kept
	key   string
	api   string
	tell  func()
	Auto  bool     `json:"auto"`
	Stage string   `json:"stage"` // "", "looking", "getting", "ready" or "error"
	To    string   `json:"to"`    // the version found
	Pct   int      `json:"pct"`
	Err   string   `json:"err"`
	fresh []string // what waits in the update folder
	again bool     // open the new version once the window is gone
}

func newUpdater(dir string, tell func()) *updater {
	u := &updater{file: filepath.Join(dir, "settings.json"), bad: filepath.Join(dir, "update-failed"), key: updateKey, api: releasesAPI, tell: tell, Auto: true}
	if tryAPI != "" {
		u.api, u.key = tryAPI, tryKey
	}
	if exe, err := os.Executable(); err == nil {
		if e, err := filepath.EvalSymlinks(exe); err == nil {
			exe = e
		}
		u.home = filepath.Dir(exe)
	}
	var s struct{ NoUpdates bool }
	if b, err := os.ReadFile(u.file); err == nil && json.Unmarshal(b, &s) == nil {
		u.Auto = !s.NoUpdates
	}
	return u
}

func (u *updater) setAuto(on bool) error {
	u.mu.Lock()
	u.Auto = on
	u.mu.Unlock()
	b, _ := json.Marshal(map[string]bool{"noUpdates": !on})
	err := writeWhole(u.file, b)
	u.tell()
	return err
}

func (u *updater) state() map[string]any {
	u.mu.Lock()
	defer u.mu.Unlock()
	return map[string]any{"k": "update", "auto": u.Auto, "stage": u.Stage, "to": u.To, "pct": u.Pct, "err": u.Err}
}

func (u *updater) set(stage, err string, pct int) {
	u.mu.Lock()
	u.Stage, u.Err, u.Pct = stage, err, pct
	u.mu.Unlock()
	u.tell()
}

// watch looks for a new version soon after Pallas is opened, and twice a day while it stays open.
func (u *updater) watch(own bool) {
	time.Sleep(8 * time.Second)
	u.clean()
	for own {
		u.mu.Lock()
		on := u.Auto
		u.mu.Unlock()
		if on {
			u.look()
		}
		time.Sleep(12 * time.Hour)
	}
}

func (u *updater) look() {
	u.mu.Lock()
	busy := u.Stage == "looking" || u.Stage == "getting" || u.Stage == "ready"
	if !busy {
		u.Stage, u.Err = "looking", ""
	}
	u.mu.Unlock()
	if busy {
		return
	}
	u.tell()
	if err := u.get(); err != nil {
		os.RemoveAll(filepath.Join(u.home, "update"))
		u.set("error", err.Error(), 0)
	}
}

// newer compares versions like 1.2.10.
func newer(a, b string) bool {
	parts := func(s string) (out [3]int) {
		for i, p := range strings.SplitN(strings.TrimPrefix(s, "v"), ".", 3) {
			n, err := strconv.Atoi(p)
			if err != nil {
				return [3]int{-1}
			}
			out[i] = n
		}
		return
	}
	x, y := parts(a), parts(b)
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

var errNothingThere = errors.New("The update isn't on GitHub any more.")

func fetch(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Pallas/"+appVersion)
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, errors.New("GitHub couldn't be reached.")
	}
	if r.StatusCode != 200 {
		r.Body.Close()
		if r.StatusCode == 404 {
			return nil, errNothingThere
		}
		return nil, fmt.Errorf("GitHub answered %d.", r.StatusCode)
	}
	return r, nil
}

func fetchSmall(url string) ([]byte, error) {
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Second)
	defer stop()
	r, err := fetch(ctx, url)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	return io.ReadAll(io.LimitReader(r.Body, 1<<20))
}

// get asks for the latest release and, when it is newer, fetches what differs from the files here.
func (u *updater) get() error {
	b, err := fetchSmall(u.api + "/repos/" + project + "/releases/latest")
	if err == errNothingThere {
		u.set("", "", 0) // nothing released yet
		return nil
	}
	if err != nil {
		return err
	}
	var rel struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
			Size int64  `json:"size"`
		} `json:"assets"`
	}
	if json.Unmarshal(b, &rel) != nil {
		return errors.New("GitHub's answer couldn't be read.")
	}
	if !newer(rel.Tag, appVersion) {
		u.set("", "", 0)
		return nil
	}
	url, size := map[string]string{}, map[string]int64{}
	for _, x := range rel.Assets {
		if strings.HasPrefix(x.URL, "https://github.com/"+project+"/releases/download/") || u.api != releasesAPI {
			url[x.Name], size[x.Name] = x.URL, x.Size
		}
	}
	version := strings.TrimPrefix(rel.Tag, "v")
	if b, err := os.ReadFile(u.bad); err == nil && string(b) == version {
		return errors.New("Pallas " + version + " didn't run on this PC, so Pallas waits for the version after it.")
	}
	if url[updateList] == "" || url[updateList+".sig"] == "" {
		return errors.New("Pallas " + version + " is out, but it can't be installed from here. Get it from GitHub.")
	}
	list, err := fetchSmall(url[updateList])
	if err != nil {
		return err
	}
	sig, err := fetchSmall(url[updateList+".sig"])
	if err != nil {
		return err
	}
	want, err := checkList(list, sig, u.key, version)
	if err != nil {
		return err
	}
	u.mu.Lock()
	u.To = version
	u.mu.Unlock()
	u.set("getting", "", 0)
	var need []string
	var all int64
	for _, n := range updateFiles {
		if h, err := hashOf(filepath.Join(u.home, n)); want[n] != "" && (err != nil || h != want[n]) {
			if url[n] == "" {
				return errNothingThere
			}
			need, all = append(need, n), all+size[n]
		}
	}
	at := filepath.Join(u.home, "update")
	os.RemoveAll(at)
	if err := os.Mkdir(at, 0o755); err != nil {
		return errors.New("Pallas can't change the folder it's in (" + u.home + "). Move it to a folder of your own.")
	}
	var got int64
	for _, n := range need {
		if err := u.fetchTo(filepath.Join(at, n), url[n], want[n], size[n], func(k int64) {
			got += k
			p := int(got * 100 / max(all, 1))
			u.mu.Lock()
			moved := p != u.Pct
			u.mu.Unlock()
			if moved {
				u.set("getting", "", min(p, 100))
			}
		}); err != nil {
			return err
		}
	}
	u.mu.Lock()
	u.fresh = need
	u.mu.Unlock()
	u.set("ready", "", 100)
	return nil
}

func (u *updater) fetchTo(at, url, want string, size int64, tell func(int64)) error {
	f, err := os.Create(at)
	if err != nil {
		return err
	}
	defer f.Close()
	ctx, stop := context.WithTimeout(context.Background(), 30*time.Minute)
	defer stop()
	r, err := fetch(ctx, url)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	h := sha256.New()
	if _, err = io.Copy(io.MultiWriter(f, h, counted(tell)), io.LimitReader(r.Body, 200<<20)); err != nil {
		return errors.New("The download stopped part way. Pallas will try again later.")
	}
	if hex.EncodeToString(h.Sum(nil)) != want {
		return errors.New("The downloaded file isn't the one that was signed, so it wasn't installed.")
	}
	return f.Close()
}

type counted func(int64)

func (c counted) Write(b []byte) (int, error) { c(int64(len(b))); return len(b), nil }

func hashOf(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	_, err = io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), err
}

// checkList reads the release's signed list and gives the SHA-256 of its files.
func checkList(list, sig []byte, key, version string) (map[string]string, error) {
	pub, err := base64.StdEncoding.DecodeString(key)
	s, err2 := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	if err != nil || err2 != nil || len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, list, s) {
		return nil, errors.New("The update's signature doesn't match, so it wasn't installed.")
	}
	var m struct {
		App, Version string
		Files        map[string]string
	}
	if json.Unmarshal(list, &m) != nil || m.App != "pallas" || m.Version != version || !newer(m.Version, appVersion) || m.Files[updateFiles[0]] == "" {
		return nil, errors.New("The update's list doesn't match this release, so it wasn't installed.")
	}
	return m.Files, nil
}

// waiting tells whether an update is there to be put in place, and whether Pallas should open again.
func (u *updater) waiting() (ready, again bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.Stage == "ready", u.again
}

// install puts the new files in place, once nobody uses Pallas. Windows lets the files of a running
// program be renamed, though not removed, so the old ones stay as .old until the next start.
func (u *updater) install() error {
	at := filepath.Join(u.home, "update")
	var moved []string
	back := func() {
		for _, n := range moved {
			p := filepath.Join(u.home, n)
			os.Remove(p)
			os.Rename(p+".old", p)
		}
	}
	for _, n := range u.fresh {
		p := filepath.Join(u.home, n)
		os.Remove(p + ".old")
		if err := os.Rename(p, p+".old"); err != nil && !os.IsNotExist(err) {
			back()
			return err
		}
		moved = append(moved, n)
		if err := os.Rename(filepath.Join(at, n), p); err != nil {
			back()
			return err
		}
	}
	os.RemoveAll(at)
	ctx, stop := context.WithTimeout(context.Background(), time.Minute)
	defer stop()
	c := exec.CommandContext(ctx, filepath.Join(u.home, updateFiles[0]), "-works")
	quiet(c)
	if err := c.Run(); err != nil {
		back()
		os.WriteFile(u.bad, []byte(u.To), 0o600)
		return errors.New("The new one doesn't run on this PC. Pallas will wait for the version after it.")
	}
	return nil
}

// clean removes the files an earlier update replaced.
func (u *updater) clean() {
	for _, n := range updateFiles {
		os.Remove(filepath.Join(u.home, n+".old"))
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.Stage == "" || u.Stage == "error" { // not when somebody has already asked for a new version
		os.RemoveAll(filepath.Join(u.home, "update"))
	}
}

func (a *App) serveUpdate(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Query().Get("do") {
	case "on", "off":
		if err := a.update.setAuto(r.URL.Query().Get("do") == "on"); err != nil {
			fail(w, err)
		}
	case "look":
		a.update.look()
		reply(w, a.update.state())
	case "now":
		a.mu.Lock()
		busy := a.talk != nil || a.file != nil || a.starting
		a.mu.Unlock()
		if ready, _ := a.update.waiting(); !ready || busy {
			http.Error(w, "not now", 409)
			return
		}
		a.update.mu.Lock()
		a.update.again = true
		a.update.mu.Unlock()
		a.say(map[string]string{"k": "leave"})
	default:
		http.Error(w, "unknown", 400)
	}
}
