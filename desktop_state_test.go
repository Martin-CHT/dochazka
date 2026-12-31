package main
import (
    "bytes"
    "encoding/json"
    "net/http/httptest"
    "os"
    "path/filepath"
    "testing"
    "time"
)
func TestNativeTray(t *testing.T) {
    dataFile=filepath.Join(t.TempDir(),"dochazka-data.json")
    const initial=`{"version":1,"rules":{"work":480},"sync":{},"records":{}}`
    if err:=os.WriteFile(dataFile,[]byte(initial),0600);err!=nil{t.Fatal(err)}
    now:=time.Date(2026,12,31,22,0,0,0,time.UTC)
    old:=revisionText()
    if err:=writeTray("arrival",now);err!=nil{t.Fatal(err)}
    if err:=writeTray("arrival",now);err==nil{t.Fatal("duplicate")}
    if err:=writeTray("departure",now.Add(8*time.Hour));err!=nil{t.Fatal(err)}
    check:=func(s string,start,end int){
        data,_:=os.ReadFile(dataFile)
        var v obj
        if err:=json.Unmarshal(data,&v);err!=nil{t.Fatal(err)}
        rec:=asMap(asMap(v["records"])[s])
        last:=latestInterval(asMap(rec["day"]))
        if rec["dirty"]!=true||number(last["start"],-1)!=start||number(last["end"],-1)!=end{t.Fatalf("invalid interval %v",last)}
    }
    check("2026-12-31",1315,1440)
    check("2027-01-01",0,365)
    if err:=writeTray("undo",now.Add(9*time.Hour));err!=nil{t.Fatal(err)}
    check("2026-12-31",1315,-1)
    req:=httptest.NewRequest("POST","/api/state",bytes.NewBufferString(initial))
    req.Header.Set("X-State-Revision",old)
    w:=httptest.NewRecorder()
    stateAPI(w,req,"api/state")
    if w.Code!=400{t.Fatal("stale revision accepted")}
    check("2026-12-31",1315,-1)
    for _,extra:=range []string{`"closed":["2026-12"]`,`"rules":{"pin":{"hash":"test"}}`}{
        raw:=`{"version":1,"rules":{"work":480},"records":{},`+extra+"}"
        if err:=os.WriteFile(dataFile,[]byte(raw),0600);err!=nil{t.Fatal(err)}
        if err:=writeTray("arrival",now);err==nil{t.Fatal("missing guard")}
    }
}
func TestQueue(t *testing.T){
    commands=[]trayRequest{{"arrival",time.Now()},{"departure",time.Now()}}
    for _,want:=range []string{"arrival","departure",""}{
        var item map[string]string
        if json.Unmarshal(takeCommand(),&item)!=nil||item["action"]!=want{t.Fatal(item)}
    }
}
