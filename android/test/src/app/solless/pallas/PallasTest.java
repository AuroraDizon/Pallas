package app.solless.pallas;

import static org.junit.Assert.*;
import static org.robolectric.Shadows.shadowOf;

import android.Manifest;
import android.media.AudioRecord;
import android.os.Looper;
import android.view.WindowManager;
import android.webkit.*;
import java.nio.*;
import java.nio.file.*;
import java.time.Duration;
import java.util.*;
import java.util.concurrent.atomic.AtomicInteger;
import org.junit.*;
import org.junit.runner.RunWith;
import org.robolectric.*;
import org.robolectric.android.controller.ActivityController;
import org.robolectric.annotation.*;
import org.robolectric.shadows.*;

@RunWith(RobolectricTestRunner.class)
@Config(sdk = 35, shadows = PallasTest.Page.class)
public class PallasTest {
    static final List<String> told = Collections.synchronizedList(new ArrayList<>());
    static Object phone;
    static final AtomicInteger open = new AtomicInteger();

    /** Remembers what the screens are told. */
    @Implements(WebView.class) public static class Page extends ShadowWebView {
        @Implementation protected void evaluateJavascript(String s, ValueCallback<String> r) { if (!s.startsWith("loud")) told.add(s); }
        @Implementation protected void addJavascriptInterface(Object o, String n) { phone = o; }
    }

    static class Voice implements ShadowAudioRecord.AudioRecordSource {
        final ShortBuffer s;
        Voice(byte[] b) { s = ByteBuffer.wrap(b).order(ByteOrder.LITTLE_ENDIAN).asShortBuffer(); open.incrementAndGet(); }
        @Override public int readInShortArray(short[] a, int at, int n, boolean block) {
            try { Thread.sleep(5); } catch (InterruptedException e) { return 0; } // twenty times as fast as speech
            for (int i = 0; i < n; i++) a[at + i] = s.hasRemaining() ? s.get() : 0;
            return n;
        }
    }

    ActivityController<Main> c; Main m;

    @Before public void up() throws Exception {
        told.clear(); open.set(0);
        byte[] b = Files.readAllBytes(Paths.get(System.getProperty("voice")));
        Map<AudioRecord, Voice> mics = Collections.synchronizedMap(new IdentityHashMap<>()); ShadowAudioRecord.setSourceProvider(r -> mics.computeIfAbsent(r, x -> new Voice(b)));
        c = Robolectric.buildActivity(Main.class).create().start().resume().visible(); m = c.get();
        m.listener.inside = false; m.listener.speech = System.getProperty("speech");
    }
    @After public void down() throws Exception { m.listener.close(); Thread.sleep(1500); }
    void allow() { shadowOf(RuntimeEnvironment.getApplication()).grantPermissions(Manifest.permission.RECORD_AUDIO); }
    void call(String n, Object... a) throws Exception { boolean done = false; for (java.lang.reflect.Method x : phone.getClass().getDeclaredMethods()) if (x.getName().equals(n) && x.isAnnotationPresent(JavascriptInterface.class)) { done = true; x.setAccessible(true); x.invoke(phone, a); } assertTrue("the screens can't reach " + n, done); shadowOf(Looper.getMainLooper()).idle(); }
    boolean until(String part, int s) throws Exception { for (int i = 0; i < s * 20; i++) { shadowOf(Looper.getMainLooper()).idleFor(Duration.ofMillis(20)); synchronized (told) { for (String t : told) if (t.contains(part)) return true; } Thread.sleep(50); } System.out.println(told); return false; }
    boolean awake() { return (m.getWindow().getAttributes().flags & WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON) != 0; }

    @Test public void hearsShowsAndStops() throws Exception {
        allow(); assertTrue(shadowOf(m.web).getLastLoadDataWithBaseURL().data.contains("Put the phone where"));
        call("listen", true); assertTrue(until("state(\"listening\")", 20)); assertTrue("screen stays on", awake());
        assertTrue(until("live(", 20)); assertTrue(until("line(\"Ask not what your country can do for you. Ask what you can do for your country", 20));
        call("listen", false); assertTrue(until("state(\"stopped\")", 20)); assertFalse(awake());
    }
    @Test public void restsWhileHidden() throws Exception {
        allow(); call("listen", true); assertTrue(until("line(", 20)); c.pause().stop(); assertTrue(until("state(\"stopped\")", 20)); told.clear();
        c.start().resume(); assertTrue(until("live(", 20)); assertEquals(2, open.get());
        for (int i = 0; i < 5; i++) { call("listen", false); call("listen", true); } told.clear(); assertTrue("quick taps", until("state(\"listening\")", 20)); assertTrue(until("line(", 20));
        
    }
    @Test public void asksForTheMicrophone() throws Exception {
        call("listen", true); assertEquals(Manifest.permission.RECORD_AUDIO, shadowOf(m).getLastRequestedPermission().requestedPermissions[0]); assertEquals(0, open.get());
        m.onRequestPermissionsResult(1, new String[]{Manifest.permission.RECORD_AUDIO}, new int[]{-1}); assertTrue(until("state(\"blocked\")", 5));
        allow(); call("listen", true); assertTrue(until("live(", 20));
    }
    @Test public void aBrokenMicrophoneSaysSo() throws Exception {
        allow(); ShadowAudioRecord.setSourceProvider(r -> { throw new IllegalStateException("no microphone"); }); call("listen", true); assertTrue(until("Pallas can't hear", 20)); assertFalse(awake());
    }
    @Test public void theCheckHearsTheRecordedVoice() throws Exception {
        call("check"); assertTrue(until("line(\"Ask not what your country", 20)); assertTrue(until("state(\"checked\")", 20)); assertEquals("without the microphone", 0, open.get());
        allow(); call("listen", true); assertTrue(until("state(\"listening\")", 20)); assertTrue(until("live(", 20)); assertTrue(m.listener.log.toString(), m.listener.log.toString().contains("engine awake"));
    }
    @Test public void onlySilenceIsTold() throws Exception {
        allow(); ShadowAudioRecord.setSourceProvider(r -> new Voice(new byte[0])); call("listen", true); assertTrue(until("hint(\"silence\")", 20));
    }
    @Test public void theScreensFindEverythingTheyAskFor() throws Exception {
        Set<String> have = new HashSet<>(); for (java.lang.reflect.Method x : phone.getClass().getMethods()) if (x.isAnnotationPresent(JavascriptInterface.class)) have.add(x.getName());
        java.util.regex.Matcher w = java.util.regex.Pattern.compile("Phone\\.([a-z]+)\\(").matcher(shadowOf(m.web).getLastLoadDataWithBaseURL().data); int n = 0;
        while (w.find()) { n++; assertTrue(w.group(1), have.contains(w.group(1))); } assertTrue(n > 15);
    }
    @Test public void keepsTalks() throws Exception {
        assertTrue(m.talks.list().isEmpty()); m.talks.keep("5", "one"); m.talks.keep("40", "two"); m.talks.keep("40", "two\nthree \u00e9"); assertEquals("40,5", m.talks.list()); assertEquals("two\nthree \u00e9", m.talks.read("40"));
        m.talks.remove("40"); assertEquals("5", m.talks.list()); try { m.talks.read("../x"); fail(); } catch (IllegalArgumentException e) { }
    }
}
