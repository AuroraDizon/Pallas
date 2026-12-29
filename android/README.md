# Pallas for Android

Listens to the people around the phone and shows what they say in large letters, on the phone itself. It has no access to the internet.

- `src/`: `Main` is the window, `Listener` the microphone and its threads, `Gain` turns quiet voices up, `Ears` writes the words down (sherpa-onnx with the Kroko model), `Talks` keeps earlier conversations.
- `web/`: the screens. `pack.py` puts them into one page, with the themes, letters and icons of the Windows app.
- `build.sh` makes `out/Pallas.apk` and says what it needs. Updates need the same signing key.
- `test/screens.js` tries the screens in Chromium, `test/run.sh` the whole app on Linux with a recorded voice, and `test/Try.java` writes down sound files.
