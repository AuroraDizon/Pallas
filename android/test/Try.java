package app.solless.pallas;

import java.io.*;
import java.nio.*;
import java.nio.file.*;

/** java Try MODEL THREADS SOUND.raw...: 16 kHz, one channel, 16 bits. Prints the lines, the speed and the delays. */
public class Try {
    public static void main(String[] a) throws Exception {
        for (int n = 2; n < a.length; n++) {
            ShortBuffer s = ByteBuffer.wrap(Files.readAllBytes(Paths.get(a[n]))).order(ByteOrder.LITTLE_ENDIAN).asShortBuffer();
            StringBuilder out = new StringBuilder();
            int[] at = {0}, changes = {0};
            Ears e = new Ears(null, a[0], Integer.parseInt(a[1]), new Ears.Page() {
                public void live(String t) { changes[0]++; if (System.getenv("LIVE") != null) System.out.println("   " + at[0] / 10f + "s " + t); }
                public void line(String t) { out.append(String.format("  [%.1fs] %s%n", at[0] / 10f, t)); }
            });
            Gain g = System.getenv("NOGAIN") == null ? new Gain() : null;
            long t0 = System.nanoTime(), most = 0;
            int len = s.remaining();
            for (; s.remaining() >= Ears.BLOCK; at[0]++) {
                float[] b = new float[Ears.BLOCK];
                for (int i = 0; i < b.length; i++) b[i] = s.get() / 32768f;
                if (g != null) g.apply(b);
                long t = System.nanoTime();
                e.hear(b);
                most = Math.max(most, System.nanoTime() - t);
            }
            e.finish();
            System.out.printf("%s: %.1fs of sound, %.2f of real time, longest step %d ms, %d changes%n%s", new File(a[n]).getName(), len / 16000f, (System.nanoTime() - t0) / 1e9 / (len / 16000f), most / 1000000, changes[0], out);
            e.close();
        }
    }
}
