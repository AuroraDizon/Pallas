package app.solless.pallas;

import java.io.*;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.util.Arrays;

/** What was said earlier: one text file for each time, named by when it began. */
final class Talks {
    private final File folder;

    Talks(File folder) {
        this.folder = folder;
        folder.mkdirs();
    }

    private File at(String id) {
        if (!id.matches("[0-9]{1,16}")) throw new IllegalArgumentException(id);
        return new File(folder, id + ".txt");
    }

    synchronized void keep(String id, String text) throws IOException {
        File f = at(id), part = new File(folder, id + ".part");
        Files.write(part.toPath(), text.getBytes(StandardCharsets.UTF_8));
        if (!part.renameTo(f)) throw new IOException("couldn't keep the words");
    }

    synchronized String read(String id) {
        try {
            return new String(Files.readAllBytes(at(id).toPath()), StandardCharsets.UTF_8);
        } catch (IOException e) {
            return "";
        }
    }

    synchronized void remove(String id) {
        at(id).delete();
    }

    /** The names, newest first, with commas between. */
    synchronized String list() {
        String[] n = folder.list((d, x) -> x.endsWith(".txt"));
        if (n == null) return "";
        for (int i = 0; i < n.length; i++) n[i] = n[i].replace(".txt", "");
        Arrays.sort(n, (a, b) -> Long.compare(Long.parseLong(b), Long.parseLong(a)));
        return String.join(",", n);
    }
}
