package main

// What Pallas's window asks for: a small web server only this computer can reach, only with the
// key handed to Pallas's own window.

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

type App struct {
	port      int
	token     string
	models    *models
	voices    *speaker
	notes     notes
	tmp       string
	words     *wordList
	company   *company // the voices of the last note dictated to
	withNote  string
	pretend   string // a file played as the microphone, for testing
	lastSaved string
	update    *updater

	mu       sync.Mutex
	tickets  map[string]time.Time
	windows  map[chan []byte]bool
	seen     time.Time // when the last window left (or the app started)
	engine   *engine
	phase    string // "need" the speech files, "getting" them, "waking" up, "ready", "broken"
	talk     *dictation
	starting bool
	file     chan struct{} // closed to stop the file being written down
}

func newID(n int) string { b := make([]byte, n); rand.Read(b); return hex.EncodeToString(b) }

func newApp(dir, modelDir, docs, tmp string) *App {
	a := &App{token: newID(24), models: &models{dir: modelDir, files: modelFiles}, voices: &speaker{m: &models{dir: modelDir, files: sayFiles}}, words: openWords(filepath.Join(dir, "words.json")), notes: notes{filepath.Join(dir, "notes"), filepath.Join(docs, "Pallas"), filepath.Join(dir, "sounds")}, tmp: tmp,
		tickets: map[string]time.Time{}, windows: map[chan []byte]bool{}, seen: time.Now().Add(time.Minute), phase: "need"}
	a.notes.sweep()
	a.update = newUpdater(dir, func() { a.say(a.update.state()) })
	if a.models.ready() || fake {
		a.phase = "waking"
		go a.wake()
	}
	return a
}

func (a *App) wake() {
	e, err := loadEngine(a.models, a.words.hints())
	a.mu.Lock()
	if err != nil {
		a.phase = "broken"
	} else {
		a.engine, a.phase = e, "ready"
	}
	a.mu.Unlock()
	a.tellState()
}

func (a *App) download() {
	a.setPhase("getting")
	if err := a.models.fetch(a.tellState); err != nil {
		a.setPhase("need")
		return
	}
	a.setPhase("waking")
	a.wake()
}

func (a *App) setPhase(p string) { a.mu.Lock(); a.phase = p; a.mu.Unlock(); a.tellState() }

type state struct {
	K        string `json:"k"`
	Phase    string `json:"phase"`
	Have     int64  `json:"have"`
	Total    int64  `json:"total"`
	Err      string `json:"err,omitempty"`
	Say      string `json:"say"` // the voices for reading aloud: "need", "getting" or "ready"
	SayHave  int64  `json:"sayHave"`
	SayTotal int64  `json:"sayTotal"`
	SayErr   string `json:"sayErr,omitempty"`
}

func (a *App) state() state {
	_, have, err := a.models.state()
	v := a.voices.m
	getting, sayHave, sayErr := v.state()
	say := "need"
	if getting {
		say = "getting"
	} else if v.ready() || fake {
		say = "ready"
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return state{"state", a.phase, have, a.models.total(), err, say, sayHave, v.total(), sayErr}
}

func (a *App) tellState() { a.say(a.state()) }

// say sends a line to every window. A window that stopped listening misses it rather than hold things up.
func (a *App) say(v any) {
	b, _ := json.Marshal(v)
	a.mu.Lock()
	defer a.mu.Unlock()
	for c := range a.windows {
		select {
		case c <- b:
		default:
		}
	}
}

type pong struct {
	Open bool
	URL  string
}

func (s session) ping() (v pong, ok bool) {
	req, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/ping", s.Port), nil)
	req.Header.Set("X-Pallas", s.Token)
	cl := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{}}
	r, err := cl.Do(req)
	if err != nil {
		return v, false
	}
	defer r.Body.Close()
	return v, r.StatusCode == 200 && json.NewDecoder(r.Body).Decode(&v) == nil
}

func (a *App) idle(d time.Duration) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	getting, _, _ := a.voices.m.state()
	return len(a.windows) == 0 && time.Since(a.seen) > d && a.phase != "getting" && !getting
}

// quiet stops whatever is running once nobody is looking: a closed window must not keep listening.
func (a *App) quietDown() {
	a.mu.Lock()
	gone := len(a.windows) == 0 && time.Since(a.seen) > 3*time.Second
	t, f := a.talk, a.file
	if gone && f != nil {
		close(f)
		a.file = nil
	}
	a.mu.Unlock()
	if gone && t != nil {
		t.end()
	}
	a.voices.rest()
}

// ticket makes an address that lets one window in, once.
func (a *App) ticket() string {
	t := newID(20)
	a.mu.Lock()
	a.tickets[t] = time.Now()
	a.mu.Unlock()
	return a.origin() + "/enter?t=" + t
}

func (a *App) origin() string { return fmt.Sprintf("http://127.0.0.1:%d", a.port) }
func (a *App) cookie() string { return fmt.Sprintf("pallas_%d", a.port) }

func same(x, y string) bool { return subtle.ConstantTimeCompare([]byte(x), []byte(y)) == 1 }

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	// a web page somewhere else can't reach in under another name
	if r.Host != fmt.Sprintf("127.0.0.1:%d", a.port) {
		http.Error(w, "Pallas only answers on this computer.", 403)
		return
	}
	switch p := r.URL.Path; {
	case p == "/ping":
		if !same(r.Header.Get("X-Pallas"), a.token) {
			http.Error(w, "no", 403)
			return
		}
		a.mu.Lock()
		v := pong{Open: len(a.windows) > 0}
		a.mu.Unlock()
		if !v.Open {
			v.URL = a.ticket()
		}
		reply(w, v)
	case p == "/enter":
		t := r.URL.Query().Get("t")
		a.mu.Lock()
		at, ok := a.tickets[t]
		delete(a.tickets, t)
		a.mu.Unlock()
		if ok && time.Since(at) < 2*time.Minute {
			http.SetCookie(w, &http.Cookie{Name: a.cookie(), Value: a.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		}
		http.Redirect(w, r, "/", http.StatusFound)
	case strings.HasPrefix(p, "/_"):
		c, err := r.Cookie(a.cookie())
		if err != nil || !same(c.Value, a.token) {
			http.Error(w, "Open Pallas from its icon to get in.", 401)
			return
		}
		// other programs on this computer have pages too (same address, other port): only ours may ask
		if o := r.Header.Get("Origin"); o != a.origin() && !(o == "" && r.Header.Get("Sec-Fetch-Site") == "same-origin") {
			http.Error(w, "Not from Pallas's window.", 403)
			return
		}
		a.serve(w, r, p)
	default:
		static(w, r)
	}
}

func fail(w http.ResponseWriter, err error) { http.Error(w, err.Error(), 500) }

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func static(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if p == "" {
		p = "index.html"
	}
	sub, _ := fs.Sub(webFS, "web")
	b, err := fs.ReadFile(sub, p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	types := map[string]string{".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8", ".woff2": "font/woff2", ".png": "image/png", ".webp": "image/webp", ".txt": "text/plain; charset=utf-8"}
	if t := types[path.Ext(p)]; t != "" {
		w.Header().Set("Content-Type", t)
	}
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(b))
}

func (a *App) serve(w http.ResponseWriter, r *http.Request, p string) {
	post := r.Method == "POST"
	switch {
	case p == "/_live":
		a.live(w, r)
	case p == "/_state":
		reply(w, a.state())
	case p == "/_get" && post:
		a.mu.Lock()
		ok := a.phase == "need"
		if ok {
			a.phase = "getting"
		}
		a.mu.Unlock()
		if ok {
			go a.download()
		}
	case p == "/_voices" && r.Method == "GET":
		reply(w, sayVoices)
	case p == "/_voices" && post:
		if busy, _, _ := a.voices.m.state(); !busy {
			go a.voices.m.fetch(a.tellState)
		}
	case p == "/_read":
		a.serveSay(w, r)
	case p == "/_mics":
		n, std := mics()
		reply(w, map[string]any{"names": n, "standard": std})
	case p == "/_talk" && post:
		if err := a.startTalk(r.URL.Query()); err != nil {
			http.Error(w, err.Error(), 409)
		}
	case p == "/_hush" && post:
		a.mu.Lock()
		t := a.talk
		a.mu.Unlock()
		if t != nil {
			t.end()
		}
	case p == "/_say" && post:
		a.sayWord(w, r)
	case p == "/_words" && r.Method == "GET":
		reply(w, a.words.all())
	case p == "/_words" && r.Method == "PUT":
		var l []entry
		if json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&l) != nil {
			http.Error(w, "unreadable", 400)
		} else if err := a.words.set(l); err != nil {
			fail(w, err)
		} else {
			a.mu.Lock()
			e := a.engine
			a.mu.Unlock()
			if e != nil {
				go e.expect(a.words.hints())
			}
		}
	case p == "/_file" && post:
		a.takeFile(w, r)
	case p == "/_file" && r.Method == "DELETE":
		a.mu.Lock()
		if a.file != nil {
			close(a.file)
			a.file = nil
		}
		a.mu.Unlock()
	case p == "/_notes" && r.Method == "GET":
		reply(w, a.notes.all())
	case p == "/_notes" && r.Method == "PUT":
		var n note
		if err := json.NewDecoder(io.LimitReader(r.Body, 64<<20)).Decode(&n); err != nil {
			http.Error(w, "unreadable", 400)
		} else if err := a.notes.put(n); err != nil {
			fail(w, err)
		}
	case strings.HasPrefix(p, "/_notes/") && r.Method == "DELETE":
		if id := p[8:]; !goodID.MatchString(id) {
			http.Error(w, "bad name", 400)
		} else if err := os.Remove(a.notes.path(id)); err != nil && !os.IsNotExist(err) {
			fail(w, err)
		}
	case p == "/_savesound" && post:
		at, err := a.notes.saveSound(r.URL.Query().Get("note"), r.URL.Query().Get("title"))
		if err != nil {
			fail(w, err)
			return
		}
		a.mu.Lock()
		a.lastSaved = at
		a.mu.Unlock()
		reply(w, map[string]string{"name": filepath.Base(at)})
	case p == "/_bug" && post:
		openWeb("https://github.com/" + project + "/issues/new?title=" + url.QueryEscape(r.URL.Query().Get("title")) + "&body=" + url.QueryEscape(r.URL.Query().Get("body")))
	case strings.HasPrefix(p, "/_sound/") && r.Method == "DELETE":
		if id := p[8:]; !goodID.MatchString(id) {
			http.Error(w, "bad name", 400)
		} else if err := a.notes.dropSound(id); err != nil {
			fail(w, err)
		}
	case strings.HasPrefix(p, "/_sound/") || strings.HasPrefix(p, "/_times/"):
		id := p[8:]
		at := ""
		if goodID.MatchString(id) {
			if at = a.notes.sound(id); strings.HasPrefix(p, "/_times/") {
				at = filepath.Join(a.notes.sounds, id+".words")
				w.Header().Set("Content-Type", "application/json")
			}
		}
		f, err := os.Open(at)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		http.ServeContent(w, r, filepath.Base(at), time.Time{}, f)
	case p == "/_export" && post:
		var v struct {
			Notes []exported
			Kind  string
			One   bool
			Dark  bool
		}
		if json.NewDecoder(io.LimitReader(r.Body, 256<<20)).Decode(&v) != nil || len(v.Notes) == 0 {
			http.Error(w, "unreadable", 400)
			return
		}
		at, err := a.notes.export(v.Notes, v.Kind, v.One, v.Dark)
		if err != nil {
			fail(w, err)
			return
		}
		a.mu.Lock()
		a.lastSaved = at
		a.mu.Unlock()
		reply(w, map[string]string{"name": filepath.Base(at)})
	case p == "/_update" && post:
		a.serveUpdate(w, r)
	case p == "/_show" && post:
		a.mu.Lock()
		at := a.lastSaved
		a.mu.Unlock()
		if at != "" {
			showInFolder(at)
		}
	case p == "/_privacy" && post:
		openSettings("privacy-microphone")
	default:
		http.NotFound(w, r)
	}
}

func (a *App) startTalk(q url.Values) error {
	a.mu.Lock()
	e := a.engine
	if e == nil || a.talk != nil || a.starting || a.file != nil {
		a.mu.Unlock()
		return fmt.Errorf("not now")
	}
	a.starting = true
	a.mu.Unlock()
	src, err := a.listenTo(q.Get("mic"))
	a.mu.Lock()
	defer a.mu.Unlock()
	a.starting = false
	if err != nil {
		return err
	}
	var who *company
	if people, err := strconv.Atoi(q.Get("people")); err == nil && people >= 0 {
		if a.company == nil || a.withNote != q.Get("note") {
			n, _ := strconv.Atoi(q.Get("known"))
			a.company, a.withNote = &company{before: n}, q.Get("note")
		}
		who = a.company
		who.most, who.now = people, 0
	}
	var tp *tape
	kept := ""
	var keep func([]word)
	if q.Get("rec") == "1" {
		if tp, err = a.notes.tape(q.Get("note")); err == errOtherSound {
			kept = "other"
		} else if err != nil {
			kept = "failed"
		} else {
			src, keep = taped{src, tp}, tp.heard
		}
	}
	t := startDictation(e, src, a.words.fix, who, keep, func(v event) { a.say(v) })
	a.talk = t
	go func() {
		<-t.done
		if tp != nil {
			if kept = "kept"; tp.close() != nil {
				kept = "failed"
			}
		}
		a.mu.Lock()
		a.talk = nil
		a.mu.Unlock()
		a.say(event{K: "hushed", Text: kept})
	}()
	return nil
}

func (a *App) listenTo(name string) (source, error) {
	if a.pretend != "" {
		f, err := openSound(a.pretend)
		return &paced{f: f}, err
	}
	m, err := openMic(name)
	return m, err
}

// sayWord listens for one word or name, and tells how Pallas hears it.
func (a *App) sayWord(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	e := a.engine
	if e == nil || a.talk != nil || a.starting || a.file != nil {
		a.mu.Unlock()
		http.Error(w, "not now", 409)
		return
	}
	a.starting = true
	a.mu.Unlock()
	defer func() { a.mu.Lock(); a.starting = false; a.mu.Unlock() }()
	src, err := a.listenTo(r.URL.Query().Get("mic"))
	if err != nil {
		http.Error(w, err.Error(), 409)
		return
	}
	heard := listenOnce(src, func(b []float32) { a.say(event{K: "level", Bands: b}) }, r.Context().Done())
	src.close()
	a.say(event{K: "level"})
	t := ""
	if heard != nil {
		_, t = e.passage(heard)
	}
	reply(w, map[string]string{"heard": plain(t)})
}

var soundExt = regexp.MustCompile(`^\.[a-z0-9]{1,5}$`)

// takeFile receives a sound file from the window. Formats only the browser knows (such as m4a)
// come a second time as bare 16-bit samples: ?raw=1.
func (a *App) takeFile(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	e := a.engine
	if e == nil || a.talk != nil || a.starting || a.file != nil {
		a.mu.Unlock()
		http.Error(w, "not now", 409)
		return
	}
	stop := make(chan struct{})
	a.file = stop
	a.mu.Unlock()
	name, _ := url.PathUnescape(r.Header.Get("X-Name"))
	people, err := strconv.Atoi(r.URL.Query().Get("people"))
	if err != nil {
		people = -1
	}
	started := false
	free := func() {
		a.mu.Lock()
		if a.file == stop {
			a.file = nil
		}
		a.mu.Unlock()
	}
	defer func() {
		if !started {
			free()
		}
	}()
	id, raw := r.URL.Query().Get("note"), r.URL.Query().Get("raw") != ""
	if !goodID.MatchString(id) {
		http.Error(w, "bad name", 400)
		return
	}
	folder := a.notes.sounds // the recording stays, to be played with the text; bare samples don't
	if raw {
		folder = a.tmp
	}
	os.MkdirAll(folder, 0o700)
	ext := strings.ToLower(filepath.Ext(filepath.Base(name)))
	if !soundExt.MatchString(ext) {
		ext = ".sound"
	}
	f, err := os.CreateTemp(folder, ".new-*"+ext)
	if err != nil {
		fail(w, err)
		return
	}
	_, err = io.Copy(f, r.Body)
	if e := f.Close(); err == nil {
		err = e
	}
	at := f.Name()
	if err == nil && !raw {
		if old := a.notes.sound(id); old != "" {
			os.Remove(old)
		}
		if at = filepath.Join(folder, id+ext); os.Rename(f.Name(), at) != nil {
			at = f.Name()
		}
	}
	if err != nil {
		os.Remove(f.Name())
		fail(w, err)
		return
	}
	var src source
	var frames int64
	if raw {
		s, err := openRaw(at)
		if err != nil {
			os.Remove(at)
			fail(w, err)
			return
		}
		src, frames = s, s.frames
	} else {
		s, err := openSound(at)
		if err != nil {
			http.Error(w, "unknown format", 415)
			return
		}
		src, frames = s, s.frames
	}
	started = true
	go func() {
		ws, err := transcribe(e, src, frames, people, stop, a.words.fix, func(v event) { a.say(v) })
		if raw {
			os.Remove(at)
		}
		if e := a.notes.keepWords(id, ws); err == nil {
			err = e
		}
		free()
		v := event{K: "filed"}
		if err != nil {
			v.Text = err.Error()
		}
		a.say(v)
	}()
	w.WriteHeader(204)
}

type rawFile struct {
	f      *os.File
	frames int64
}

func openRaw(p string) (*rawFile, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	s, _ := f.Stat()
	return &rawFile{f, s.Size() / 2}, nil
}

func (r *rawFile) read(b []float32) (int, error) {
	raw := make([]byte, len(b)*2)
	n, _ := io.ReadFull(r.f, raw)
	if n < 2 {
		return 0, io.EOF
	}
	for i := 0; i < n/2; i++ {
		b[i] = float32(int16(binary.LittleEndian.Uint16(raw[i*2:]))) / math.MaxInt16
	}
	return n / 2, nil
}
func (r *rawFile) close() { r.f.Close() }

func (a *App) live(w http.ResponseWriter, r *http.Request) {
	f, ok := w.(http.Flusher)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	c := make(chan []byte, 2000)
	a.mu.Lock()
	a.windows[c] = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		delete(a.windows, c)
		a.seen = time.Now()
		a.mu.Unlock()
	}()
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for _, v := range []any{a.state(), a.update.state()} {
		b, _ := json.Marshal(v)
		fmt.Fprintf(w, "data: %s\n\n", b)
	}
	f.Flush()
	for {
		var err error
		select {
		case <-r.Context().Done():
			return
		case b := <-c:
			_, err = fmt.Fprintf(w, "data: %s\n\n", b)
		case <-tick.C:
			_, err = io.WriteString(w, ": here\n\n")
		}
		if err != nil {
			return
		}
		f.Flush()
	}
}
