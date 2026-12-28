// Stands in for GitHub's releases, for trying an update out: updates VERSION FOLDER PORT
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func main() {
	version, dir, at := os.Args[1], os.Args[2], "127.0.0.1:"+os.Args[3]
	http.Handle("/files/", http.StripPrefix("/files/", http.FileServer(http.Dir(dir))))
	http.HandleFunc("/repos/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(r.URL.Path)
		if !strings.HasSuffix(r.URL.Path, "/releases/latest") {
			http.NotFound(w, r)
			return
		}
		type asset struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
			Size int64  `json:"size"`
		}
		l := []asset{}
		fs, _ := os.ReadDir(dir)
		for _, f := range fs {
			if i, err := f.Info(); err == nil {
				l = append(l, asset{f.Name(), "http://" + at + "/files/" + f.Name(), i.Size()})
			}
		}
		json.NewEncoder(w).Encode(map[string]any{"tag_name": "v" + version, "assets": l})
	})
	fmt.Println(http.ListenAndServe(at, nil))
}
