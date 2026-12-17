'use strict';
const assert=require('node:assert/strict'),vm=require('node:vm'),fs=require('node:fs');
global.location={protocol:'https:',hostname:'test',pathname:'/'};
const a=require('./app.js'),date='2026-12-17',r={...a.defaults().rules,start:'2026-01-01',round:0,carry:false,arrivalOffset:-5,departureOffset:5,daily:null,vacationHours:160,vacationOpeningYear:2026,vacationOpening:480,vacationEntitlements:{2026:9600,2027:12000}};
const d={...a.empty(),intervals:[{start:420,end:930}]};
let count=0;const eq=(a,b)=>{assert.equal(a,b);count++};
for(const [day,work,breaks] of [[d,480,30],[{...d,lunchTotal:60},450,60],[{...d,extraBreak:20},460,50],[{...d,lunchTotal:30,extraBreak:60},420,90],[{...d,lunchTotal:0},510,0],[{...d,intervals:[{start:420,end:690},{start:735,end:930}]},465,45],[{...d,intervals:[{start:420,end:690},{start:735,end:930}],lunchTotal:60,extraBreak:20},430,80]]){const c=a.calc(date,day,r);eq(c.work,work);eq(c.gap+c.deduct+c.extra,breaks);a.validate(day,date,true)}
assert.throws(()=>a.validate({...d,extraBreak:-1},date,true));count++;assert.throws(()=>a.validate({...d,lunchTotal:1441},date,true));count++;
const local={...d,note:'místní'},remote={...d,extraBreak:20};let merged=a.merge22(d,local,remote);eq(merged.ok,true);eq(merged.value.note,'místní');eq(merged.value.extraBreak,20);eq(a.merge22(d,local,{...d,note:'cloud'}).ok,false);eq(a.merge22(d,null,remote).ok,false);
let records={[date]:{day:local,rev:1,dirty:true,base:d}};
a.reconcile22(records,[{date,rev:2,day:remote}],[],[],null);eq(records[date].day.note,'místní');eq(records[date].day.extraBreak,20);eq(records[date].dirty,true);eq(records[date].rev,2);
records={[date]:{day:{...local,extraBreak:25},rev:1,dirty:true,base:d}};
a.reconcile22(records,[{date,rev:2,day:local}],[{date,rev:2}],[{date,rev:1,day:local}],null);eq(records[date].day.extraBreak,25);eq(records[date].dirty,true);eq(records[date].rev,2);eq(records[date].base.note,'místní');
records={[date]:{day:local,rev:1,dirty:true,base:d}};a.reconcile22(records,[{date,rev:2,day:{...d,note:'jiné'}}],[],[],null);eq(records[date].conflict.rev,2);eq(records[date].day.note,'místní');
records={'2026-12-14':{day:{...a.empty(),status:'vacation'}},'2027-01-04':{day:{...a.empty(),status:'vacation'}}};
let v=a.vacation22(2027,r,records,'2026-12-31');eq(v.carry,9600);eq(v.entitlement,12000);eq(v.used,0);eq(v.planned,480);eq(v.remaining,21600);eq(v.unplanned,21120);
const shared=a.validShared22({...r,pin:{secret:'x'},wifiSSID:'private'});eq(shared.pin,undefined);eq(shared.wifiSSID,undefined);assert.throws(()=>a.validShared22({...r,arrivalOffset:121}));count++;
// GAS rules CAS, authorization and exclusion of local secrets.
let properties=new Map([['SYNC_TOKEN','secret']]);const ctx=vm.createContext({PropertiesService:{getScriptProperties:()=>({getProperty:k=>properties.get(k)||null,setProperty:(k,v)=>properties.set(k,v)})},Utilities:{newBlob:s=>({getBytes:()=>Buffer.from(s)})},LockService:{getScriptLock:()=>({waitLock:()=>{},hasLock:()=>true,releaseLock:()=>{}})},ContentService:{MimeType:{JSON:'JSON'},createTextOutput:t=>({setMimeType:()=>t})}});
vm.runInContext(fs.readFileSync('Code.gs','utf8'),ctx);
const request=(settings,token='secret')=>JSON.parse(ctx.doPost({postData:{contents:JSON.stringify({action:'rules',token,...(settings===undefined?{}:{settings})})}}));
eq(request().settings,null);eq(request({rev:0,rules:shared},'bad').ok,false);eq(request({rev:0,rules:{...shared,pin:'secret'}}).ok,false);eq(request({rev:0,rules:shared}).settings.rev,1);eq(request({rev:0,rules:shared}).conflict,true);eq(request().settings.rules.work,480);eq(request({rev:1,rules:{...shared,work:510}}).settings.rev,2);eq(request().settings.rules.work,510);
console.log(count+' kontrol 2.2 prošlo: přestávky, souběžné změny, konflikty, dovolená, bezpečná pravidla GAS.');
