let syncing=false,retrySync=false;
function same22(a,b){if(a===b)return true;if(a==null||b==null||typeof a!==typeof b)return false;if(typeof a!=='object')return false;if(Array.isArray(a)!==Array.isArray(b))return false;let ka=Object.keys(a).sort(),kb=Object.keys(b).sort();return ka.length===kb.length&&ka.every((k,i)=>k===kb[i]&&same22(a[k],b[k]))}
function merge22(base,local,remote){if(same22(local,remote))return {ok:true,value:clone(local)};if(same22(base,local))return {ok:true,value:clone(remote)};if(same22(base,remote))return {ok:true,value:clone(local)};if(!base||!local||!remote||Array.isArray(base)||typeof base!=='object')return {ok:false};let out={},keys=new Set([...Object.keys(base),...Object.keys(local),...Object.keys(remote)]);for(let k of keys){let b=base[k],l=local[k],r=remote[k];if(same22(l,r)||same22(b,r)){if(l!==undefined)out[k]=clone(l)}else if(same22(b,l)){if(r!==undefined)out[k]=clone(r)}else return {ok:false}}return {ok:true,value:out}}
function logSync22(ok,message){state.sync.diag??=[];state.sync.diag.unshift({at:new Date().toISOString(),ok,message:String(message).slice(0,300)});state.sync.diag=state.sync.diag.slice(0,30)}
function reconcile22(records,remote,accepted,sent,protectedDate){let ack=new Map(accepted.map(x=>[x.date,x.rev])),sentMap=new Map(sent.map(x=>[x.date,x])),changed=false;
for(let r of remote){let l=records[r.date],tx=sentMap.get(r.date),a=ack.get(r.date);if(r.date===protectedDate){if(l&&a===r.rev&&tx){l.rev=r.rev;l.base=clone(tx.day);l.dirty=!same22(l.day,tx.day)}continue}
if(closed(r.date)&&!same22(l?.day??null,r.day)){
    l=records[r.date]??={day:null,rev:0,dirty:true};
    l.conflict={day:clone(r.day),rev:r.rev};l.dirty=true;changed=true;continue;
}
if(!l){records[r.date]={day:clone(r.day),rev:r.rev,dirty:false,base:clone(r.day)};changed=true;continue}
if(a===r.rev&&tx){if(same22(l.day,tx.day)){records[r.date]={day:clone(r.day),rev:r.rev,dirty:false,base:clone(r.day)};changed=true;continue}l.rev=r.rev;l.base=clone(r.day);l.dirty=true;delete l.conflict;changed=true;continue}
if(r.rev<l.rev)continue;
if(!l.dirty||same22(l.day,r.day)){records[r.date]={day:clone(r.day),rev:r.rev,dirty:false,base:clone(r.day)};changed=true;continue}
if(l.rev===r.rev&&!l.conflict)continue;
let m=Object.hasOwn(l,'base')?merge22(l.base,l.day,r.day):{ok:false};if(m.ok){try{if(m.value!==null)validate(m.value,r.date,true);records[r.date]={day:m.value,rev:r.rev,dirty:!same22(m.value,r.day),base:clone(r.day)};changed=true;continue}catch{}}
l.conflict={day:clone(r.day),rev:r.rev};changed=true}
return changed}
const SHARED22=['work','lunch','threshold','weekdays','holidays','start','daily','round','carry','arrivalOffset','departureOffset','vacationHours','vacationEntitlements','vacationOpening','vacationOpeningYear','periods'];
function shared22(){return Object.fromEntries(SHARED22.filter(k=>state.rules[k]!==undefined&&(k!=='periods'||state.rules.periods.length)).map(k=>[k,clone(state.rules[k])]))}
function validShared22(x){checkRules(x);if(x.periods!==undefined)validatePeriods(x.periods);if(!Array.isArray(x.weekdays)||new Set(x.weekdays).size!==x.weekdays.length||x.daily!=null&&(!Array.isArray(x.daily)||x.daily.length!==7||x.daily.some(n=>n!==null&&(!Number.isInteger(n)||n<0||n>1440)))||![0,5,10,15].includes(x.round)||typeof x.carry!=='boolean'||!Number.isFinite(x.vacationHours)||x.vacationHours<0||x.vacationHours>24000||['arrivalOffset','departureOffset'].some(k=>!Number.isInteger(x[k])||Math.abs(x[k])>120))throw Error('Neplatná cloudová pravidla');if(x.vacationOpening!==undefined&&(!Number.isInteger(x.vacationOpening)||x.vacationOpening<0||x.vacationOpening>1440000))throw Error('Neplatný zůstatek dovolené');if(x.vacationOpeningYear!==undefined&&(!Number.isInteger(x.vacationOpeningYear)||x.vacationOpeningYear<1900||x.vacationOpeningYear>2200))throw Error('Neplatný rok dovolené');if(x.vacationEntitlements!==undefined&&(!x.vacationEntitlements||Array.isArray(x.vacationEntitlements)||typeof x.vacationEntitlements!=='object'||Object.entries(x.vacationEntitlements).some(([k,v])=>!/^\d{4}$/.test(k)||!Number.isInteger(v)||v<0||v>1440000)))throw Error('Neplatný roční nárok');return Object.fromEntries(SHARED22.filter(k=>x[k]!==undefined).map(k=>[k,clone(x[k])]))}
async function rulesSync22(url,token,force){if(!state.rules.shareRules&&!force)return;let before=shared22(),base=state.sync.rulesBase;let res=await api('sync',{url,payload:{action:'rules',token}});if(!res.ok){state.sync.rulesError='Pro společná pravidla aktualizuj GAS: '+res.error;return}let cloud=res.settings;if(cloud&&(!Number.isInteger(cloud.rev)||cloud.rev<1))throw Error('Neplatná revize nastavení');let remote=cloud?validShared22(cloud.rules):null;if(state.sync.url!==url||state.sync.token!==token)return;
let local=shared22(),next;if(force==='pull'&&!remote){state.sync.rulesError='Cloud zatím nemá uložená pravidla.';return}if(force==='pull'&&remote)next=remote;else if(force==='push'||!remote)next=local;else if(!base){if(same22(local,remote))next=remote;else{state.sync.rulesError='Rozdílná pracovní pravidla. Vyber převzít nebo odeslat.';return}}else{let m=merge22(base.rules,local,remote);if(!m.ok){state.sync.rulesError='Konflikt pracovních pravidel. Vyber převzít nebo odeslat.';return}next=validShared22(m.value)}
if(!same22(local,shared22()))return;
if(!same22(next,remote)){res=await api('sync',{url,payload:{action:'rules',token,settings:{rev:cloud?.rev??0,rules:next}}});if(!res.ok||res.conflict){state.sync.rulesError='Pravidla se mezitím změnila. Opakuj synchronizaci.';return}cloud=res.settings;if(!cloud)throw Error('Chybí potvrzení pravidel');next=validShared22(cloud.rules)}
if(state.sync.url!==url||state.sync.token!==token)return;
if(!cloud){state.sync.rulesError='Cloud zatím nemá pravidla.';return}let current=shared22();state.sync.rulesBase={rev:cloud.rev,rules:clone(next)};if(same22(current,local)){
    if(state.closed?.length&&!same22(current,next)){state.sync.rulesError='Pro převzetí změněných pravidel odemkni dotčené měsíce.';delete state.sync.rulesBase;return}
    state.rules.periods=next.periods||[];for(let k of SHARED22)if(Object.hasOwn(next,k))state.rules[k]=clone(next[k]);state.sync.rulesError='';if(widgetOnly){}else if($('settings')?.hidden||force)fillSettings();else state.sync.rulesError='Cloudová pravidla byla převzata. Znovu otevři Nastavení před další úpravou.'}else state.sync.rulesError='Místní pravidla upravena během synchronizace; budou odeslána při dalším přenosu.'}
async function pairService(){if(busy||syncing||locked)return;let url=$('cfgUrl').value.trim(),token=$('cfgToken').value.trim()||(url===state.sync.url?state.sync.token:'');if(!/^https:\/\/script\.google\.com\/macros\/s\/[A-Za-z0-9_-]+\/exec$/.test(url)||token.length<32)return msg('Zadej úplnou adresu /exec a párovací kód ze setup.',true);const old=clone(state.sync);busy=true;try{msg('Ověřuji připojení…');let res=await api('sync',{url,payload:{action:'ping',token}});if(!res.ok&&res.error==='Neplatný požadavek.')res=await api('sync',{url,payload:{action:'sync',token,changes:[]}});if(!res.ok)throw Error(res.error||'Služba neodpověděla.');if(url!==old.url&&Object.keys(state.records).length&&!confirm('Připojit jinou tabulku? Místní záznamy budou připraveny k synchronizaci.'))return;if(url!==old.url)for(let r of Object.values(state.records)){r.rev=0;r.dirty=true;delete r.conflict;delete r.base}state.sync={...(url===old.url&&token===old.token?old:{}),url,token,auto:$('cfgAuto').checked,last:url===old.url?old.last:''};await persist();fillSettings();msg('Připojení ověřeno. Zařízení je spárováno.');}catch(e){msg('Párování selhalo: '+e.message,true)}finally{busy=false;syncStatus()}if(state.sync.url===url&&state.sync.token===token)autoSync()}
async function disconnectService(){if(busy||syncing||locked||!confirm('Odpojit synchronizaci? Místní i cloudové záznamy zůstanou zachovány.'))return;state.sync={url:'',token:'',auto:false,last:''};await persist();fillSettings();msg('Synchronizace odpojena.')}

let retryTimer=0,retries=0;
function autoSync(){
    if(!state.sync.auto||widgetOnly||retryTimer)return;
    clearTimeout(autoTimer);
    autoTimer=setTimeout(()=>syncNow(true),1600);
}
function retryLater(){
    if(!state.sync.auto||widgetOnly||retryTimer)return;
    const delay=Math.min(300000,5000*2**Math.min(6,retries++));
    retryTimer=setTimeout(()=>{retryTimer=0;syncNow(true)},delay);
}
function validateReply(res){
    if(!res.ok||!Array.isArray(res.records)||!Array.isArray(res.conflicts)||!Array.isArray(res.accepted))throw Error(res.error||'Neplatná odpověď GAS');
    for(const r of [...res.records,...res.conflicts]){
        if(!validDate(r.date)||!Number.isInteger(r.rev)||r.rev<0)throw Error('Neplatná cloudová data.');
        if(r.day!==null)validate(r.day,r.date,true);
    }
}
async function syncNow(auto=false,background=false){
    if(syncing){retrySync=true;return false}
    if(busy||(!background&&(!ready||locked))||saveError)return false;
    const {url,token}=state.sync;
    if(!url||!token){if(!auto)msg('Nejdříve spáruj službu v Nastavení.',true);return false}
    if(!background)flushEditor();
    syncing=true;
    if(!background)syncStatus();
    try{
        await saveChain;
        const changes=Object.entries(state.records)
            .filter(([date,r])=>r.dirty&&!r.conflict&&!(dirtyEditor&&date===selected))
            .slice(0,1000).map(([date,r])=>({date,rev:r.rev,day:clone(r.day)}));
        const res=await api('sync',{url,payload:{action:'sync',token,changes,delta:true,cursor:state.sync.cursor||0}});
        validateReply(res);
        if(state.sync.url!==url||state.sync.token!==token)return false;
        if(!background)flushEditor();
        const protectedDate=dirtyEditor?selected:null,before=clone(day(selected));
        const incoming=new Map(res.records.map(x=>[x.date,x]));
        for(const r of res.conflicts)if(!incoming.has(r.date))incoming.set(r.date,r);
        const previous=Object.fromEntries([...incoming.keys()].map(k=>[k,clone(day(k))]));
        reconcile22(state.records,[...incoming.values()],res.accepted,changes,protectedDate);
        invalidateTotals();
        for(const [date,old] of Object.entries(previous))if(!same22(old,day(date)))
            state.history.push({at:new Date().toISOString(),date,before:old,after:clone(day(date)),source:'sync'});
        state.history=state.history.slice(-1000);
        if(!protectedDate&&Number.isSafeInteger(res.cursor)&&res.cursor>=0)state.sync.cursor=res.cursor;
        state.sync.last=new Date().toLocaleString('cs-CZ');
        logSync22(true,'Potvrzeno '+res.accepted.length+' · přijato '+res.records.length);
        let rulesFailed=false;
        try{await rulesSync22(url,token)}catch(e){state.sync.rulesError=e.message;rulesFailed=true}
        await persist();
        if(!background){
            if(!dirtyEditor&&!same22(before,day(selected)))openEditor(selected,true);
            else{render();if(!dirtyEditor)drawEditor()}
            if(!auto)msg('Synchronizace dokončena. Podrobnosti jsou v Nastavení.');
        }
        clearTimeout(retryTimer);retryTimer=0;
        if(rulesFailed)retryLater();else retries=0;
        if(changes.length===1000)retrySync=true;
        return !rulesFailed;
    }catch(e){
        if(!saveError){
            logSync22(false,e.message);
            try{await persist()}catch{}
        }
        if(!auto)msg('Synchronizace selhala. '+e.message,true);
        retryLater();
        return false;
    }finally{
        syncing=false;
        if(!background)syncStatus();
        if(retrySync){retrySync=false;autoSync()}
    }
}
async function androidSync(){
    let ok=false,snapshot=null;
    try{
        const saved=await api('state');
        if(!saved || !saved.sync?.auto || !saved.sync.url || !saved.sync.token){ok=true;return}
        loadState(validSaved(saved));
        markSaved(state);
        ok=await syncNow(true,true);
        snapshot=widgetSnapshot();
        if(Object.values(state.records).some(r=>r.dirty&&!r.conflict))ok=false;
    }finally{window.DochazkaNative.done(ok,JSON.stringify(snapshot))}
}
