package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdate(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	files := map[string]string{"Pallas.exe": "#!/bin/sh\n[ \"$1\" = -works ]\n", "onnxruntime.dll": "same", "sherpa-onnx-c-api.dll": "new hearing"}
	version, asked := "99.0.0", ""
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sums := map[string]string{}
		for n, b := range files {
			h := sha256.Sum256([]byte(b))
			sums[n] = hex.EncodeToString(h[:])
		}
		list, _ := json.Marshal(map[string]any{"app": "pallas", "version": version, "files": sums})
		n := filepath.Base(r.URL.Path)
		asked += n + " "
		switch n {
		case "latest":
			var l []string
			for _, n := range append([]string{updateList, updateList + ".sig"}, updateFiles...) {
				l = append(l, fmt.Sprintf(`{"name":%q,"size":%d,"browser_download_url":"%s/%s"}`, n, len(files[n]), s.URL, n))
			}
			fmt.Fprintf(w, `{"tag_name":"v%s","assets":[%s]}`, version, strings.Join(l, ","))
		case updateList:
			w.Write(list)
		case updateList + ".sig":
			fmt.Fprint(w, base64.StdEncoding.EncodeToString(ed25519.Sign(priv, list)))
		default:
			b := files[n]
			if asked == "tampered" || strings.Contains(asked, "TAMPER") {
				b += "!"
			}
			fmt.Fprint(w, b)
		}
	}))
	defer s.Close()
	fresh := func() *updater {
		u := newUpdater(t.TempDir(), func() {})
		u.home, u.api, u.key = t.TempDir(), s.URL, base64.StdEncoding.EncodeToString(pub)
		for _, n := range updateFiles {
			os.WriteFile(filepath.Join(u.home, n), []byte("old"), 0o755)
		}
		os.WriteFile(filepath.Join(u.home, "onnxruntime.dll"), []byte("same"), 0o644)
		return u
	}
	is := func(u *updater, n, want string) {
		t.Helper()
		if b, _ := os.ReadFile(filepath.Join(u.home, n)); string(b) != want {
			t.Errorf("%s is %q, want %q", n, b, want)
		}
	}
	u := fresh()
	if u.look(); u.Stage != "ready" || u.To != "99.0.0" || strings.Contains(asked, "onnxruntime") {
		t.Fatal(u.Stage, u.Err, asked)
	}
	is(u, "Pallas.exe", "old") // nothing changes while Pallas is open
	os.Chmod(filepath.Join(u.home, "update", "Pallas.exe"), 0o755)
	if err := u.install(); err != nil {
		t.Fatal(err)
	}
	is(u, "Pallas.exe", files["Pallas.exe"])
	is(u, "sherpa-onnx-c-api.dll", "new hearing")
	u.clean()
	if l, _ := os.ReadDir(u.home); len(l) != 3 {
		t.Error("left something behind", l)
	}
	files["Pallas.exe"] = "#!/bin/sh\nexit 1\n" // one that doesn't run is put back
	u = fresh()
	u.look()
	os.Chmod(filepath.Join(u.home, "update", "Pallas.exe"), 0o755)
	if u.install() == nil {
		t.Error("kept a broken update")
	}
	is(u, "Pallas.exe", "old")
	is(u, "sherpa-onnx-c-api.dll", "old")
	u = fresh()
	u.key = updateKey
	if u.look(); u.Stage != "error" || !strings.Contains(u.Err, "signature") {
		t.Error("took another key's update", u.Stage, u.Err)
	}
	asked = "TAMPER"
	if u = fresh(); true {
		u.look()
	}
	if _, err := os.Stat(filepath.Join(u.home, "update")); u.Stage != "error" || err == nil {
		t.Error("took a changed file", u.Stage)
	}
	version = appVersion
	if u = fresh(); true {
		u.look()
	}
	if u.Stage != "" {
		t.Error("the same version again", u.Stage, u.Err)
	}
	if u.setAuto(false); newUpdater(filepath.Dir(u.file), nil).Auto {
		t.Error("the switch isn't kept")
	}
}

func TestExport(t *testing.T) {
	n := notes{docs: t.TempDir()}
	l := []exported{{"Log", "One\nTwo\n"}, {"Log", "Other\n"}, {"", "Third\n"}}
	at, err := n.export(l, false)
	if err != nil {
		t.Fatal(err)
	}
	fs, _ := os.ReadDir(at)
	if len(fs) != 3 {
		t.Error(fs)
	}
	at2, _ := n.export(l, false)
	if at2 == at {
		t.Error("mixed two exports")
	}
	one, _ := n.export(l, true)
	b, _ := os.ReadFile(one)
	if s := string(b); !strings.Contains(s, "One\r\nTwo") || strings.Index(s, "Other") > strings.Index(s, "Third") {
		t.Errorf("%q", s)
	}
}
