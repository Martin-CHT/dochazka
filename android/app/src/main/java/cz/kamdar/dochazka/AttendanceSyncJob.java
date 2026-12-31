package cz.kamdar.dochazka;

import android.app.job.*;
import android.content.ComponentName;
import android.content.Context;
import android.os.Handler;
import android.os.Looper;
import android.webkit.JavascriptInterface;
import android.webkit.WebView;
import org.json.JSONObject;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/** Network-constrained sync. Never launches an Activity, never exposes export or navigation. */
public final class AttendanceSyncJob extends JobService {
    private static final int PERIODIC = 2401, CHANGE = 2402;
    private static AttendanceSyncJob current;
    private final Handler ui = new Handler(Looper.getMainLooper());
    private ExecutorService worker;
    private WebView page;
    private JobParameters params;
    private boolean started;

    static void schedule(Context context, boolean auto, boolean changed) {
        try {
            JobScheduler scheduler = context.getSystemService(JobScheduler.class);
            if (!auto) {
                if (scheduler.getPendingJob(PERIODIC) != null) scheduler.cancel(PERIODIC);
                if (scheduler.getPendingJob(CHANGE) != null) scheduler.cancel(CHANGE);
                return;
            }
            ComponentName name = new ComponentName(context, AttendanceSyncJob.class);
            if (scheduler.getPendingJob(PERIODIC) == null)
                scheduler.schedule(new JobInfo.Builder(PERIODIC, name).setPersisted(true)
                    .setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY).setPeriodic(30*60*1000L).build());
            if (changed && scheduler.getPendingJob(CHANGE) == null)
                scheduler.schedule(new JobInfo.Builder(CHANGE, name).setPersisted(true)
                    .setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY).setMinimumLatency(3000)
                    .setBackoffCriteria(30000, JobInfo.BACKOFF_POLICY_EXPONENTIAL).build());
        } catch (RuntimeException e) {
            android.util.Log.w("AttendanceSync", "Plánování synchronizace selhalo.", e);
        }
    }

    static void yieldToUser() {
        if (current != null) current.finish(true);
    }

    @Override public boolean onStartJob(JobParameters p) {
        if (WidgetPunch.syncLive()) return false;
        if (current != null || WidgetPunch.writing()) {
            ui.post(() -> jobFinished(p, true));
            return true;
        }
        params = p;
        current = this;
        started = false;
        worker = Executors.newSingleThreadExecutor();
        ui.postDelayed(() -> { if (params == p) finish(true); }, 170000);
        try {
            page = new WebView(getApplicationContext());
            String url = MainActivity.ORIGIN + "widget.html";
            MainActivity.configurePage(page, getApplicationContext(), url, () -> {
                if (!started && current == this && params == p) {
                    started = true;
                    page.evaluateJavascript("void androidSync()", null);
                }
            });
            page.addJavascriptInterface(new SyncBridge(p), "DochazkaNative");
            page.loadUrl(url);
        } catch (RuntimeException e) {
            ui.post(() -> { if(params==p)finish(true); });
        }
        return true;
    }

    private final class SyncBridge {
        final JobParameters job;
        SyncBridge(JobParameters value) { job = value; }
        @JavascriptInterface public void request(String id, String method, String payload) {
            if (!"sync".equals(method)) return;
            ui.post(() -> {
                if (params != job) return;
                worker.execute(() -> {
                    String result;
                    try { result = JSONObject.quote(MainActivity.sync(payload)) + ",null"; }
                    catch (Exception e) { result = "null," + JSONObject.quote("Přenos se nezdařil."); }
                    String js = "window.dochazkaNativeResult("+JSONObject.quote(id)+","+result+")";
                    ui.post(() -> { if (params == job) page.evaluateJavascript(js, null); });
                });
            });
        }
        @JavascriptInterface public void done(boolean ok, String snapshot) {
            ui.post(() -> {
                if (params != job) return;
                try {
                    if (!"null".equals(snapshot)) AttendanceWidget.publish(AttendanceSyncJob.this, new JSONObject(snapshot));
                } catch (Exception e) { android.util.Log.w("AttendanceSync","Obnova widgetu selhala.",e); }
                finally { finish(!ok); }
            });
        }
    }

    private void finish(boolean retry) {
        if (params == null) return;
        JobParameters p = params;
        release();
        jobFinished(p,retry);
    }

    private void release() {
        params = null;
        current = null;
        if (worker != null) worker.shutdownNow();
        if (page != null) {
            page.removeJavascriptInterface("DochazkaNative");
            page.destroy();
            page = null;
        }
    }
    @Override public boolean onStopJob(JobParameters p) {
        if (params == p) release();
        return true;
    }
}
