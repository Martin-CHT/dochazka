package cz.kamdar.dochazka;

import android.app.Activity;
import android.content.Intent;
import android.os.Bundle;
import android.graphics.Color;
import android.webkit.*;
import android.view.View;
import android.view.WindowInsets;
import android.widget.Toast;
import org.json.JSONObject;
import java.io.*;
import java.net.*;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.Executors;
import java.util.concurrent.ExecutorService;

public class MainActivity extends Activity {
    private static final String ORIGIN="https://kamdar-dochazka.local/";
    private static final int EXPORT=41, IMPORT=42, LIMIT=16*1024*1024;
    private WebView web;
    private final ExecutorService worker=Executors.newSingleThreadExecutor();
    private String pendingExport; private byte[] pendingBytes; private String pendingAction; private boolean pageReady;
    static String read(InputStream input,int limit) throws IOException {
        try (InputStream in=input; ByteArrayOutputStream out=new ByteArrayOutputStream()) {
            byte[] buf=new byte[8192]; int n; while((n=in.read(buf))!=-1) { if(out.size()+n>limit)throw new IOException("Soubor je příliš velký.");out.write(buf,0,n); }
            return out.toString("UTF-8");
        }
    }
    @Override public void onCreate(Bundle saved) {
        super.onCreate(saved); pendingAction=AttendanceWidget.actionFromIntent(this,getIntent());
        web=new WebView(this);
        web.setBackgroundColor(Color.rgb(241,244,248));
        web.setOnApplyWindowInsetsListener((v,insets)->{
            if(android.os.Build.VERSION.SDK_INT>=30){android.graphics.Insets a=insets.getInsets(WindowInsets.Type.systemBars()|WindowInsets.Type.displayCutout()|WindowInsets.Type.ime());v.setPadding(a.left,a.top,a.right,a.bottom);}
            return insets;
        });
        setContentView(web); web.requestApplyInsets();
        WebSettings settings=web.getSettings();settings.setJavaScriptEnabled(true);settings.setDomStorageEnabled(true);settings.setAllowFileAccess(false);settings.setAllowContentAccess(false);settings.setAllowFileAccessFromFileURLs(false);settings.setAllowUniversalAccessFromFileURLs(false);settings.setMixedContentMode(WebSettings.MIXED_CONTENT_NEVER_ALLOW);
        web.setWebViewClient(new WebViewClient(){
            @Override public void onPageFinished(WebView w,String url){pageReady=true;dispatchAction();}
            @Override public boolean shouldOverrideUrlLoading(WebView w,WebResourceRequest req){return true;}
            @Override public boolean shouldOverrideUrlLoading(WebView w,String url){return true;}
            @Override public WebResourceResponse shouldInterceptRequest(WebView w,WebResourceRequest req){
                String url=req.getUrl().toString();
                if(url.equals(ORIGIN)||url.equals(ORIGIN+"index.html")){try{return new WebResourceResponse("text/html","UTF-8",getAssets().open("index.html"));}catch(IOException ignored){}}
                return new WebResourceResponse("text/plain","UTF-8",new ByteArrayInputStream(new byte[0]));
            }
        });
        web.setWebChromeClient(new WebChromeClient());web.addJavascriptInterface(new Bridge(),"DochazkaNative");
        web.loadUrl(ORIGIN+"index.html");
    }
    private void dispatchAction(){if(pageReady&&pendingAction!=null){String a=pendingAction;pendingAction=null;js("if(window.dochazkaCommand)window.dochazkaCommand("+JSONObject.quote(a)+");else setTimeout(function(){if(window.dochazkaCommand)window.dochazkaCommand("+JSONObject.quote(a)+")},1000)");}}
    @Override protected void onNewIntent(Intent i){super.onNewIntent(i);setIntent(i);pendingAction=AttendanceWidget.actionFromIntent(this,i);dispatchAction();}
    private void js(String code){runOnUiThread(()->{if(!isFinishing()&&web!=null)web.evaluateJavascript(code,null);});}
    private void toast(String message){runOnUiThread(()->Toast.makeText(this,message,Toast.LENGTH_LONG).show());}
    public final class Bridge {
        @JavascriptInterface public void widgetState(String data){try{if(data.length()>16000)return;new JSONObject(data);getSharedPreferences("dochazka-widget",0).edit().putString("snapshot",data).apply();AttendanceWidget.refreshAll(MainActivity.this);}catch(Exception ignored){}}
        @JavascriptInterface public void permissions(){runOnUiThread(()->{java.util.ArrayList<String> p=new java.util.ArrayList<>();p.add(android.Manifest.permission.ACCESS_COARSE_LOCATION);p.add(android.Manifest.permission.ACCESS_FINE_LOCATION);if(android.os.Build.VERSION.SDK_INT>=33)p.add(android.Manifest.permission.POST_NOTIFICATIONS);requestPermissions(p.toArray(new String[0]),51);});}
        @JavascriptInterface public String wifi(){try{android.net.ConnectivityManager cm=(android.net.ConnectivityManager)getSystemService(CONNECTIVITY_SERVICE);android.net.Network nw=cm.getActiveNetwork();android.net.NetworkCapabilities cap=cm.getNetworkCapabilities(nw);if(cap==null||!cap.hasTransport(android.net.NetworkCapabilities.TRANSPORT_WIFI))return "";android.net.wifi.WifiManager wm=(android.net.wifi.WifiManager)getApplicationContext().getSystemService(WIFI_SERVICE);String s=wm.getConnectionInfo().getSSID();if(s==null||s.equals("<unknown ssid>"))return "?";return s.startsWith("\"")&&s.endsWith("\"")?s.substring(1,s.length()-1):s;}catch(Exception e){return "?";}}
        @JavascriptInterface public void notify(String text){runOnUiThread(()->{try{android.app.NotificationManager nm=(android.app.NotificationManager)getSystemService(NOTIFICATION_SERVICE);nm.createNotificationChannel(new android.app.NotificationChannel("attendance","Docházka",android.app.NotificationManager.IMPORTANCE_DEFAULT));android.app.PendingIntent p=android.app.PendingIntent.getActivity(MainActivity.this,9,new Intent(MainActivity.this,MainActivity.class),android.app.PendingIntent.FLAG_UPDATE_CURRENT|android.app.PendingIntent.FLAG_IMMUTABLE);nm.notify(text.hashCode(),new android.app.Notification.Builder(MainActivity.this,"attendance").setSmallIcon(R.drawable.ic_app).setContentTitle("Docházka").setContentText(text).setContentIntent(p).setAutoCancel(true).build());}catch(Exception e){toast(text);}});}
        @JavascriptInterface public void print(){runOnUiThread(()->{android.print.PrintManager pm=(android.print.PrintManager)getSystemService(PRINT_SERVICE);pm.print("Docházka",web.createPrintDocumentAdapter("Docházka"),new android.print.PrintAttributes.Builder().build());});}
        @JavascriptInterface public void exportBinary(String name,String base64,String type){try{byte[] bytes=android.util.Base64.decode(base64,android.util.Base64.DEFAULT);if(bytes.length>LIMIT||!name.matches("[A-Za-z0-9._-]{1,120}"))return;runOnUiThread(()->{if(pendingExport!=null||pendingBytes!=null){toast("Dokonči předchozí export.");return;}pendingBytes=bytes;Intent i=new Intent(Intent.ACTION_CREATE_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType(type).putExtra(Intent.EXTRA_TITLE,name);try{startActivityForResult(i,EXPORT);}catch(Exception e){pendingBytes=null;toast("Nelze otevřít výběr souboru.");}});}catch(Exception e){toast("Export selhal.");}}

        @JavascriptInterface public void request(String id,String method,String payload){
            if(!"sync".equals(method)&&!"update".equals(method))return;
            worker.execute(()->{try{String result="update".equals(method)?checkUpdate():sync(payload);js("window.dochazkaNativeResult("+JSONObject.quote(id)+","+JSONObject.quote(result)+",null)");}catch(Exception e){js("window.dochazkaNativeResult("+JSONObject.quote(id)+",null,"+JSONObject.quote(String.valueOf(e.getMessage()))+")");}});
        }
        @JavascriptInterface public void exportFile(String name,String text,String type){
            if(text.length()>LIMIT||!name.matches("[A-Za-z0-9._-]{1,120}")){toast("Neplatný export.");return;}
            runOnUiThread(()->{if(pendingExport!=null||pendingBytes!=null){toast("Dokonči předchozí export.");return;}pendingExport=text;Intent i=new Intent(Intent.ACTION_CREATE_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType(type.split(";")[0]).putExtra(Intent.EXTRA_TITLE,name);try{startActivityForResult(i,EXPORT);}catch(Exception e){pendingExport=null;toast("Nelze otevřít výběr souboru.");}});
        }
        @JavascriptInterface public void importFile(){runOnUiThread(()->{Intent i=new Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*");try{startActivityForResult(i,IMPORT);}catch(Exception e){toast("Nelze otevřít výběr souboru.");}});}
    }
    private static String checkUpdate() throws Exception {HttpURLConnection c=(HttpURLConnection)new URL("https://api.github.com/repos/Martin-CHT/dochazka/releases/latest").openConnection();try{c.setInstanceFollowRedirects(false);c.setConnectTimeout(10000);c.setReadTimeout(10000);if(c.getResponseCode()!=200)throw new IOException("Vydání zatím není dostupné.");return read(c.getInputStream(),LIMIT);}finally{c.disconnect();}}
    private static String sync(String request) throws Exception {
        if(request.length()>12*1024*1024)throw new IOException("Příliš velká data.");
        JSONObject p=new JSONObject(request);String address=p.getString("url");
        if(!address.matches("https://script\\.google\\.com/macros/s/[A-Za-z0-9_-]+/exec"))throw new IOException("Neplatná URL GAS.");
        byte[] body=p.getJSONObject("payload").toString().getBytes(StandardCharsets.UTF_8);boolean post=true;
        for(int i=0;i<5;i++){
            URL u=new URL(address);if(!u.getProtocol().equals("https")||!(u.getHost().equals("script.google.com")||u.getHost().equals("script.googleusercontent.com"))||u.getUserInfo()!=null||(u.getPort()!=-1&&u.getPort()!=443))throw new IOException("Nepovolené přesměrování GAS.");
            HttpURLConnection c=(HttpURLConnection)u.openConnection();try{c.setInstanceFollowRedirects(false);c.setConnectTimeout(15000);c.setReadTimeout(45000);c.setRequestMethod(post?"POST":"GET");if(post){c.setDoOutput(true);c.setRequestProperty("Content-Type","application/json");try(OutputStream out=c.getOutputStream()){out.write(body);}}
                int code=c.getResponseCode();if(code==301||code==302||code==303){String next=c.getHeaderField("Location");if(next==null)throw new IOException("Chybí přesměrování GAS.");address=new URL(u,next).toString();post=false;continue;}if(code!=200)throw new IOException("GAS HTTP "+code);String result=read(c.getInputStream(),LIMIT);new JSONObject(result);return result;
            }finally{c.disconnect();}
        }throw new IOException("Příliš mnoho přesměrování GAS.");
    }
    @Override protected void onActivityResult(int request,int result,Intent data){super.onActivityResult(request,result,data);if(request==EXPORT){String text=pendingExport;byte[] bytes=pendingBytes;pendingExport=null;pendingBytes=null;if(result==RESULT_OK&&data!=null&&(text!=null||bytes!=null)){try(OutputStream out=getContentResolver().openOutputStream(data.getData())){if(out==null)throw new IOException();out.write(bytes!=null?bytes:text.getBytes(StandardCharsets.UTF_8));toast("Soubor uložen.");}catch(Exception e){toast("Export selhal.");}}}else if(request==IMPORT&&result==RESULT_OK&&data!=null){worker.execute(()->{try{String t=read(getContentResolver().openInputStream(data.getData()),LIMIT);js("window.dochazkaNativeImport("+JSONObject.quote(t)+")");}catch(Exception e){toast("Import selhal: "+e.getMessage());}});}}
    @Override protected void onPause(){if(web!=null){web.evaluateJavascript("if(typeof flushEditor==='function')flushEditor()",null);web.onPause();}super.onPause();}
    @Override protected void onResume(){super.onResume();if(web!=null){web.onResume();js("if(typeof autoSync==='function')autoSync()");}}
    @Override protected void onDestroy(){worker.shutdownNow();if(web!=null){web.removeJavascriptInterface("DochazkaNative");web.destroy();web=null;}super.onDestroy();}
}
