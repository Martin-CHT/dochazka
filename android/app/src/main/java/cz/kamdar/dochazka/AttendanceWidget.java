package cz.kamdar.dochazka;
import android.app.PendingIntent;
import android.appwidget.AppWidgetManager;
import android.appwidget.AppWidgetProvider;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.widget.RemoteViews;
import org.json.JSONObject;
import android.os.Bundle;
import android.util.SizeF;
import android.view.View;
import java.time.LocalDateTime;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Locale;
public class AttendanceWidget extends AppWidgetProvider {
    protected int layout(){return R.layout.widget_small;}
    static String hm(int n){n=Math.abs(n);return String.format(Locale.ROOT,"%02d:%02d",n/60,n%60);}
    static String sign(int n){return (n<0?"−":n>0?"+":"")+hm(n);}
    static int work(JSONObject j,int raw){int meal=j.isNull("customLunch")?j.optInt("lunch",30):j.optInt("customLunch");int deduction=(!j.isNull("customLunch")||raw>j.optInt("threshold",360))?Math.min(raw,Math.max(0,meal-j.optInt("inGap"))):0;int w=Math.max(0,raw-deduction-j.optInt("extraBreak")),step=j.optInt("round");return step==5||step==10||step==15?(int)Math.round((double)w/step)*step:w;}
    static int credit(JSONObject j,int work){if(!j.isNull("explicitCredit"))return j.optInt("explicitCredit");String status=j.optString("status");return java.util.Arrays.asList("vacation","sick","comp","doctor","trip","training","home").contains(status)?Math.max(0,j.optInt("fund")-work):0;}
    static String finish(JSONObject j, int raw, int n, int goal) {
        int start = Math.max(n, j.optInt("openStart"));
        for (int t = n; t <= 1440; t++) {
            int w = work(j, raw + Math.max(0, t - start));
            if (w + credit(j, w) >= goal) return hm(t);
        }
        return "Další den";
    }
    private static final String ARRIVE = "cz.kamdar.dochazka.ARRIVAL";
    private static final String LEAVE = "cz.kamdar.dochazka.DEPARTURE";
    private static final int FLAGS = PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE;

    @Override public void onReceive(Context c, Intent i) {
        String action = i.getAction();
        String command = ARRIVE.equals(action) ? "arrival" : LEAVE.equals(action) ? "departure"
                : "pause".equals(action) || "resume".equals(action) || "undo".equals(action) ? action : null;
        if (command == null) super.onReceive(c, i);
        else WidgetPunch.start(c, command, i.getDataString() == null ? "" : i.getDataString(), goAsync());
    }

    static void publish(Context c, JSONObject state) {
        AttendanceSyncJob.schedule(c,state.optBoolean("auto"),state.optInt("unsent")>0);
        String data = state.optBoolean("locked") ? "{\"locked\":true}" : state.toString();
        c.getSharedPreferences("dochazka-widget", 0).edit().putString("snapshot", data).apply();
        refreshAll(c);
    }

    private static void option(RemoteViews v,Context c,int id,int view,String command,String data,boolean enabled) {
        v.setViewVisibility(view,enabled?View.VISIBLE:View.GONE);
        if (!enabled) return;
        Intent intent = new Intent(c,AttendanceWidget.class).setAction(command);
        if (!data.isEmpty()) intent.setData(android.net.Uri.parse(data));
        v.setOnClickPendingIntent(view,PendingIntent.getBroadcast(c,id,intent,FLAGS));
    }

    @Override public void onUpdate(Context c, AppWidgetManager manager, int[] ids) {
        for (int id : ids) update(c, manager, id, layout());
    }

    @Override public void onAppWidgetOptionsChanged(Context c, AppWidgetManager manager, int id, Bundle options) {
        update(c, manager, id, layout());
    }

    static void update(Context c, AppWidgetManager manager, int id, int fallback) {
        JSONObject state;
        try {
            state = new JSONObject(c.getSharedPreferences("dochazka-widget", 0).getString("snapshot", "{}"));
        } catch (org.json.JSONException e) {
            state = new JSONObject();
        }
        LocalDateTime now = LocalDateTime.now();
        if (android.os.Build.VERSION.SDK_INT >= 31) {
            Map<SizeF, RemoteViews> sizes = new LinkedHashMap<>();
            sizes.put(new SizeF(100, 100), views(c, id, R.layout.widget_small, false, state, now));
            sizes.put(new SizeF(100, 142), views(c, id, R.layout.widget_small, true, state, now));
            sizes.put(new SizeF(220, 100), views(c, id, R.layout.widget_medium, false, state, now));
            sizes.put(new SizeF(220, 210), views(c, id, R.layout.widget_large, true, state, now));
            manager.updateAppWidget(id, new RemoteViews(sizes));
        } else {
            Bundle options = manager.getAppWidgetOptions(id);
            int w = options.getInt(AppWidgetManager.OPTION_APPWIDGET_MIN_WIDTH);
            int h = options.getInt(AppWidgetManager.OPTION_APPWIDGET_MAX_HEIGHT);
            if (c.getResources().getConfiguration().orientation == android.content.res.Configuration.ORIENTATION_LANDSCAPE) {
                w = options.getInt(AppWidgetManager.OPTION_APPWIDGET_MAX_WIDTH);
                h = options.getInt(AppWidgetManager.OPTION_APPWIDGET_MIN_HEIGHT);
            }
            int layout = w <= 0 || h <= 0 ? fallback : w < 220 ? R.layout.widget_small
                    : h >= 210 ? R.layout.widget_large : R.layout.widget_medium;
            manager.updateAppWidget(id, views(c, id, layout, h >= 142, state, now));
        }
    }

    private static RemoteViews views(Context c, int id, int layout, boolean tall, JSONObject j, LocalDateTime now) {
        RemoteViews v = new RemoteViews(c.getPackageName(), layout);
        boolean small = layout == R.layout.widget_small, large = layout == R.layout.widget_large;
        boolean locked = j.optBoolean("locked"), known = j.has("date") && !locked;
        boolean current = known && now.toLocalDate().toString().equals(j.optString("date"));
        boolean active = known && (j.optBoolean("active") || !j.isNull("openDate"));
        Intent open = new Intent(c, MainActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK
                | Intent.FLAG_ACTIVITY_CLEAR_TOP | Intent.FLAG_ACTIVITY_SINGLE_TOP);
        PendingIntent launch = PendingIntent.getActivity(c, id, open, FLAGS);
        v.setOnClickPendingIntent(R.id.widget_root, launch);
        PendingIntent button = launch;
        if (known) {
            Intent punch = new Intent(c, AttendanceWidget.class).setAction(active ? LEAVE : ARRIVE);
            button = PendingIntent.getBroadcast(c, id, punch, FLAGS);
        }
        v.setOnClickPendingIntent(R.id.widget_action, button);
        v.setTextViewText(R.id.widget_action, locked ? "Odemknout" : !known ? "Otevřít" : active ? "Odchod" : "Příchod");
        v.setInt(R.id.widget_action, "setBackgroundResource", active ? R.drawable.widget_leave : R.drawable.widget_arrive);
        boolean light = "light".equals(j.optString("theme")) || ("system".equals(j.optString("theme"))
                && (c.getResources().getConfiguration().uiMode & 48) == 16);
        int alpha = Math.max(35,Math.min(100,j.optInt("opacity",100))) * 255 / 100;
        v.setInt(R.id.widget_root,"setBackgroundColor",(alpha<<24)|(light?0xF1F6FD:0x142338));
        int ink = light?0xFF142338:0xFFDEEBFC;
        for(int field:new int[]{R.id.widget_work,R.id.widget_balance,R.id.widget_finish})v.setTextColor(field,ink);
        v.setTextColor(R.id.widget_state, light?0xFF125B48:0xFF8FDFCA);
        if (large) for(int field:new int[]{R.id.widget_details,R.id.widget_daily,R.id.widget_zero,R.id.widget_at})v.setTextColor(field,ink);
        boolean paused = j.optBoolean("onBreak");
        String status = locked ? "Uzamčeno" : !known ? "Docházka" : active ? "V práci" : paused ? "Přestávka" : "Mimo práci";
        if (known && j.optInt("unsent")>0) status += " · ↑"+j.optInt("unsent");
        v.setTextViewText(R.id.widget_state, status);
        boolean showEnd=j.optBoolean("showFinish",true), showBalance=j.optBoolean("showBalance",true);
        v.setViewVisibility(R.id.widget_finish,showEnd?View.VISIBLE:View.GONE);
        v.setViewVisibility(R.id.widget_balance,showBalance?View.VISIBLE:View.GONE);
        v.setViewVisibility(R.id.widget_progress,j.optBoolean("showProgress",true)?View.VISIBLE:View.GONE);
        if (small) v.setViewVisibility(R.id.widget_info, tall && current && (showEnd||showBalance) ? View.VISIBLE : View.GONE);
        else {
            if(!large) v.setViewVisibility(R.id.widget_metrics,showEnd||showBalance?View.VISIBLE:View.GONE);
            boolean more=known&&j.optBoolean("showActions",true);
            option(v,c,id,R.id.widget_pause,paused?"resume":"pause","",more&&(active||paused));
            v.setTextViewText(R.id.widget_pause, paused?"Návrat":"Přestávka");
            String undo=j.optString("undoId","");
            option(v,c,id,R.id.widget_undo,"undo",undo,more&&!undo.isEmpty());
            if(large)for(int field:new int[]{R.id.widget_daily,R.id.widget_details,R.id.widget_zero})
                v.setViewVisibility(field,j.optBoolean("showDetails",true)?View.VISIBLE:View.GONE);
        }
        if (!current) {
            v.setTextViewText(R.id.widget_work, locked ? "PIN" : "—");
            v.setContentDescription(R.id.widget_work, status);
            v.setTextViewText(R.id.widget_finish, known ? "Nový den" : "");
            v.setTextViewText(R.id.widget_balance, "");
            v.setProgressBar(R.id.widget_progress, 100, 0, false);
            if (large) {
                v.setTextViewText(R.id.widget_at, "");
                v.setTextViewText(R.id.widget_details, "");
                v.setTextViewText(R.id.widget_zero, "");
                v.setTextViewText(R.id.widget_daily, "");
            }
            return v;
        }
        int n = now.getHour() * 60 + now.getMinute();
        boolean todayActive = j.optBoolean("active");
        int start = Math.max(j.optInt("minute"), j.optInt("openStart"));
        int raw = j.optInt("raw") + (todayActive ? Math.max(0, n - start) : 0);
        int w = work(j, raw), cr = credit(j, w), fund = j.optInt("fund");
        int bal = w + cr - fund, prior = j.optInt("priorMinutes");
        String remaining = hm(Math.max(0, -bal));
        String end = todayActive ? "Odchod " + finish(j, raw, n, fund) : "Zbývá " + remaining;
        v.setTextViewText(R.id.widget_work, hm(w));
        v.setContentDescription(R.id.widget_work, "Odpracováno " + hm(w));
        v.setTextViewText(R.id.widget_finish, large && !todayActive ? "Fond " + hm(fund) : end);
        v.setTextViewText(R.id.widget_balance, "Saldo " + sign(prior + bal));
        v.setProgressBar(R.id.widget_progress, 100, fund > 0 ? Math.min(100, (w + cr) * 100 / fund) : 0, false);
        if (large) {
            v.setTextViewText(R.id.widget_details, "Zbývá " + remaining);
            v.setTextViewText(R.id.widget_daily, "Dnes " + sign(bal));
            v.setTextViewText(R.id.widget_zero, "Odchod při nulovém saldu  " +
                    (todayActive ? finish(j, raw, n, Math.max(0, fund - prior)) : "—"));
            v.setTextViewText(R.id.widget_at, "Stav v " + hm(n));
        }
        return v;
    }

    static void refreshAll(Context c) {
        AppWidgetManager m = AppWidgetManager.getInstance(c);
        for (Class<?> cl : new Class<?>[]{AttendanceWidget.class, AttendanceWidgetMedium.class, AttendanceWidgetLarge.class}) {
            int layout = cl == AttendanceWidget.class ? R.layout.widget_small :
                    cl == AttendanceWidgetMedium.class ? R.layout.widget_medium : R.layout.widget_large;
            for (int id : m.getAppWidgetIds(new ComponentName(c, cl))) update(c, m, id, layout);
        }
    }
}
