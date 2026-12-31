'use strict';
// Each cold tap runs a new copy of the bundled script, with only storage shared.
const fs=require('node:fs'),vm=require('node:vm'),assert=require('node:assert/strict');
const script=fs.readFileSync('app.js','utf8'),key='dochazka-v2',storage=new Map();
let now,full=false,count=0;
class Clock extends Date {
    constructor(...args){super(...(args.length?args:[now]))}
    static now(){return now}
}
function page(){
    const ctx=vm.createContext({
        Date:Clock,window:{},location:{hostname:'kamdar-dochazka.local',protocol:'https:',pathname:'/widget.html'},
        localStorage:{getItem:k=>storage.get(k)??null,setItem:(k,v)=>{
            if(full&&k===key)throw Object.assign(Error(),{name:'QuotaExceededError'});
            storage.set(k,v);
        }}
    });
    vm.runInContext(script,ctx);
    return code=>vm.runInContext(code,ctx);
}
function tap(action,time) {
    now=+new Date(time);
    return page()('androidWidgetPunch('+JSON.stringify(action)+',Date.now())');
}
function eq(a,b){assert.deepEqual(a,b);count++}
const read=()=>JSON.parse(storage.get(key)),write=data=>storage.set(key,JSON.stringify(data));
const date='2026-12-17',next='2026-12-18';
eq(tap('arrival',date+'T07:00').ok,undefined);
const initial=page()('defaults()');
initial.rules.start=date;
initial.rules.arrivalOffset=-7;
initial.rules.departureOffset=9;
write(initial);
let result=tap('arrival',date+'T07:00');
eq(result.ok,true);
eq(result.snapshot.active,true);
eq(result.snapshot.raw,7);
eq(read().records[date].day.intervals,[{start:413,end:null}]);
eq(read().records[date].dirty,true);
eq(read().history.length,1);
eq(tap('arrival',date+'T07:00').ok,undefined);
eq(read().history.length,1);
result=tap('departure',date+'T15:14');
eq(result.ok,true);
eq(result.snapshot.active,false);
eq(result.snapshot.worked,'08:00');
eq(read().records[date].day.intervals,[{start:413,end:923}]);
eq(read().undo.before[date].intervals[0].end,null);
eq(JSON.parse(storage.get(key+'.bak')).history.length,1);
eq(tap('departure',date+'T15:15').ok,undefined);
eq(tap('arrival',date+'T15:30').ok,true);
eq(read().records[date].day.intervals.length,2);
eq(tap('departure',next+'T00:01').ok,true);
eq(read().records[date].day.intervals[1].end,1440);
eq(read().records[next].day.intervals,[{start:0,end:10}]);
eq(tap('arrival','2026-12-21T07:00').ok,true);
eq(tap('departure','2026-12-23T09:00').ok,undefined);
write(initial);
full=true;
eq(tap('arrival',date+'T09:00').ok,undefined);
eq(read().records,{});
full=false;
initial.rules.pin={hash:'test'};
write(initial);
eq(tap('arrival',date+'T09:00').snapshot.locked,true);
eq(read().records,{});
initial.rules.pin=null;
initial.records[date]={rev:3,day:null,conflict:{rev:4,day:null}};
write(initial);
eq(tap('arrival',date+'T09:00').ok,undefined);
eq(read().records[date].rev,3);
storage.set(key,'invalid');
eq(tap('arrival',date+'T09:00').ok,undefined);
eq(storage.get(key),'invalid');
console.log(count+' kontrol zápisu z widgetu prošlo v simulovaném úložišti.');
