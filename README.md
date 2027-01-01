<p align="center"><img src="docs/logo.png" width="180" alt="Pallas's logo: a cratered asteroid in a ring of light blue silver"></p>

# Pallas

**Dictation for Windows. Say it, or give it a recording, and it writes it down.** Everything is understood on your own PC: no account, no subscription, and nothing you say leaves your computer.

Pallas is named after 2 Pallas, one of the largest bodies in the asteroid belt. It's part of the [Nox Requiem solar system](https://nox-requiem.github.io) of apps.

> **Public beta.** Pallas works, but it's new. Expect rough edges, and please [report what you find](https://github.com/AuroraDizon/Pallas/issues).

![Pallas playing a recording, with the word being said lit up in the text](docs/playing.jpg)

## What it does

- **Live dictation.** Words appear as you say them. When you pause, Pallas listens to the whole sentence again and settles on the text.
- **Recordings.** Open an MP3, WAV, FLAC, M4A or other sound file, or drop it on the window.
- **Play it back.** The word being said lights up in the text. Click a word to jump there.
- **Reads to you.** Thirteen natural voices, American and British, read a note or just the part you select.
- **Who is talking.** Pallas can tell voices apart. Give each speaker a name once.
- **Learns your words.** Teach it names and unusual words, by typing them or by correcting the text.
- **Finds it again.** Search everything you've written down, and save the notes you choose, or all of them, as Word, PDF or plain text. PDFs can have dark pages with light text.
- **Looks the way you like.** Eleven themes, any color of your own, and an asteroid you can turn with the mouse.

| | |
|---|---|
| ![A list of notes with a search and matches marked](docs/search.jpg) | ![The voices to choose from](docs/voices.jpg) |
| **Search** every note at once | **Choose who reads** and listen to each first |
| ![Pallas in Mercury silver](docs/silver.jpg) | ![Pallas in Mars red, with the themes in Settings](docs/themes.jpg) |
| **Eleven themes,** each named after a world | **Your own colors,** letters and glass |

## Get it

1. Download **Pallas.exe** from [the newest release](https://github.com/AuroraDizon/Pallas/releases/latest) and put it in a folder of your own. It's the only file you need.
2. Open it. Windows may say it doesn't know the program yet: choose **More info**, then **Run anyway**.
3. The first time, Pallas downloads its speech files (1.4 GB). The voices for reading aloud are another 0.4 GB, only if you want them.

You need 64-bit Windows 10 or 11 and about 2 GB of free memory. A graphics card isn't needed. **English only** for now.

New versions are fetched automatically and take over the next time you close Pallas. You can switch that off in Settings.

## Pallas for Android

<img src="docs/android.jpg" width="260" align="right" alt="Pallas on a phone, showing what people say in large letters">

**It hears the people around you and shows what they say in large letters.** Put the phone on the table and read along.

- The words appear a second or two after they're said, and the screen stays on.
- Pinch to make the letters larger or smaller. The themes are there too, with a plain black and a paper one.
- Conversations are kept as text on the phone, to read again, share or delete. The sound is never kept.
- It doesn't need the internet and has no access to it.

Download **Pallas-Android-0.1.1.apk** from [the newest release](https://github.com/AuroraDizon/Pallas/releases/latest) and open it on a phone or tablet with Android 8 or newer. Android asks whether you allow installing it.

> **Very early version.** It has been tried with recordings, but hardly on real phones yet. It can miss or mishear words, so don't rely on it for anything important. It understands English and doesn't tell voices apart, and new versions have to be downloaded by hand.

<br clear="right">

## Private

Sound and text stay on your PC. Pallas for Windows goes online only to fetch its speech files from Hugging Face and to look for new versions on GitHub. What you dictate isn't kept as sound. Recordings you open are copied into Pallas's own folder so it can play them with the text, and go away when you delete the note.

## Good to know

- Speaker names are a best guess. Voices that sound alike, or people talking over each other, can mix them up.
- Pallas writes into its own window, not into other programs.

## Made with

[sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx), NVIDIA's Nemotron Speech Streaming and Parakeet TDT, pyannote, TitaNet and Kokoro. The Android app uses [Kroko-ASR](https://huggingface.co/Banafo/Kroko-ASR)'s community model by Banafo (CC BY-SA 4.0). [LICENSES.txt](LICENSES.txt) has them all.

Pallas's own code is under the [MIT License](LICENSE). Pallas.exe and the Android app also contain eSpeak NG, so each of them as a whole is under the [GPL 3](GPL-3.txt). To build it yourself, see [BUILDING.md](BUILDING.md), and [android/](android/README.md) for the phone.
