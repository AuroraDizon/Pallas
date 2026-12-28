# Real speech, on Windows: .\real.ps1 PALLAS.EXE
param([string]$exe)
$ErrorActionPreference = 'Stop'; $ProgressPreference = 'SilentlyContinue'
$d = Join-Path $PSScriptRoot 'sounds'; New-Item -ItemType Directory -Force $d | Out-Null
$hf = 'https://huggingface.co/csukuangfj2/sherpa-onnx-nemotron-speech-streaming-en-0.6b-560ms-int8-2026-04-25/resolve/main/test_wavs/'
Invoke-WebRequest ($hf + '0.wav') -OutFile "$d\human1.wav"; Invoke-WebRequest ($hf + '1.wav') -OutFile "$d\human2.wav"
Invoke-WebRequest 'https://huggingface.co/csukuangfj/sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8/resolve/main/test_wavs/0.wav' -OutFile "$d\human3.wav"
Invoke-WebRequest ($hf + 'trans.txt') -OutFile "$d\..\human-truth.md"
Add-Type -AssemblyName System.Speech
$s = New-Object System.Speech.Synthesis.SpeechSynthesizer
$v = @($s.GetInstalledVoices() | ForEach-Object { $_.VoiceInfo.Name }); "voices: $($v -join ', ')"
$f = New-Object System.Speech.AudioFormat.SpeechAudioFormatInfo 16000, Sixteen, Mono
$lines = @('Good evening. The probe passed Enceladus an hour ago, and Pallas is next.', 'Did the crew of the Saturna see anything unusual on the way there?', 'Only dust. But Captain Idrisova wants a second look at the crater before we leave.', 'Then tell Idrisova to hurry. We lose the sun in twenty minutes, and the batteries are nearly empty.', 'I will. New paragraph. She will not like it, but she knows Pallas better than any of us.')
$s.SetOutputToWaveFile("$d\two-voices.wav", $f)
for ($i = 0; $i -lt $lines.Count; $i++) { $s.SelectVoice($v[$i % [Math]::Min(2, $v.Count)]); $s.Speak($lines[$i]) }
$s.SetOutputToNull(); $s.Dispose()
# three real people after each other, twice: 16-bit mono 16 kHz, headers of 44 bytes
$m = New-Object IO.MemoryStream
foreach ($n in 1, 2, 3, 1, 2, 3) { $b = [IO.File]::ReadAllBytes("$d\human$n.wav"); $m.Write($b, 44, $b.Length - 44); $m.Write((New-Object byte[] 16000), 0, 16000) }
$b = $m.ToArray(); $w = New-Object IO.BinaryWriter ([IO.File]::Create("$d\three-people.wav"))
$w.Write([Text.Encoding]::ASCII.GetBytes('RIFF')); $w.Write([int](36 + $b.Length)); $w.Write([Text.Encoding]::ASCII.GetBytes('WAVEfmt ')); $w.Write(16); $w.Write([int16]1); $w.Write([int16]1); $w.Write(16000); $w.Write(32000); $w.Write([int16]2); $w.Write([int16]16); $w.Write([Text.Encoding]::ASCII.GetBytes('data')); $w.Write($b.Length); $w.Write($b); $w.Close()
$speech = Join-Path $env:LOCALAPPDATA 'Pallas\speech'
Remove-Item "$d\words.json" -ErrorAction SilentlyContinue
Start-Process $exe -ArgumentList "-selftest `"$d`" -speech `"$speech`" -people 0" -Wait; Move-Item -Force "$d\selftest.txt" "$PSScriptRoot\plain.txt"
[IO.File]::WriteAllText("$d\words.json", '[{"word":"Pallas","heard":["palace"]},{"word":"Enceladus","heard":[]},{"word":"Saturna","heard":["Satana"]},{"word":"Idrisova","heard":[]}]')
Start-Process $exe -ArgumentList "-selftest `"$d`" -speech `"$speech`" -people 0" -Wait; Move-Item -Force "$d\selftest.txt" "$PSScriptRoot\with-words.txt"
Get-Content "$PSScriptRoot\plain.txt", "$PSScriptRoot\with-words.txt"
