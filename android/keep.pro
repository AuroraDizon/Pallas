-keep class app.solless.pallas.Main { *; }
-keepclassmembers class * { @android.webkit.JavascriptInterface <methods>; }
# The engine finds these by name.
-keep class com.k2fsa.sherpa.onnx.** { *; }
-dontobfuscate
-dontwarn **
