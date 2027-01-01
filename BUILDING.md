# Building Pallas

- `main.go` starting up, one copy at a time; `web.go` the window's side (a web server only this PC can reach, with a one-time ticket)
- `dictate.go` dictation and recordings: live words, listening again at each pause, cutting long recordings at pauses
- `engine.go` the speech models, through [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx); `models.go` fetching them once (1.4 GB) into `%LocalAppData%\Pallas\speech`
- `learn.go` "My words"; `who.go` who is talking; `words.go` "new line" and "new paragraph"; `notes.go` notes, in `%AppData%\Pallas\notes`, their recordings in `sounds` beside it, and exporting
- `reader.go` the voices that read aloud (Kokoro, 366 MB, fetched when asked for); `say.go` serving them, with the time of each word, which comes from Pallas listening to its own voice
- `update.go` new versions: fetched quietly, checked against a signed list, put in place when Pallas is closed; `tools/signrelease` signs one (the private key is never in this folder)
- `export.go` notes as text, Word and PDF; `print/` the letters of the PDF and the picture behind its dark pages (`tools/night.py`)
- `audio.c`, `audio.go` microphone and sound files, through miniaudio
- `web/` the window (`player.js` plays recordings and voices along with the text, `theme.js` the colors); its layout and dial come from Europa. `tools/pallas.py` and `tools/belt.py` draw the asteroid, the rocks and the icon

Build (Go, Python 3, and a C compiler for Windows such as mingw-w64), which gives one file, `dist/Pallas.exe`:

    python3 tools/winres.py pallas.ico 0.4.1        # after changing the icon or version; python3 tools/emblem.py pallas draws the icons
    CC=x86_64-w64-mingw32-gcc bash tools/pack.sh

The speech engine's two DLLs, from the Go module `sherpa-onnx-go-windows`, go inside Pallas.exe: `tools/parts` packs them, and `parts_windows.go` puts them in `%LocalAppData%\Pallas\engine` and loads them at the start. After a new version of that module, make `parts_windows_amd64.S` again with `tools/stubs.py`.

Test: `go test .`; the window with made-up hearing: `go build -tags fake -o /tmp/pf . && node test/t.js OUT`; real speech: `Pallas.exe -selftest FOLDER -people 0` writes `selftest.txt` into a folder of sound files. The version is in `main.go`, `web/app.js` and the winres command.

A release: tag `vX.Y.Z`, with `Pallas.exe` and the two files this writes:

    go run ./tools/signrelease -key update.key -version X.Y.Z -out dist dist/Pallas.exe

A fork puts its own project name and public key at the top of `update.go`.
