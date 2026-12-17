/** Docházka 2.2 – vložte do Apps Scriptu připojeného k tabulce. */
const TAB = 'Dochazka_sync';
const HEADER = ['Datum','Revize','Smazáno','Data JSON (neměnit)','Stav','Intervaly','Poznámka'];
function setup() {
  const ss = SpreadsheetApp.getActiveSpreadsheet();
  if (!ss) throw new Error('Otevřete Apps Script z Google tabulky.');
  const props = PropertiesService.getScriptProperties();
  props.setProperty('SPREADSHEET_ID',ss.getId());
  let secret = props.getProperty('SYNC_TOKEN');
  if (!secret) { secret = Utilities.getUuid().replace(/-/g,'') + Utilities.getUuid().replace(/-/g,''); props.setProperty('SYNC_TOKEN',secret); }
  sheet_();
  Logger.log('Párovací kód: ' + secret);
}
function sheet_(){
  const id=PropertiesService.getScriptProperties().getProperty('SPREADSHEET_ID');
  if(!id) throw new Error('Nejdříve spusťte setup.');
  const ss=SpreadsheetApp.openById(id); let sh=ss.getSheetByName(TAB);
  if(!sh){sh=ss.insertSheet(TAB);sh.getRange(1,1,1,HEADER.length).setValues([HEADER]);sh.setFrozenRows(1);sh.getRange('A:A').setNumberFormat('@');sh.getRange('D:G').setNumberFormat('@');sh.getRange(1,1,1,HEADER.length).setFontWeight('bold').setBackground('#dbeafe');sh.setColumnWidth(1,115);sh.setColumnWidth(4,300);sh.setColumnWidth(6,250);sh.setColumnWidth(7,300);}
  if(sh.getRange(1,1,1,4).getDisplayValues()[0].join('|')!==HEADER.slice(0,4).join('|')) throw new Error('Neplatná hlavička synchronizačního listu.');
  return sh;
}
function out_(obj){return ContentService.createTextOutput(JSON.stringify(obj)).setMimeType(ContentService.MimeType.JSON);}
function doGet(){return out_({ok:false,error:'Použijte aplikaci a autentizovaný POST.'});}
function valid_(d){
  if(d===null)return true;
  if(!d||!Array.isArray(d.intervals)||d.intervals.length>48||!['work','vacation','sick','comp','unpaid','other','doctor','trip','training','home'].includes(d.status)||typeof d.note!=='string'||d.note.length>2000||!(d.lunch===null||Number.isInteger(d.lunch)&&d.lunch>=0&&d.lunch<=1440)||!(d.credit===null||Number.isInteger(d.credit)&&d.credit>=0&&d.credit<=1440)||!(d.target===null||Number.isInteger(d.target)&&d.target>=0&&d.target<=1440))return false;
  for(const k of ['lunchTotal','extraBreak'])if(d[k]!=null&&(!Number.isInteger(d[k])||d[k]<0||d[k]>1440))return false;
  let prev=-1;for(let i=0;i<d.intervals.length;i++){let x=d.intervals[i];if(!x||!Number.isInteger(x.start)||x.start<0||x.start>=1440||x.start<prev||!(x.end===null&&i===d.intervals.length-1||Number.isInteger(x.end)&&x.end>x.start&&x.end<=1440))return false;prev=x.end===null?1440:x.end;}return true;
}
function dateOK_(s){if(typeof s!=='string'||!/^\d{4}-\d{2}-\d{2}$/.test(s))return false;let d=new Date(s+'T00:00:00Z');return !isNaN(d)&&d.toISOString().slice(0,10)===s;}
function safe_(s){return /^[=+\-@\t\r]/.test(s)?"'"+s:s;}
function hm_(n){return String(Math.floor(n/60)).padStart(2,'0')+':'+String(n%60).padStart(2,'0');}
function doPost(e){
  let lock;
  try{
    const p=JSON.parse(e.postData.contents); const secret=PropertiesService.getScriptProperties().getProperty('SYNC_TOKEN');
    if(!secret||typeof p.token!=='string'||p.token!==secret)return out_({ok:false,error:'Neplatný synchronizační klíč.'});
    if(p.action==='ping'){sheet_();return out_({ok:true,version:'2.2.0'});}
    if(p.action==='rules'){
      lock=LockService.getScriptLock();lock.waitLock(25000);
      const props=PropertiesService.getScriptProperties(),stored=props.getProperty('ATTENDANCE_RULES_V22');
      let old=stored?JSON.parse(stored):null;
      if(p.settings===undefined)return out_({ok:true,settings:old});
      if(!p.settings||!Number.isInteger(p.settings.rev)||p.settings.rev<0||!validRules_(p.settings.rules))return out_({ok:false,error:'Neplatná pracovní pravidla.'});
      if(p.settings.rev!==(old?old.rev:0))return out_({ok:true,conflict:true,settings:old});
      const next={rev:p.settings.rev+1,rules:p.settings.rules};const json=JSON.stringify(next);
      if(Utilities.newBlob(json).getBytes().length>8000)return out_({ok:false,error:'Pravidla jsou příliš velká.'});
      props.setProperty('ATTENDANCE_RULES_V22',json);return out_({ok:true,settings:next});
    }
    if(p.action!=='sync'||!Array.isArray(p.changes)||p.changes.length>1000)return out_({ok:false,error:'Neplatný požadavek.'});
    const seen=new Set();for(const c of p.changes){if(!dateOK_(c.date)||!Number.isInteger(c.rev)||c.rev<0||!valid_(c.day)||seen.has(c.date))throw new Error('Neplatný záznam.');seen.add(c.date);}
    lock=LockService.getScriptLock();lock.waitLock(25000);const sh=sheet_();const n=sh.getLastRow(); const map=new Map();
    if(n>1){const rows=sh.getRange(2,1,n-1,4).getDisplayValues();rows.forEach((v,i)=>{const date=v[0];if(!date)return;const rev=Number(v[1]),day=JSON.parse(v[3]);if(!dateOK_(date)||!Number.isInteger(rev)||rev<1||!valid_(day)||map.has(date))throw new Error('Poškozený nebo duplicitní řádek: '+date);map.set(date,{date,rev,day,row:i+2});});}
    const conflicts=[],accepted=[], updates=[], inserts=[];
    for(const c of p.changes){const old=map.get(c.date),rev=old?old.rev:0;
      if(old&&JSON.stringify(old.day)===JSON.stringify(c.day)){accepted.push({date:c.date,rev});continue;}
      if(rev!==c.rev){conflicts.push({date:c.date,rev,day:old?old.day:null});continue;}
      const x={date:c.date,rev:rev+1,day:c.day,row:old?old.row:n+1+inserts.length}; const d=c.day;
      const values=[c.date,x.rev,d===null?'ANO':'NE',JSON.stringify(d),d?d.status:'',d?d.intervals.map(t=>hm_(t.start)+'–'+(t.end===null?'…':hm_(t.end))).join('; '):'',d?safe_(d.note):''];
      if(old)updates.push({row:x.row,values});else inserts.push(values);map.set(c.date,x);accepted.push({date:c.date,rev:x.rev});
    }
    for(const u of updates)sh.getRange(u.row,1,1,HEADER.length).setValues([u.values]);
    if(inserts.length){const end=n+inserts.length;if(end>sh.getMaxRows())sh.insertRowsAfter(sh.getMaxRows(),end-sh.getMaxRows());sh.getRange(n+1,1,inserts.length,HEADER.length).setValues(inserts);}
    SpreadsheetApp.flush();return out_({ok:true,accepted,conflicts,records:Array.from(map.values()).map(({date,rev,day})=>({date,rev,day}))});
  }catch(err){return out_({ok:false,error:String(err.message||err)});}finally{if(lock&&lock.hasLock())lock.releaseLock();}
}

function validRules_(r){
 const keys=['work','lunch','threshold','weekdays','holidays','start','daily','round','carry','arrivalOffset','departureOffset','vacationHours','vacationEntitlements','vacationOpening','vacationOpeningYear'];
 if(!r||Array.isArray(r)||typeof r!=='object'||Object.keys(r).some(k=>!keys.includes(k)))return false;
 const int=(v,a,b)=>Number.isInteger(v)&&v>=a&&v<=b;
 if(!int(r.work,1,1440)||!int(r.lunch,0,240)||!int(r.threshold,0,1440)||!dateOK_(r.start)||!Array.isArray(r.weekdays)||!r.weekdays.length||r.weekdays.length>7||new Set(r.weekdays).size!==r.weekdays.length||r.weekdays.some(x=>!int(x,0,6))||typeof r.holidays!=='boolean'||typeof r.carry!=='boolean'||![0,5,10,15].includes(r.round)||!int(r.arrivalOffset,-120,120)||!int(r.departureOffset,-120,120)||typeof r.vacationHours!=='number'||!Number.isFinite(r.vacationHours)||r.vacationHours<0||r.vacationHours>24000)return false;
 if(r.daily!=null&&(!Array.isArray(r.daily)||r.daily.length!==7||r.daily.some(n=>n!==null&&!int(n,0,1440))))return false;
 if(r.vacationOpening!==undefined&&!int(r.vacationOpening,0,1440000))return false;
 if(r.vacationOpeningYear!==undefined&&!int(r.vacationOpeningYear,1900,2200))return false;
 if(r.vacationEntitlements!==undefined&&(!r.vacationEntitlements||Array.isArray(r.vacationEntitlements)||typeof r.vacationEntitlements!=='object'||Object.entries(r.vacationEntitlements).some(([k,v])=>!/^\d{4}$/.test(k)||!int(v,0,1440000))))return false;
 return true;
}
