const standalone=typeof location!=='undefined'&&(['file:','content:','https:'].includes(location.protocol)||location.hostname==='kamdar-dochazka.local'||typeof document!=='undefined'&&document.querySelector('meta[name=dochazka-standalone]'));const storageKey='dochazka-v2';const key=location.pathname.split('/')[1];async function api(path,body){if(standalone){if(path==='state'){if(body===undefined)return JSON.parse(localStorage.getItem(storageKey)||localStorage.getItem('kamdar-dochazka-v1')||'null');saveLocal(body);return {ok:true}}if(path==='sync'){if(window.DochazkaNative){return JSON.parse(await nativeCall('sync',JSON.stringify(body)))}let r=await fetch(body.url,{method:'POST',headers:{'Content-Type':'text/plain;charset=utf-8'},body:JSON.stringify(body.payload),credentials:'omit',redirect:'follow',signal:AbortSignal.timeout(45000)});if(!r.ok)throw Error('GAS HTTP '+r.status);return await r.json()}if(path==='quit')return {ok:true};throw Error('Neznámý požadavek')} let r=await fetch('api/'+path,{method:body===undefined?'GET':'POST',headers:{'X-Dochazka':key,'X-State-Revision':desktopRevision,'Content-Type':'application/json'},body:body===undefined?undefined:JSON.stringify(body)});let j=await r.json();if(r.ok&&r.headers?.get('X-State-Revision'))desktopRevision=r.headers.get('X-State-Revision');if(!r.ok||(path!=='sync'&&j?.error&&j.ok!==true))throw Error(j?.error||'Chyba místního serveru');return j}
function saveLocal(value){let old=localStorage.getItem(storageKey);if(old)localStorage.setItem(storageKey+'.bak',old);localStorage.setItem(storageKey,JSON.stringify(value))}
function day(s){return state.records[s]?.day||null}function setDay(s,d){allowDates([s]);invalidateTotals();let old=state.records[s];if(JSON.stringify(old?.day??null)!==JSON.stringify(d)){state.history??=[];state.history.push({at:new Date().toISOString(),date:s,before:clone(old?.day??null),after:clone(d)});state.history=state.history.slice(-1000)}state.records[s]={day:d,rev:old?.rev||0,dirty:true,...(old?.dirty?(Object.hasOwn(old,'base')?{base:clone(old.base)}:{}):{base:clone(old?.day??null)}),...(old?.conflict?{conflict:old.conflict}:{})}}
let nativeId=0,nativePending=new Map();function nativeCall(method,payload){return new Promise((resolve,reject)=>{let id=String(++nativeId);nativePending.set(id,{resolve,reject});window.DochazkaNative.request(id,method,payload);setTimeout(()=>{if(nativePending.delete(id))reject(Error('Časový limit operace Android'))},60000)})}if(typeof window!=='undefined'){window.dochazkaNativeResult=(id,result,error)=>{let p=nativePending.get(id);if(p){nativePending.delete(id);error?p.reject(Error(error)):p.resolve(result)}};window.dochazkaNativeImport=(text)=>{let f=new File([text],'zaloha.json',{type:'application/json'}),dt=new DataTransfer();dt.items.add(f);$('restoreFile').files=dt.files;$('restoreFile').dispatchEvent(new Event('change'))}}
function loadState(saved){if(saved)state=validSaved(saved);migrate();invalidateTotals();}
function localHistoryBackup(){try{let key='dochazka-backups',list=JSON.parse(localStorage.getItem(key)||'[]'),date=today();if(list[0]?.date===date)return;let data={version:1,rules:{...state.rules,pin:null,biometric:null},days:Object.fromEntries(Object.entries(state.records).filter(([,v])=>v.day!==null).map(([k,v])=>[k,v.day])),history:state.history};list.unshift({date,data});localStorage.setItem(key,JSON.stringify(list.slice(0,7)))}catch{}}
function restoreLocalBackup(){try{let list=JSON.parse(localStorage.getItem('dochazka-backups')||'[]');if(!list.length)return msg('Zatím není místní historická záloha.',true);let d=prompt('Zadej datum zálohy:\n'+list.map(x=>x.date).join('\n'));if(!d)return;let b=list.find(x=>x.date===d);if(!b)throw Error('Záloha nenalezena.');window.dochazkaNativeImport(JSON.stringify(b.data))}catch(e){msg(e.message,true)}}

let committed=null,writeGeneration=0,desktopRevision='',recoveryNotice='';
function markSaved(snapshot){
    committed=clone(snapshot);
    saveError=false;
}
function failedWrite(e){
    if(committed){
        state=clone(committed);
        invalidateTotals();
        if(ready&&!widgetOnly){
            try{applyTheme();openEditor(selected,true);fillSettings();renderStats()}catch{}
        }
    }
    saveError=true;
    if(!widgetOnly)msg('Změna nebyla uložena. '+e.message,true);
}
function persist(){
    invalidateTotals();
    const snapshot=clone(state),generation=writeGeneration;
    if(standalone){
        try{
            saveLocal(snapshot);
            markSaved(snapshot);
            if(!widgetOnly&&ready&&window.DochazkaNative?.widgetState){
                try{window.DochazkaNative.widgetState(JSON.stringify(widgetSnapshot()))}catch{}
            }
            saveChain=Promise.resolve();
        }catch(e){failedWrite(e);saveChain=Promise.reject(e)}
    }else{
        pendingWrites++;
        saveChain=saveChain.catch(()=>{}).then(async()=>{
            if(generation!==writeGeneration)throw Error('Předchozí zápis selhal.');
            try{await api('state',snapshot);markSaved(snapshot)}
            catch(e){writeGeneration++;failedWrite(e);throw e}
        }).finally(()=>pendingWrites--);
    }
    saveChain.catch(()=>{});
    return saveChain;
}
function validSaved(saved){
    if(!saved||saved.version!==1||!saved.records||Array.isArray(saved.records)||typeof saved.records!=='object'||!saved.sync||typeof saved.sync!=='object')throw Error('Neplatná záloha.');
    checkRules(saved.rules);
    validatePeriods(saved.rules.periods);
    for(const k of ['arrivalOffset','departureOffset'])
        if(saved.rules[k]!=null&&(!Number.isInteger(saved.rules[k])||Math.abs(saved.rules[k])>120))throw Error('Neplatná korekce.');
    if(saved.history&&!Array.isArray(saved.history))throw Error('Neplatná historie.');
    for(const [date,r] of Object.entries(saved.records)){
        if(!validDate(date)||!r||!Number.isInteger(r.rev)||r.rev<0)throw Error('Poškozené datum nebo revize.');
        if(r.day!==null)validate(r.day,date,true);
    }
    if(saved.closed!==undefined&&(!Array.isArray(saved.closed)||saved.closed.some(m=>!validDate(m+'-01'))))throw Error('Neplatné uzávěrky.');
    return saved;
}
async function recoverState(){
    let saved;
    try{
        saved=await api('state');
        if(saved===null){
            if(standalone&&localStorage.getItem(storageKey+'.bak'))throw Error('Chybí hlavní soubor.');
            return null;
        }
        return validSaved(saved);
    }catch(error){
        let backup;
        try{
            backup=validSaved(standalone?JSON.parse(localStorage.getItem(storageKey+'.bak')):await api('backup'));
        }catch{throw error}
        if(!confirm('Hlavní data nelze načíst. Obnovit poslední platnou zálohu? Poškozenou verzi uchovám zvlášť.'))throw error;
        backup.sync.auto=false;
        delete backup.sync.cursor;
        if(standalone){
            localStorage.setItem(storageKey+'.damaged.'+Date.now(),localStorage.getItem(storageKey)||'');
            localStorage.setItem(storageKey,JSON.stringify(backup));
        }else await api('recover',backup);
        recoveryNotice='Obnovena záloha. Po kontrole dat znovu zapni automatickou synchronizaci.';
        return backup;
    }
}
function restorePreview(days){
    const added=[],changed=[],removed=[];
    for(const [date,record] of Object.entries(state.records)){
        if(record.day&&!Object.hasOwn(days,date))removed.push(date);
    }
    for(const [date,d] of Object.entries(days)){
        if(!day(date))added.push(date);
        else if(!same22(day(date),d))changed.push(date);
    }
    allowDates([...removed,...added,...changed]);
    return {added,changed,removed};
}
async function reviewRestore(days){
    const {added,changed,removed}=restorePreview(days);
    const dialog=$('restoreReview');
    const text=['Přibude dnů '+added.length+' · Změní se '+changed.length+' · Smaže se '+removed.length,
        'Po synchronizaci se smazání projeví i v cloudu. Místní pracovní pravidla nahradí pravidla ze zálohy.',
        'Ke smazání\n'+(removed.sort().join(', ')||'Žádné'),
        'Upravené dny\n'+(changed.sort().join(', ')||'Žádné'),
        'Nové dny\n'+(added.sort().join(', ')||'Žádné')].join('\n\n');
    if(!dialog?.showModal)return confirm(text+'\nObnovit?');
    $('restoreDiff').textContent=text;
    dialog.returnValue='';
    return new Promise(resolve=>{
        dialog.onclose=()=>resolve(dialog.returnValue==='restore');
        dialog.showModal();
    });
}

let pollingDesktop=false;
async function pollDesktop(){
    if(pollingDesktop||locked||busy||syncing||pendingWrites||pendingCommand||dirtyEditor||!ready)return;
    pollingDesktop=true;
    try{
        const r=await api('command');
        if(r.revision&&r.revision!==desktopRevision){
            if(dirtyEditor||pendingWrites||busy||syncing)throw Error('Změna v jiném okně. Zkontroluj poslední zápis.');
            busy=true;
            try{
                const saved=await api('state');
                loadState(saved);markSaved(state);
                openEditor(selected,true);fillSettings();autoSync();
                if(state.rules.pin)setLocked(true);
            }finally{busy=false}
        }
        if(r.action){pendingCommand=r.action;consumeCommand()}
    }catch(e){msg('Docházka Windows · '+e.message,true)}
    finally{pollingDesktop=false}
}
