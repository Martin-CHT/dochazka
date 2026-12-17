package cz.kamdar.dochazka;
import android.app.PendingIntent;
import android.appwidget.AppWidgetManager;
import android.appwidget.AppWidgetProvider;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.widget.RemoteViews;
import org.json.JSONObject;
import java.time.LocalDate;
import java.time.LocalTime;
import java.util.Locale;
public class AttendanceWidget extends AppWidgetProvider {
    protected int layout(){return R.layout.widget_small;}
    static String hm(int n){n=Math.abs(n);return String.format(Locale.ROOT,"%02d:%02d",n/60,n%60);}
    static String sign(int n){return (n<0?"−":n>0?"+":"")+hm(n);}
    static int work(JSONObject j,int raw){int meal=j.isNull("customLunch")?j.optInt("lunch",30):j.optInt("customLunch");int deduction=(!j.isNull("customLunch")||raw>j.optInt("threshold",360))?Math.min(raw,Math.max(0,meal-j.optInt("inGap"))):0;int w=Math.max(0,raw-deduction-j.optInt("extraBreak")),step=j.optInt("round");return step==5||step==10||step==15?(int)Math.round((double)w/step)*step:w;}
    static int credit(JSONObject j,int work){if(!j.isNull("explicitCredit"))return j.optInt("explicitCredit");String status=j.optString("status");return java.util.Arrays.asList("vacation","sick","comp","doctor","trip","training","home").contains(status)?Math.max(0,j.optInt("fund")-work):0;}
    static String finish(JSONObject j,int raw,int n,int goal){for(int t=n;t<=1440;t++){int w=work(j,raw+t-n);if(w+credit(j,w)>=goal)return hm(t);}return "Další den";}
    static synchronized String token(Context c){android.content.SharedPreferences p=c.getSharedPreferences("dochazka-widget",0);String t=p.getString("actionToken",null);if(t==null){t=java.util.UUID.randomUUID().toString()+java.util.UUID.randomUUID().toString();p.edit().putString("actionToken",t).commit();}return t;}
    static String actionFromIntent(Context c,Intent i){if(i==null||!token(c).equals(i.getStringExtra("widgetToken")))return null;String a=i.getStringExtra("action");return "arrival".equals(a)||"departure".equals(a)?a:null;}
    static PendingIntent intent(Context c,int id,String action){Intent i=new Intent(c,MainActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK|Intent.FLAG_ACTIVITY_CLEAR_TOP|Intent.FLAG_ACTIVITY_SINGLE_TOP);if(action!=null)i.putExtra("action",action).putExtra("widgetToken",token(c));return PendingIntent.getActivity(c,id,i,PendingIntent.FLAG_UPDATE_CURRENT|PendingIntent.FLAG_IMMUTABLE);}
    @Override public void onUpdate(Context c,AppWidgetManager m,int[] ids){for(int id:ids)update(c,m,id,layout());}
    static void update(Context c,AppWidgetManager m,int id,int layout){RemoteViews v=new RemoteViews(c.getPackageName(),layout);String action=null;v.setOnClickPendingIntent(R.id.widget_root,intent(c,id*2,null));try{JSONObject j=new JSONObject(c.getSharedPreferences("dochazka-widget",0).getString("snapshot","{}"));if(j.optBoolean("locked")){v.setTextViewText(R.id.widget_state,"Uzamčeno");v.setTextViewText(R.id.widget_work,"PIN");v.setTextViewText(R.id.widget_action,"Odemknout");}else if(LocalDate.now().toString().equals(j.optString("date"))){LocalTime t=LocalTime.now();int n=t.getHour()*60+t.getMinute();boolean active=j.optBoolean("active");int raw=j.optInt("raw")+(active?Math.max(0,n-j.optInt("minute")):0),w=work(j,raw),cr=credit(j,w),fund=j.optInt("fund"),bal=w+cr-fund,prior=j.optInt("priorMinutes");v.setTextViewText(R.id.widget_state,active?"Docházka · V práci":"Docházka · Mimo práci");v.setTextViewText(R.id.widget_work,hm(w));v.setTextViewText(R.id.widget_finish,"Odchod: "+(active?finish(j,raw,n,fund):"—"));v.setTextViewText(R.id.widget_balance,"Saldo: "+sign(prior+bal));v.setTextViewText(R.id.widget_details,"Zbývá: "+hm(Math.max(0,-bal))+" · Denní saldo "+sign(bal)+"\nOdchod při nulovém saldu: "+(active?finish(j,raw,n,Math.max(0,fund-prior)):"—"));v.setProgressBar(R.id.widget_progress,100,fund>0?Math.min(100,(w+cr)*100/fund):0,false);v.setTextViewText(R.id.widget_at,"Aktualizováno "+String.format(Locale.ROOT,"%02d:%02d",t.getHour(),t.getMinute()));action=active?"departure":"arrival";v.setTextViewText(R.id.widget_action,active?"Odchod":"Příchod");}else{v.setTextViewText(R.id.widget_state,"Docházka · obnovit stav");v.setTextViewText(R.id.widget_at,"Otevři aplikaci pro nový den");v.setTextViewText(R.id.widget_action,"Otevřít");}}catch(Exception ignored){}v.setOnClickPendingIntent(R.id.widget_action,intent(c,id*2+1,action));m.updateAppWidget(id,v);}
    static void refreshAll(Context c){AppWidgetManager m=AppWidgetManager.getInstance(c);for(Class<?> cl:new Class<?>[]{AttendanceWidget.class,AttendanceWidgetMedium.class,AttendanceWidgetLarge.class}){int layout=cl==AttendanceWidget.class?R.layout.widget_small:cl==AttendanceWidgetMedium.class?R.layout.widget_medium:R.layout.widget_large;for(int id:m.getAppWidgetIds(new ComponentName(c,cl)))update(c,m,id,layout);}}
}
