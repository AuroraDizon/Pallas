package app.solless.pallas;

import android.Manifest;
import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.*;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.net.Uri;
import android.os.*;
import android.provider.Settings;
import android.view.*;
import android.webkit.*;
import android.widget.FrameLayout;
import java.io.*;
import java.nio.charset.StandardCharsets;
import org.json.JSONObject;

/** The window. The screens are in web/, and the listening is in Listener. */
public class Main extends Activity implements Listener.Page {
    private FrameLayout frame;
    WebView web;
    Listener listener;
    Talks talks;
    private SharedPreferences prefs;
    private boolean wanted, seen, asked;
    private long lastLoud;

    @SuppressLint({"SetJavaScriptEnabled", "AddJavascriptInterface"})
    @Override protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        prefs = getSharedPreferences("pallas", MODE_PRIVATE);
        talks = new Talks(new File(getFilesDir(), "talks"));
        listener = new Listener(getApplicationContext(), this);
        frame = new FrameLayout(this);
        web = new WebView(this);
        web.setBackgroundColor(Color.TRANSPARENT);
        web.setOverScrollMode(View.OVER_SCROLL_NEVER);
        web.getSettings().setJavaScriptEnabled(true);
        web.getSettings().setTextZoom(100); // Pallas has a letter size of its own
        web.addJavascriptInterface(new Phone(), "Phone");
        frame.addView(web, new FrameLayout.LayoutParams(-1, -1));
        frame.setOnApplyWindowInsetsListener((v, in) -> {
            v.setPadding(in.getSystemWindowInsetLeft(), in.getSystemWindowInsetTop(), in.getSystemWindowInsetRight(), in.getSystemWindowInsetBottom());
            return in.consumeSystemWindowInsets();
        });
        frame.setSystemUiVisibility(View.SYSTEM_UI_FLAG_LAYOUT_STABLE | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION);
        setContentView(frame);
        web.loadDataWithBaseURL("https://pallas.invalid/", asset("index.html"), "text/html", "utf-8", null);
    }

    private String asset(String name) {
        try (InputStream in = getAssets().open(name)) {
            ByteArrayOutputStream o = new ByteArrayOutputStream();
            byte[] b = new byte[1 << 16];
            for (int n; (n = in.read(b)) > 0; ) o.write(b, 0, n);
            return new String(o.toByteArray(), StandardCharsets.UTF_8);
        } catch (IOException e) {
            return "";
        }
    }

    /** The words are to be read, so listening goes on only while Pallas can be seen. */
    @Override protected void onStart() {
        super.onStart();
        seen = true;
        if (wanted) listen();
    }

    @Override protected void onStop() {
        super.onStop();
        seen = false;
        listener.stop();
    }

    @Override protected void onDestroy() {
        listener.close();
        web.destroy();
        super.onDestroy();
    }

    @Override public void onBackPressed() {
        web.evaluateJavascript("back()", r -> {
            if (!"true".equals(r)) moveTaskToBack(true);
        });
    }

    private void listen() {
        wanted = true;
        if (checkSelfPermission(Manifest.permission.RECORD_AUDIO) != PackageManager.PERMISSION_GRANTED) {
            if (!asked) requestPermissions(new String[]{Manifest.permission.RECORD_AUDIO}, 1);
            asked = true;
            return;
        }
        if (seen) listener.start();
    }

    @Override public void onRequestPermissionsResult(int code, String[] what, int[] given) {
        asked = false;
        if (given.length > 0 && given[0] == PackageManager.PERMISSION_GRANTED) {
            listen();
        } else {
            wanted = false;
            // After two refusals Android doesn't ask again: only its settings help then.
            state(shouldShowRequestPermissionRationale(Manifest.permission.RECORD_AUDIO) ? "refused" : "blocked");
        }
    }

    private void tell(String what, String with) {
        runOnUiThread(() -> {
            if (!isDestroyed()) web.evaluateJavascript(what + "(" + with + ")", null);
        });
    }

    @Override public void live(String text) { tell("live", JSONObject.quote(text)); }
    @Override public void line(String text) { tell("line", JSONObject.quote(text)); }

    @Override public void state(String s) {
        runOnUiThread(() -> {
            if (s.equals("listening") || s.equals("waking")) getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
            else getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        });
        tell("state", JSONObject.quote(s));
    }

    @Override public void loud(float v) {
        long now = SystemClock.uptimeMillis();
        if (now - lastLoud < 90) return;
        lastLoud = now;
        tell("loud", Float.toString(v));
    }

    /** What the screens can ask for. */
    private final class Phone {
        @JavascriptInterface public void listen(boolean on) {
            runOnUiThread(() -> {
                if (on) {
                    Main.this.listen();
                } else {
                    wanted = false;
                    listener.stop();
                }
            });
        }

        @JavascriptInterface public String get(String k) { return prefs.getString(k, ""); }
        @JavascriptInterface public void set(String k, String v) { prefs.edit().putString(k, v).apply(); }
        @JavascriptInterface public String talks() { return talks.list(); }
        @JavascriptInterface public String talk(String id) { return talks.read(id); }
        @JavascriptInterface public void forget(String id) { talks.remove(id); }

        @JavascriptInterface public boolean keep(String id, String text) {
            try {
                talks.keep(id, text);
                return true;
            } catch (IOException e) {
                return false;
            }
        }

        @JavascriptInterface public void share(String text) {
            runOnUiThread(() -> startActivity(Intent.createChooser(new Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT, text), null)));
        }

        @JavascriptInterface public void copy(String text) {
            runOnUiThread(() -> ((ClipboardManager) getSystemService(CLIPBOARD_SERVICE)).setPrimaryClip(ClipData.newPlainText("Pallas", text)));
        }

        @JavascriptInterface public void permission() {
            runOnUiThread(() -> startActivity(new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", getPackageName(), null))));
        }

        @JavascriptInterface public String licenses() { return asset("licenses.txt"); }

        @JavascriptInterface public void color(String night, boolean day) {
            int c = Color.parseColor(night);
            runOnUiThread(() -> {
                frame.setBackgroundColor(c);
                int v = frame.getSystemUiVisibility(), light = View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR | View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR;
                frame.setSystemUiVisibility(day ? v | light : v & ~light);
            });
        }
    }
}
