'use strict';
const fs=require('node:fs'),vm=require('node:vm'),assert=require('node:assert/strict');
const js=fs.readFileSync('app.js','utf8'),gas=fs.readFileSync('Code.gs','utf8');
let now=Date.parse('2026-12-17T07:00:00'),db=new Map(),fail=false;
class Clock extends Date{
    constructor(...args){super(...(args.length?args:[now]))}
    static now(){return now}
}
function page(native){
    const c=vm.createContext({location:{protocol:'https:',hostname:'kamdar-dochazka.local',pathname:'/widget.html'},
        Date:Clock,window:{DochazkaNative:native},localStorage:{
            getItem:k=>db.get(k)??null,
            setItem:(k,v)=>{if(fail&&k==='dochazka-v2')throw Error('quota');db.set(k,v)}
        },confirm:()=>true,console,setTimeout:()=>0,clearTimeout:()=>{}});
    vm.runInContext(js,c);
    return code=>vm.runInContext(code,c);
}
const run=page(),day='2026-12-17';
run('migrate();markSaved(state);saveLocal(state)');
const read=()=>JSON.parse(db.get('dochazka-v2'));
function tap(a,time,undo=''){
    now=Date.parse(day+'T'+time);
    return page()('androidWidgetPunch("'+a+'",Date.now(),"'+undo+'")');
}
assert.ok(tap('arrival','07:00').ok);
assert.ok(tap('pause','11:30').snapshot.onBreak);
assert.ok(tap('resume','12:00').ok);
const last=tap('departure','15:30');
assert.ok(last.ok);
assert.deepEqual(read().records[day].day.intervals,[{start:415,end:690},{start:720,end:935}]);
assert.ok(!tap('undo','15:31','bad').ok);
assert.ok(tap('undo','15:31',last.snapshot.undoId).ok);
assert.equal(read().records[day].day.intervals.at(-1).end,null);
assert.ok(!tap('undo','15:32',last.snapshot.undoId).ok);
assert.ok(run("newer22('v2.4.0-test.10','2.4.0-test.9')"));
assert.ok(run("newer22('v2.4.0','2.4.0-test.10')"));
assert.ok(!run("newer22('v2.4.0-test.11','2.4.0')"));
run("state.rules=datedRules(state.rules,{...state.rules,work:420},'2026-12-18');validatePeriods(state.rules.periods)");
assert.equal(run("target('2026-12-17')"),480);
assert.equal(run("target('2026-12-18')"),420);
run("setDay('2026-12-17',empty())");
assert.equal(run('restorePreview({}).removed[0]'),day);
run("state.closed=['2026-12']");
assert.throws(()=>run('restorePreview({})'),/uzavřený/);
assert.throws(()=>run("setDay('2026-12-18',null)"),/uzavřený/);
run("state.closed=[];state.rules.carry=true;invalidateTotals();let oldTotal=carryBefore('2027-01');setDay('2026-12-15',{...empty(),credit:60})");
assert.equal(run("carryBefore('2027-01')-oldTotal"),60);
const rows=[['Datum','Revize','Smazáno','Data JSON (neměnit)','Stav','Intervaly','Poznámka']];
const sh={getRange:(row,col,n,width)=>({
    getDisplayValues:()=>Array.from({length:n},(_,i)=>Array.from({length:width},(_,j)=>String(rows[row-1+i]?.[col-1+j]??''))),
    setValues:v=>v.forEach((v,i)=>{rows[row-1+i]=v})
}),getLastRow:()=>rows.length,getMaxRows:()=>1000};
const server=vm.createContext({
    PropertiesService:{getScriptProperties:()=>({getProperty:k=>k==='SYNC_TOKEN'?'secret':'id'})},
    SpreadsheetApp:{openById:()=>({getSheetByName:()=>sh}),flush:()=>{}},
    LockService:{getScriptLock:()=>({waitLock:()=>{},hasLock:()=>true,releaseLock:()=>{}})},
    ContentService:{MimeType:{JSON:'JSON'},createTextOutput:t=>({setMimeType:()=>t})}
});
vm.runInContext(gas,server);
const post=p=>JSON.parse(server.doPost({postData:{contents:JSON.stringify(p)}}));
const sync=(changes,cursor=0)=>post({token:'secret',action:'sync',delta:true,cursor,changes});
const record={date:day,day:run('empty()'),rev:0};
assert.equal(server.validRules_(run('shared22()')),true);
assert.equal(sync([{...record,day:{...record.day,lunch:15}}]).ok,false);
const first=sync([record,{...record,date:'2026-12-16'}]);
assert.equal(first.records.length,2);
assert.equal(sync([],first.cursor).records.length,0);
const changed=sync([{...record,day:null,rev:1}],first.cursor);
assert.equal(changed.records.length,1);
assert.equal(changed.records[0].day,null);
assert.equal(sync([],first.cursor).records.length,1);
assert.equal(sync([record],changed.cursor).conflicts.length,1);
assert.equal(sync([],999).records.length,2);
assert.equal(post({token:'secret',action:'sync',changes:[]}).records.length,2);
(async()=>{
    run('markSaved(state);state.rules.work=30');
    fail=true;
    await assert.rejects(run('persist()'));
    assert.equal(run('state.rules.work'),420);
    fail=false;
    db.set('dochazka-v2','{damaged');
    assert.equal((await run('recoverState()')).sync.auto,false);
    assert.ok([...db.keys()].some(k=>k.includes('.damaged.')));
    let data=read();
    data.sync={auto:true,url:'https://script.google.com/macros/s/test/exec',token:'secret'};
    data.records={};db.set('dochazka-v2',JSON.stringify(data));
    let finished=false;
    const bg=page({
        request:(id,method,payload)=>{
            const res=post(JSON.parse(payload).payload);
            bg('window.dochazkaNativeResult('+JSON.stringify(id)+','+JSON.stringify(JSON.stringify(res))+',null)');
        },
        done:(ok,snapshot)=>{finished=ok;assert.equal(JSON.parse(snapshot).auto,true)}
    });
    await bg('androidSync()');
    assert.equal(finished,true);
    assert.equal(read().sync.cursor,changed.cursor);
    assert.equal(read().records[day].day,null);
    console.log('2.4 OK – widget, zálohy, uzávěrky, verze, historické fondy, GAS a synchronizace na pozadí.');
})().catch(e=>{console.error(e);process.exit(1)});
