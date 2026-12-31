function snapshot(c,q,prior){const openDate=latestOpen(state.records,today())||null;const rules=effective(today());
const unsent=Object.values(state.records).filter(x=>x.dirty||x.conflict).length;
const undo=state.undo;
return {
    auto:!!(state.sync.auto&&state.sync.url&&state.sync.token),
    unsent:state.sync.url?unsent:0,
    theme:rules.androidTheme,opacity:rules.androidOpacity,
    showFinish:rules.androidFinish,showBalance:rules.androidBalance,
    showDetails:rules.androidDetails,showProgress:rules.androidProgress,showActions:rules.androidActions,
    undoId:undo?.widgetId&&Object.keys(undo.after).every(k=>same22(day(k),undo.after[k]))?undo.widgetId:'',
    onBreak:!!currentBreak(),
    date:today(),at:new Date().toISOString(),active:c.open&&!c.invalid,openDate,openStart:c.open?day(today()).intervals.at(-1).start:null,worked:hm(c.work),remaining:hm(Math.max(0,c.fund-c.net)),balance:signed(c.balance),month:signed(q.bal),finish:ready?$('finish').textContent:'—',finishMonth:ready?$('finishMonth').textContent:'—',progress:Math.min(100,c.fund?Math.round(c.net/c.fund*100):0),punch:openDate?'Odchod':'Příchod',prior:signed(prior),locked:!!state.rules.pin,raw:c.raw,inGap:c.inGap,extraBreak:day(today())?.extraBreak??0,customLunch:day(today())?.lunchTotal??null,credit:c.credit,fund:c.fund,round:rules.round,lunch:rules.lunch,threshold:rules.threshold,priorMinutes:prior,minute:minute(),nowMs:Date.now(),status:day(today())?.status||'work',explicitCredit:day(today())?.credit??null}}
function renderWidget(c,q,prior){if(!$('widgetWork'))return;let a=snapshot(c,q,prior);if($('leaveBig')){$('leaveBig').textContent=a.active&&a.finish!=='—'?a.finish:a.remaining;$('leaveLabel').textContent=a.active?'Odchod při splnění denního fondu':'Zbývá do denního fondu';$('leaveDetail').textContent=a.active?'Zbývá '+a.remaining+' · nulové saldo '+a.finishMonth:'Měsíční saldo '+a.month;}for(let [k,v] of Object.entries({widgetWork:a.worked,widgetRemaining:a.remaining,widgetFinish:a.finish,widgetBalance:a.month,widgetState:a.active?'V práci':'Mimo práci'}))$(k).textContent=v;$('widgetProgress').style.width=a.progress+'%';$('widgetPunch').textContent=a.punch;let key=JSON.stringify({...a,at:'',nowMs:0});if(key!==lastSnapshot){lastSnapshot=key;if(window.DochazkaNative?.widgetState)window.DochazkaNative.widgetState(JSON.stringify(a));}if(ready&&!locked&&(state.rules.notifyDay||state.rules.notifyBalance||state.rules.notifyArrival||state.rules.notifyDeparture||state.rules.notifyLunch))checkReminders(c,q)}
function showAlert(id,title){let k=today()+':'+id;if(notified.has(k))return;notified.add(k);try{localStorage.setItem('dochazka-notify',JSON.stringify([...notified].slice(-50)))}catch{}if(window.DochazkaNative?.notify)window.DochazkaNative.notify(title);else if(typeof Notification!=='undefined'&&Notification.permission==='granted')new Notification('Docházka',{body:title,icon:document.querySelector('.logo')?.src});else msg(title)}
function checkReminders(c,q){let r=state.rules,d=day(today()),last=d?.intervals.at(-1),n=minute();if(r.notifyDay&&c.open&&c.fund>0&&c.net>=c.fund)showAlert('day','Denní fond splněn.');if(r.notifyBalance&&c.open&&q.bal>=0&&c.fund>0)showAlert('balance','Průběžné saldo je vyrovnané.');if(r.notifyArrival&&c.fund>0&&!d?.intervals.length&&!['vacation','sick','comp','unpaid','doctor'].includes(d?.status)&&n>=parseTime(r.arrivalReminder,false))showAlert('arrival','Nezapomněl jsi na příchod?');if(r.notifyDeparture&&c.open&&n>=parseTime(r.departureReminder,false))showAlert('departure','Zkontroluj, zda nezůstal otevřený odchod.');if(r.notifyLunch&&c.open&&last&&n-last.start>=r.lunchReminder)showAlert('lunch','Připomenutí přestávky.');}
async function wifiCheck(){let r=state.rules;if(!r.wifiNotify||!r.wifiSSID||locked)return;try{let v=window.DochazkaNative?.wifi?window.DochazkaNative.wifi():!standalone?(await api('wifi')).ssid:null;if(v===null||v===undefined||v==='?')return;let same=v===r.wifiSSID;if(lastWifi!==null&&lastWifi!==same)showAlert('wifi-'+same+'-'+minute(),same?'Pracovní Wi-Fi připojena. Zaznamenat příchod?':'Pracovní Wi-Fi odpojena. Zaznamenat odchod?');lastWifi=same}catch{}}
// The Android receiver uses the running page or a short-lived, UI-free page
// at the same origin. Keep the read/plan/write transaction synchronous.
const widgetOnly = location.hostname==='kamdar-dochazka.local' && location.pathname==='/widget.html';
function currentBreak(){
    const b=state.pause;
    return b&&same22(day(b.date),b.after)&&!latestOpen(state.records,today())?b:null;
}
function widgetSnapshot(){
    if(state.rules.pin||locked)return {locked:true,auto:!!(state.sync.auto&&state.sync.url&&state.sync.token),unsent:Object.values(state.records).some(r=>r.dirty&&!r.conflict)?1:0};
    const s=today(),q=summary(s.slice(0,7)),c=calc(s,day(s));
    return snapshot(c,q,q.rows.find(x=>x.s===s).running-c.balance);
}
function androidWidgetPunch(expected,timestamp,undoId=''){
    try {
        if(widgetOnly){
            const saved=JSON.parse(localStorage.getItem(storageKey)||localStorage.getItem(LEGACY_STORAGE)||'null');
            if(!saved) return {message:'Nejdřív spusť Docházku.',snapshot:{}};
            loadState(saved);markSaved(state);
        } else if(!ready || busy || saveError || dirtyEditor) {
            return {message:'Zápis neproběhl. Dokonči úpravy v Docházce.'};
        }
        if(state.rules.pin || locked) return {message:'Docházka je uzamčená.',snapshot:widgetSnapshot()};
        const at=new Date(timestamp), date=iso(at), n=at.getHours()*60+at.getMinutes();
        if(!Number.isFinite(timestamp) || !validDate(date) || Math.abs(Date.now()-timestamp)>15000) throw Error('Vypršel čas pro zápis.');
        const open=latestOpen(state.records,date),r=effective(date);
        let changes,undo=state.undo,label,priorBreak=currentBreak();
        const reverting=expected==='undo',pause=expected==='pause',resume=expected==='resume';
        if(reverting){
            if(!undoId||undo?.widgetId!==undoId||!Object.entries(undo.after).every(([k,d])=>same22(day(k),d)))
                return {message:'Zápis se změnil.',snapshot:widgetSnapshot()};
            changes={days:undo.before};
        }else{
            if((pause&&!open)||(resume&&(!priorBreak||open))||(!pause&&!resume&&expected!==(open?'departure':'arrival')))
                return {message:'Stav se změnil. Zkontroluj widget.',snapshot:widgetSnapshot()};
            if(open && open<plus(date,-1))throw Error('Oprav starou směnu v Docházce.');
            if(resume&&priorBreak.date===date&&priorBreak.after.intervals.at(-1).end>n)throw Error('Čas je před začátkem přestávky.');
            const rules=pause||resume?{...r,periods:[],arrivalOffset:0,departureOffset:0}:r;
            changes=punchPlan(state.records,date,n,rules);
        }
        allowDates(Object.keys(changes.days));
        if(Object.keys(changes.days).some(s=>state.records[s]?.conflict))
            throw Error('Nejdřív vyřeš konflikt synchronizace.');
        const previous=state;
        // setDay replaces records and appends history. Copy only those containers.
        state={...previous,records:{...previous.records},history:previous.history.slice()};
        let result;
        try {
            if(reverting){
                for(const [k,d] of Object.entries(changes.days))setDay(k,clone(d));
                state.pause=undo.priorBreak||null;
                state.undo=null;
                label='Poslední zápis vrácen';
            }else{
                applyPunch(changes);
                const first=Object.values(changes.days)[0].intervals.at(-1);
                const last=Object.values(changes.days).at(-1).intervals.at(-1);
                state.undo.widgetId=String(timestamp);
                state.undo.priorBreak=priorBreak;
                const endDate=Object.keys(changes.days).at(-1);
                state.pause=pause?{date:endDate,after:clone(day(endDate))}:null;
                label=pause?'Přestávka od '+hm(n):resume?'Návrat '+hm(n):expected==='arrival'?'Příchod '+hm(first.start):'Odchod '+hm(last.end);
            }
            result={ok:true,message:label,snapshot:widgetSnapshot()};
            saveLocal(state);markSaved(state);
        } catch(e) {state=previous;throw e}
        if(!widgetOnly){
            try {
                autoSync();
                if(Object.hasOwn(changes.days,selected))openEditor(selected,true);
                else render();
            } catch(e) {console.error('Obnovení obrazovky po zápisu',e)}
        }
        return result;
    } catch(e) {
        return {message:'Neuloženo. '+(e.name==='QuotaExceededError'?'Plné úložiště.':e.message)};
    }
}
