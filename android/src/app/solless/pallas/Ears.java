package app.solless.pallas;

import android.content.res.AssetManager;
import com.k2fsa.sherpa.onnx.*;

/** Writes down what is being said. The tests run it on an ordinary computer too, without assets. */
final class Ears {
    static final int RATE = 16000, BLOCK = 1600;

    interface Page {
        /** The line being said now, as heard so far. */
        void live(String text);
        /** That line is finished. */
        void line(String text);
    }

    private final OnlineRecognizer words;
    private final OnlineStream stream;
    private final Page page;
    private String shown = "";

    /** folder holds the speech files, inside the app when assets is given. */
    Ears(AssetManager assets, String folder, int threads, Page page) {
        this.page = page;
        OnlineRecognizerConfig c = new OnlineRecognizerConfig();
        c.getModelConfig().getTransducer().setEncoder(folder + "/encoder.onnx");
        c.getModelConfig().getTransducer().setDecoder(folder + "/decoder.onnx");
        c.getModelConfig().getTransducer().setJoiner(folder + "/joiner.onnx");
        c.getModelConfig().setTokens(folder + "/tokens.txt");
        c.getModelConfig().setNumThreads(threads);
        // A new line at a pause, sooner when the line has become long.
        c.setEnableEndpoint(true);
        c.setEndpointConfig(new EndpointConfig(new EndpointRule(false, 3f, 0), new EndpointRule(true, .9f, 0), new EndpointRule(true, .35f, 12)));
        words = new OnlineRecognizer(assets, c);
        stream = words.createStream("");
    }

    /** One block of sound, already through Gain. */
    void hear(float[] a) {
        stream.acceptWaveform(a, RATE);
        write();
        if (words.isEndpoint(stream)) next();
    }

    private void write() {
        while (words.isReady(stream)) words.decode(stream);
        String t = words.getResult(stream).getText().trim();
        if (!t.equals(shown)) page.live(shown = t);
    }

    private void next() {
        words.reset(stream);
        if (!shown.isEmpty()) page.line(shown);
        shown = "";
    }

    /** Listening stops: the last word needs a little silence after it. */
    void finish() {
        stream.acceptWaveform(new float[RATE], RATE);
        write();
        next();
    }

    void close() {
        stream.release();
        words.release();
    }
}
