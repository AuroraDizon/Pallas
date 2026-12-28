package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExport(t *testing.T) {
	n := notes{docs: t.TempDir()}
	if d := os.Getenv("PALLAS_OUT"); d != "" {
		n.docs = d // to look at them
	}
	long := strings.Repeat("The probe slipped behind Titan just before dawn, and for a while nobody spoke. ", 60)
	l := []exported{{"Captain\u2019s log", "Wren: The \u201cprobe\u201d & <co>\nSecond line\n\nSpeaker 2: Nothing yet \u2014 caf\u00e9, \u041f\u0430\u043b\u043b\u0430\u0434\u0430 \U0001F680.\n\n" + long, []string{"Speaker 2", "Wren"}}, {"Captain\u2019s log", "Other\n", nil}, {"", "Third\n", nil}}
	for _, kind := range []string{"txt", "docx", "pdf"} {
		at, err := n.export(l, kind, false)
		if err != nil {
			t.Fatal(kind, err)
		}
		if fs, _ := os.ReadDir(at); len(fs) != 3 || filepath.Ext(fs[0].Name()) != "."+kind {
			t.Error(kind, fs)
		}
		if again, _ := n.export(l, kind, false); again == at {
			t.Error("mixed two exports")
		}
		one, err := n.export(l, kind, true)
		if b, _ := os.ReadFile(one); err != nil || len(b) < 200 {
			t.Error(kind, err, len(b))
		}
		if same, _ := n.export(l, kind, true); same != one {
			t.Error("wrote the same file twice", kind)
		}
	}
	if at, err := n.export(l[1:2], "txt", false); err != nil || filepath.Base(at) != "Captain\u2019s log.txt" {
		t.Error(at, err)
	}
	if _, err := n.export(l, "exe", true); err == nil {
		t.Error("any kind goes")
	}
}
