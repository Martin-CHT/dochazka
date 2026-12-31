package cz.kamdar.dochazka;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.os.Handler;
import android.os.Looper;
import android.os.SystemClock;
import android.webkit.WebView;
import android.widget.Toast;
import java.lang.ref.WeakReference;
import org.json.JSONObject;

/** Runs only on the main looper. One writer, including during cold app startup. */
final class WidgetPunch {
    private static WeakReference<WebView> screen = new WeakReference<>(null);
    private static WidgetPunch running;
    private static long nextTap;
    private final Handler handler = new Handler(Looper.getMainLooper());
    private final Context context;
    private final BroadcastReceiver.PendingResult pending;
    private final String script;
    private WebView background;
    private boolean sent;

    static boolean writing() { return running != null; }
    static boolean syncLive() {
        WebView live = screen.get();
        if (live == null || running != null) return false;
        live.evaluateJavascript("if(typeof autoSync==='function')autoSync()",null);
        return true;
    }

    static void attach(WebView page) {
        AttendanceSyncJob.yieldToUser();
        screen = new WeakReference<>(page);
        // If a tap is already being written, read storage only after it finishes.
        if (running == null) page.loadUrl(MainActivity.ORIGIN + "index.html");
        else running.waiting = page;
    }

    private WebView waiting;

    static void detach(WebView page) {
        if (screen.get() == page) screen.clear();
        if (running != null && running.waiting == page) running.waiting = null;
    }

    private WidgetPunch(Context c, String action, String undoId, BroadcastReceiver.PendingResult result) {
        context = c.getApplicationContext();
        pending = result;
        script = "androidWidgetPunch(" + JSONObject.quote(action) + "," + System.currentTimeMillis() + "," + JSONObject.quote(undoId) + ")";
    }

    static void start(Context c, String action, String undoId, BroadcastReceiver.PendingResult pending) {
        if (running != null || SystemClock.elapsedRealtime() < nextTap) {
            pending.finish();
            return;
        }
        AttendanceSyncJob.yieldToUser();
        WidgetPunch job = new WidgetPunch(c, action, undoId, pending);
        running = job;
        job.handler.postDelayed(() -> job.finish(null), 8000);
        try {
            WebView live = screen.get();
            if (live != null) {
                job.execute(live);
            } else {
                // No Activity, JS bridge, network, sync jobs or UI timers on cold start.
                job.background = new WebView(job.context);
                String url = MainActivity.ORIGIN + "widget.html";
                MainActivity.configurePage(job.background, job.context, url, () -> job.execute(job.background));
                job.background.loadUrl(url);
            }
        } catch (RuntimeException e) {
            job.finish(null);
        }
    }

    private void execute(WebView page) {
        if (running != this || sent) return;
        sent = true;
        try {
            page.evaluateJavascript(script, this::finish);
        } catch (RuntimeException e) {
            finish(null);
        }
    }

    private void finish(String json) {
        if (running != this) return;
        handler.removeCallbacksAndMessages(null);
        String message = "Zápis nelze potvrdit. Zkontroluj Docházku.";
        try {
            JSONObject result = new JSONObject(json);
            if (result.optBoolean("ok")) nextTap = SystemClock.elapsedRealtime() + 1200;
            message = result.optString("message", message);
            JSONObject snapshot = result.optJSONObject("snapshot");
            if (snapshot != null) AttendanceWidget.publish(context, snapshot);
        } catch (Exception e) {
            android.util.Log.w("WidgetPunch", "Chybí potvrzení nebo aktualizace widgetu.", e);
        } finally {
            running = null;
            try {
                if (background != null) background.destroy();
                if (waiting != null) waiting.loadUrl(MainActivity.ORIGIN + "index.html");
                Toast.makeText(context, message, Toast.LENGTH_SHORT).show();
            } finally {
                pending.finish();
            }
        }
    }
}
