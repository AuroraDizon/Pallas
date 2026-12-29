package app.solless.pallas;

import android.content.Context;
import android.media.*;
import android.os.Process;
import java.util.concurrent.*;

/** The microphone and the speech engine, each on a thread of its own, so that a slow moment loses no sound. */
final class Listener {
    interface Page extends Ears.Page {
        /** "waking", "listening", "stopped", or what went wrong. */
        void state(String s);
        void loud(float v);
        /** Something worth telling, while listening goes on. */
        void hint(String s);
    }

    /** What happened lately, for the details that can be copied. */
    final StringBuffer log = new StringBuffer();

    void note(String s) {
        if (log.length() > 6000) log.delete(0, 2000);
        log.append(new java.text.SimpleDateFormat("HH:mm:ss ", java.util.Locale.US).format(new java.util.Date())).append(s).append('\n');
    }

    /** One time of listening. */
    private static final class Turn {
        final BlockingQueue<float[]> heard = new LinkedBlockingQueue<>();
        volatile boolean on = true;
        volatile String wrong;
        Thread writing;

        void fail(String why) {
            if (wrong == null) wrong = why;
            on = false;
        }
    }

    private static final int MOST_WAITING = 600; // a minute
    private final Context app;
    private final Page page;
    String speech = "speech"; // in the app; the tests have it in an ordinary folder
    boolean inside = true;
    private Ears ears; // only the writing thread uses it, and one of those waits for the one before
    private Turn turn;

    Listener(Context app, Page page) {
        this.app = app;
        this.page = page;
    }

    synchronized void start() {
        if (turn != null && turn.on) return;
        Turn t = new Turn();
        Thread before = turn == null ? null : turn.writing;
        turn = t;
        page.state("waking");
        t.writing = new Thread(() -> write(t, before), "words");
        t.writing.start();
        new Thread(() -> read(t), "microphone").start();
    }

    synchronized void stop() {
        if (turn != null) turn.on = false;
    }

    /** Gives the memory back. */
    synchronized void close() {
        stop();
        Thread last = turn == null ? null : turn.writing;
        new Thread(() -> {
            try {
                if (last != null) last.join();
            } catch (InterruptedException e) {
                return;
            }
            if (ears != null) ears.close();
            ears = null;
        }).start();
    }

    private synchronized boolean latest(Turn t) {
        return turn == t;
    }

    @SuppressWarnings("MissingPermission")
    private void read(Turn t) {
        Process.setThreadPriority(Process.THREAD_PRIORITY_URGENT_AUDIO);
        AudioRecord mic = null;
        try {
            int least = AudioRecord.getMinBufferSize(Ears.RATE, AudioFormat.CHANNEL_IN_MONO, AudioFormat.ENCODING_PCM_16BIT);
            // This source leaves the voices as they are: phone call cleaning would take people further away for noise.
            for (int from : new int[]{MediaRecorder.AudioSource.VOICE_RECOGNITION, MediaRecorder.AudioSource.MIC}) {
                try {
                    mic = new AudioRecord(from, Ears.RATE, AudioFormat.CHANNEL_IN_MONO, AudioFormat.ENCODING_PCM_16BIT, Math.max(least, Ears.RATE * 2));
                } catch (IllegalArgumentException e) {
                    continue;
                }
                if (mic.getState() == AudioRecord.STATE_INITIALIZED) break;
                mic.release();
                mic = null;
            }
            if (mic == null) throw new IllegalStateException("the microphone doesn't open");
            mic.startRecording();
            note("microphone open, source " + mic.getAudioSource() + ", state " + mic.getRecordingState());
            if (mic.getRecordingState() != AudioRecord.RECORDSTATE_RECORDING) throw new IllegalStateException("another app is using the microphone");
            Gain gain = new Gain();
            short[] s = new short[Ears.BLOCK];
            int blocks = 0;
            float most = 0, sound = 0;
            for (int n = 0; t.on; ) {
                int got = mic.read(s, n, s.length - n);
                if (got < 0) throw new IllegalStateException("the microphone stopped (" + got + ")");
                if ((n += got) < s.length) continue;
                n = 0;
                float[] a = new float[s.length];
                for (int i = 0; i < a.length; i++) {
                    a[i] = s[i] / 32768f;
                    sound = Math.max(sound, Math.abs(a[i]));
                }
                most = Math.max(most, sound);
                if (++blocks % 50 == 0) {
                    if (blocks == 50 || blocks % 600 == 0) note("loudest so far " + most + ", waiting " + t.heard.size());
                    // Nothing but zeros is not a quiet room: something keeps the sound from us.
                    page.hint(sound == 0 ? "silence" : t.heard.size() > 50 ? "slow" : "");
                    sound = 0;
                }
                page.loud(gain.apply(a));
                if (t.heard.size() < MOST_WAITING) t.heard.add(a);
            }
        } catch (RuntimeException e) {
            note("microphone: " + e);
            t.fail("Pallas can't hear: " + e.getMessage());
        } finally {
            if (mic != null) mic.release();
        }
    }

    private void write(Turn t, Thread before) {
        try {
            if (before != null) before.join();
            wake();
            if (t.on && latest(t)) page.state("listening");
            while (t.on || !t.heard.isEmpty()) {
                float[] a = t.heard.poll(100, TimeUnit.MILLISECONDS);
                if (a != null) ears.hear(a);
            }
            ears.finish();
        } catch (Throwable e) {
            note("engine: " + e);
            t.fail("The speech engine stopped: " + e);
        }
        if (latest(t)) page.state(t.wrong == null ? "stopped" : t.wrong);
    }

    private void wake() {
        if (ears != null) return;
        long from = System.nanoTime();
        note("waking the engine");
        ears = new Ears(inside ? app.getAssets() : null, speech, 2, page);
        note("engine awake after " + (System.nanoTime() - from) / 1000000 + " ms");
    }

    /** Lets the engine hear a recorded voice instead of the microphone. */
    synchronized void check(byte[] pcm) {
        stop();
        Turn t = new Turn();
        Thread before = turn == null ? null : turn.writing;
        turn = t;
        page.state("checking");
        t.writing = new Thread(() -> {
            try {
                if (before != null) before.join();
                wake();
                Gain gain = new Gain();
                long from = System.nanoTime();
                int n = pcm.length / 2 / Ears.BLOCK;
                for (int b = 0; b < n && t.on; b++) {
                    float[] a = new float[Ears.BLOCK];
                    for (int i = 0; i < a.length; i++) {
                        int at = 2 * (b * a.length + i);
                        a[i] = (short) (pcm[at] & 255 | pcm[at + 1] << 8) / 32768f;
                    }
                    page.loud(gain.apply(a));
                    ears.hear(a);
                }
                ears.finish();
                note("recorded voice: " + (System.nanoTime() - from) / 1000000 + " ms for " + n / 10f + " s");
            } catch (Throwable e) {
                note("engine: " + e);
                t.fail("The speech engine stopped: " + e);
            }
            t.on = false;
            if (latest(t)) page.state(t.wrong == null ? "checked" : t.wrong);
        }, "check");
        t.writing.start();
    }
}
