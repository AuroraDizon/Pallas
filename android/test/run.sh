#!/bin/bash
# Tries the app on an ordinary Linux computer, with a recorded voice. After build.sh, with the same names set, and:
#   NATIVE  folder with libsherpa-onnx-jni.so for Linux (sherpa-onnx-v1.13.8-linux-x64-jni/lib)
#   VOICE   16 kHz, one channel, 16 bits, nothing in front: test_wavs/0.wav of the speech files
set -e; cd "$(dirname "$0")/.."; T=obj/test; rm -rf $T; mkdir -p $T/com/android/tools
[ -f obj/d2j.cp ] || mvn -q -B -f test/dex2jar.xml dependency:build-classpath -Dmdep.outputFile="$PWD/obj/d2j.cp"
# The program as it is in the finished app, not as it was before packing: that hid a fault in 0.1.0.
rm -rf obj/app obj/app.jar; mkdir obj/app; unzip -q -j out/Pallas.apk classes.dex -d obj/app
java -cp "$(cat obj/d2j.cp)" com.googlecode.dex2jar.tools.Dex2jarCmd --force -o obj/app.jar obj/app/classes.dex
[ -f obj/test.cp ] || mvn -q -B -f test/pom.xml dependency:build-classpath -Dmdep.outputFile="$PWD/obj/test.cp"
CP="obj/app.jar:$(cat obj/test.cp)"
aapt2 link -I "${LINK_JAR:-$PLATFORM_JAR}" --manifest AndroidManifest.xml -A out/assets -o $T/res.apk obj/res.zip
printf 'android_resource_apk=%s\nandroid_merged_manifest=%s\nandroid_custom_package=app.solless.pallas\n' "$PWD/$T/res.apk" "$PWD/AndroidManifest.xml" > $T/com/android/tools/test_config.properties
javac -nowarn -encoding UTF-8 -d $T -cp "$CP:$PLATFORM_JAR" $(find test/stubs test/src -name '*.java')
java -Xmx3g -XX:+UnlockDiagnosticVMOptions -XX:-BytecodeVerificationRemote -Djava.library.path="$NATIVE" -Dsdk="${SDK:-35}" -Dspeech="$SPEECH" -Dvoice="$VOICE" $ROBO -cp "$T:$CP:$PLATFORM_JAR" org.junit.runner.JUnitCore app.solless.pallas.PallasTest
