package app.solless.pallas;

/** Turns quiet speech up and takes the rumble out, so that people further from the phone are heard too. */
final class Gain {
    private static final float WANTED = .08f, MOST = 24f;
    private float speech = .02f, room = .002f, now = 1f, lastIn, lastOut;

    /** Changes the sound in place and returns how loud it came in, 0 to 1, for the ring on the screen. */
    float apply(float[] a) {
        double sum = 0;
        for (int i = 0; i < a.length; i++) { // below about 70 Hz: cars, fans, a hand on the table
            float x = a[i];
            lastOut = .973f * (lastOut + x - lastIn);
            lastIn = x;
            a[i] = lastOut;
            sum += lastOut * lastOut;
        }
        float loud = (float) Math.sqrt(sum / a.length);
        room = loud < room ? room + (loud - room) * .3f : room * 1.004f + 1e-7f;
        if (loud > room * 2.5f && loud > .0004f) speech += (loud - speech) * (loud > speech ? .35f : .04f);
        float to = Math.max(1f, Math.min(MOST, WANTED / Math.max(speech, 1e-5f))), from = now;
        to = Math.min(to, Math.max(1f, .02f / Math.max(room, 1e-5f))); // never lift the room's own noise to speech
        now = to < now ? to : now + (to - now) * .25f;
        for (int i = 0; i < a.length; i++) {
            float x = a[i] * (from + (now - from) * i / a.length), m = Math.abs(x);
            a[i] = m <= .7f ? x : Math.signum(x) * (.7f + .3f * (float) Math.tanh((m - .7f) / .3f));
        }
        return (float) Math.max(0, Math.min(1, (20 * Math.log10(loud + 1e-6) + 62) / 45));
    }
}
