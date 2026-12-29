#!/bin/bash
# Builds out/Pallas.apk. Needs Java, Python with Pillow, aapt2, zipalign, apksigner, and these, by name:
#   SPEECH        folder of sherpa-onnx-streaming-zipformer-en-kroko-2025-08-06 (sherpa-onnx, asr-models)
#   AAR           sherpa-onnx-1.13.8.aar, KOTLIN kotlin-stdlib-1.9.24.jar, R8 r8.jar
#   PLATFORM_JAR  a new android.jar, LINK_JAR an older one if aapt2 can't read that
#   KEYS          folder with key.jks and key.pass
set -e; cd "$(dirname "$0")"; : "${SPEECH:?}" "${AAR:?}" "${KOTLIN:?}" "${R8:?}" "${PLATFORM_JAR:?}" "${KEYS:?}"
rm -rf gen obj/aar obj/cls obj/res.zip out; mkdir -p gen obj/aar obj/cls out/assets/speech
unzip -q "$AAR" -d obj/aar; python3 pack.py; python3 licenses.py; cp try.raw out/assets/; cp "$SPEECH"/{encoder,decoder,joiner}.onnx "$SPEECH"/tokens.txt out/assets/speech/
aapt2 compile --dir res -o obj/res.zip
aapt2 link -I "${LINK_JAR:-$PLATFORM_JAR}" --manifest AndroidManifest.xml --java gen -A out/assets -o out/unsigned.apk obj/res.zip
javac -nowarn -encoding UTF-8 --release 11 -classpath "$PLATFORM_JAR:obj/aar/classes.jar:$KOTLIN" -d obj/cls gen/app/solless/pallas/R.java src/app/solless/pallas/*.java
java -cp "$R8" com.android.tools.r8.D8 --release --min-api 26 --lib "$PLATFORM_JAR" --lib "$(dirname "$(dirname "$(readlink -f "$(command -v javac)")")")" --output out $(find obj/cls -name '*.class') obj/aar/classes.jar "$KOTLIN"
mkdir -p out/lib/arm64-v8a out/lib/armeabi-v7a
for a in arm64-v8a armeabi-v7a; do cp obj/aar/jni/$a/{libonnxruntime,libsherpa-onnx-jni}.so out/lib/$a/; done
# Nothing may be shrunk away: without these marks the screens can't reach the phone (0.1.0).
grep -q 'Landroid/webkit/JavascriptInterface;' out/classes.dex
(cd out && zip -q -r -X unsigned.apk classes.dex lib)
zipalign -f 4 out/unsigned.apk out/aligned.apk
apksigner sign --ks "$KEYS/key.jks" --ks-pass "file:$KEYS/key.pass" --out out/Pallas.apk out/aligned.apk
apksigner verify --print-certs out/Pallas.apk | head -2; rm -rf out/unsigned.apk out/aligned.apk out/lib out/classes.dex; ls -la out
