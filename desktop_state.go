package main

import (
    "bytes"
    "encoding/json"
    "errors"
    "fmt"
    "net/http"
    "os"
    "reflect"
    "strconv"
    "time"
)

// All state writes, including native tray actions, share the same lock/revision.
var stateRevision uint64 = 1

func revisionText() string { return strconv.FormatUint(stateRevision, 10) }
func commitState(data, old []byte, recovery bool) error {
    if len(data)>16<<20 || !json.Valid(data) { return errors.New("Neplatná nebo příliš velká data.") }
    if old!=nil {
        if recovery {
            if err:=atomic(dataFile+".damaged-"+time.Now().Format("20060102-150405.000"),old);err!=nil{return err}
        } else {
            if !json.Valid(old) {return errors.New("Poškozená data. Obnovte zálohu.")}
            if err:=atomic(dataFile+".bak",old);err!=nil{return err}
            rotateBackup(old)
        }
    }
    if err:=atomic(dataFile,data);err!=nil{return err}
    stateRevision++
    return nil
}
func stateAPI(w http.ResponseWriter,r *http.Request,path string){
    mu.Lock()
    defer mu.Unlock()
    raw,err:=os.ReadFile(dataFile)
    if os.IsNotExist(err){ raw=nil;err=nil }
    if err!=nil{fail(w,err);return}
    if r.Method=="GET" && path!="api/recover"{
        if path=="api/backup"{raw,err=os.ReadFile(dataFile+".bak")}
        if raw==nil&&err==nil{raw=[]byte("null")}
        if err!=nil||!json.Valid(raw){fail(w,errors.New("Nelze načíst data."));return}
        w.Header().Set("X-State-Revision",revisionText())
        reply(w,raw);return
    }
    if r.Method!="POST"||path=="api/backup"{http.Error(w,"Method",405);return}
    if r.Header.Get("X-State-Revision")!=revisionText(){fail(w,errors.New("Data se změnila v jiném okně. Obnovte přehled."));return}
    data,err:=readBody(w,r,16<<20)
    var check struct {Version int; Records map[string]any; Rules,Sync map[string]any}
    if err!=nil||json.Unmarshal(data,&check)!=nil||check.Version!=1||check.Records==nil||check.Rules==nil||check.Sync==nil{
        fail(w,errors.New("Neplatný formát dat."));return
    }
    if err=commitState(data,raw,path=="api/recover");err!=nil{fail(w,err);return}
    w.Header().Set("X-State-Revision",revisionText())
    reply(w,[]byte("{\"ok\":true}"))
}

type obj = map[string]any
func asMap(x any) obj {v,_:=x.(obj);return v}
func list(x any) []any {v,_:=x.([]any);return v}
func number(x any, fallback int) int {
    switch n:=x.(type){case float64:return int(n);case int:return n}
    return fallback
}
func copyObject(d obj) obj {
    b,_:=json.Marshal(d);var out obj;_ = json.Unmarshal(b,&out);return out
}
func newWorkDay()obj{return obj{"status":"work","note":"","target":nil,"credit":nil,"lunch":nil,"intervals":[]any{}}}
func latestInterval(d obj) obj{
    a:=list(d["intervals"]);if len(a)==0{return nil};return asMap(a[len(a)-1])
}
func dateKey(t time.Time) string{return t.Format("2006-01-02")}
func trayChanges(records,rules obj, action string,now time.Time)(obj,error){
    date:=dateKey(now)
    open:=""
    for key,value:=range records{
        last:=latestInterval(asMap(asMap(value)["day"]))
        if key<=date && key>open && last!=nil && last["end"]==nil{open=key}
    }
    leaving:=open!=""
    if (action=="arrival"&&leaving)||(action=="departure"&&!leaving){return nil,errors.New("Docházka již má požadovaný stav.")}
    if open!=""&&open<dateKey(now.AddDate(0,0,-1)){return nil,errors.New("Opravte starší otevřenou směnu.")}
    for _,p:=range list(rules["periods"]){
        if until,_:=asMap(p)["until"].(string);date<until{rules=asMap(asMap(p)["values"]);break}
    }
    offset:=number(rules["arrivalOffset"],-5)
    if leaving{offset=number(rules["departureOffset"],5)}
    if offset < -120 || offset>120{return nil,errors.New("Neplatná korekce.")}
    n:=now.Hour()*60+now.Minute()+offset
    day:=now
    if n<0{day=day.AddDate(0,0,-1);n+=1440}
    if n>=1440{day=day.AddDate(0,0,1);n-=1440}
    key:=dateKey(day)
    changed:=obj{}
    get:=func(k string)obj{
        d:=asMap(asMap(records[k])["day"])
        if d==nil{return newWorkDay()}
        return copyObject(d)
    }
    overlap:=errors.New("Neplatný čas nebo překryv směn. Zkontrolujte docházku.")
    if !leaving {
        if key>date{return nil,overlap}
        d:=get(key)
        if last:=latestInterval(d);last!=nil{
            if last["end"]==nil{return nil,overlap}
            if end:=number(last["end"],1440);n<end{n=end}
        }
        if n>=1440||len(list(d["intervals"]))>=48{return nil,overlap}
        x:=obj{"start":n,"end":nil}
        if key<date{
            x["end"]=1440
            next:=get(date)
            if len(list(next["intervals"]))>0{return nil,overlap}
            next["intervals"]=[]any{obj{"start":0,"end":nil}}
            changed[date]=next
        }
        d["intervals"]=append(list(d["intervals"]),x)
        changed[key]=d
    }else{
        d:=get(open);last:=latestInterval(d)
        if key<open||last==nil||key==open&&n<=number(last["start"],1440){return nil,overlap}
        last["end"]=n
        changed[open]=d
        if key>open{
            last["end"]=1440
            start,err:=time.ParseInLocation("2006-01-02",open,now.Location())
            if err!=nil{return nil,overlap}
            for t:=start.AddDate(0,0,1);dateKey(t)<=key;t=t.AddDate(0,0,1){
                k:=dateKey(t);part:=get(k);end:=1440
                if k==key{end=n}
                if end==0{continue}
                if len(list(part["intervals"]))>0{return nil,overlap}
                part["intervals"]=[]any{obj{"start":0,"end":end}}
                changed[k]=part
            }
        }
    }
    return changed,nil
}
func writeTray(action string,now time.Time)error{
    mu.Lock();defer mu.Unlock()
    raw,err:=os.ReadFile(dataFile)
    if err!=nil{return errors.New("Nejdřív spusťte Docházku a uložte pravidla.")}
    var state obj
    if json.NewDecoder(bytes.NewReader(raw)).Decode(&state)!=nil||!json.Valid(raw)||number(state["version"],0)!=1{return errors.New("Poškozený datový soubor.")}
    rules,records:=asMap(state["rules"]),asMap(state["records"])
    if rules==nil||records==nil||rules["pin"]!=nil{return errors.New("Otevřete a odemkněte Docházku.")}
    var changes obj
    if action=="undo"{
        u:=asMap(state["undo"]);changes=asMap(u["before"])
        if len(changes)==0{return errors.New("Není co vrátit.")}
        for k,after:=range asMap(u["after"]){
            if !reflect.DeepEqual(asMap(records[k])["day"],after){return errors.New("Záznam se již změnil.")}
        }
    }else{
        changes,err=trayChanges(records,rules,action,now)
        if err!=nil{return err}
    }
    before:=obj{};history:=list(state["history"])
    for k,d:=range changes{
        if len(k)!=10{return errors.New("Neplatné datum.")}
        for _,m:=range list(state["closed"]){if m==k[:7]{return fmt.Errorf("Měsíc %s je uzavřený.",m)}}
        old:=asMap(records[k]);prev:=old["day"]
        if old["conflict"]!=nil{return errors.New("Nejdřív vyřešte konflikt synchronizace.")}
        before[k]=prev
        rec:=obj{"rev":number(old["rev"],0),"dirty":true,"day":d}
        if old["dirty"]!=true{rec["base"]=prev}else if base,ok:=old["base"];ok{rec["base"]=base}
        records[k]=rec
        history=append(history,obj{"date":k,"at":now.UTC().Format(time.RFC3339Nano),"before":prev,"after":d,"source":"windows"})
    }
    if len(history)>1000{history=history[len(history)-1000:]}
    state["history"]=history
    if action=="undo"{state["undo"]=nil}else{state["undo"]=obj{"before":before,"after":changes}}
    data,err:=json.Marshal(state);if err!=nil{return err}
    return commitState(data,raw,false)
}
