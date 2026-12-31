function easter(y){let a=y%19,b=Math.floor(y/100),c=y%100,d=Math.floor(b/4),e=b%4,f=Math.floor((b+8)/25),g=Math.floor((b-f+1)/3),h=(19*a+b-d-g+15)%30,i=Math.floor(c/4),k=c%4,l=(32+2*e+2*i-h-k)%7,m=Math.floor((a+11*h+22*l)/451),v=h+l-7*m+114;return `${y}-${pad(Math.floor(v/31))}-${pad(v%31+1)}`}
const fixed={'01-01':'Nový rok','05-01':'Svátek práce','05-08':'Den vítězství','07-05':'Cyril a Metoděj','07-06':'Jan Hus','09-28':'Den české státnosti','10-28':'Vznik Československa','11-17':'Den boje za svobodu a demokracii','12-24':'Štědrý den','12-25':'1. svátek vánoční','12-26':'2. svátek vánoční'};
function holiday(s){let e=easter(+s.slice(0,4));return fixed[s.slice(5)]||(s===plus(e,-2)?'Velký pátek':s===plus(e,1)?'Velikonoční pondělí':'')}
function target(s,d,r=state.rules){r=effective(s,r);return d?.target??(s>=r.start&&r.weekdays.includes(dt(s).getDay())&&!(r.holidays&&holiday(s))?(r.daily?.[dt(s).getDay()]??r.work):0)}
function calc(s,d,r=state.rules,now=minute(),current=today()){r=effective(s,r);let fund=target(s,d,r),raw=0,gap=0,open=false,invalid=false;let ints=d?.intervals||[];for(let i=0;i<ints.length;i++){let x=ints[i],end=x.end;if(end===null){open=true;if(s!==current){invalid=true;end=x.start}else end=Math.max(x.start,now)}if(i)gap+=Math.max(0,x.start-ints[i-1].end);raw+=Math.max(0,end-x.start)}let custom=d?.lunchTotal!=null,meal=custom?d.lunchTotal:r.lunch,inGap=Math.min(gap,custom?gap:(d?.lunch??gap),meal),deduct=(custom||raw>r.threshold)?Math.min(raw,Math.max(0,meal-inGap)):0,extra=Math.min(Math.max(0,raw-deduct),d?.extraBreak??0),work=roundWork(raw-deduct-extra,r.round),credit=d?.credit??(['vacation','sick','comp','doctor','trip','training','home'].includes(d?.status)?Math.max(0,fund-work):0);return {fund,raw,gap,inGap,deduct,extra,work,credit,net:work+credit,balance:work+credit-fund,open,invalid}}
function finishAt(s,d,goal,r=state.rules,now=minute()){if(!d?.intervals.length||s!==today())return null;let x=d.intervals.at(-1);if(x.end!==null)return null;for(let t=now;t<=1440;t++){if(calc(s,d,r,t,s).net>=goal)return t}return 1441}
function validDate(s){return typeof s==='string'&&/^\d{4}-\d{2}-\d{2}$/.test(s)&&iso(dt(s))===s}
function validate(d,s,allowOldOpen=false){if(!d||!Object.hasOwn(labels,d.status)||typeof d.note!=='string'||d.note.length>2000||!Array.isArray(d.intervals)||d.intervals.length>48)throw Error('Neplatný záznam.');for(let k of ['lunch','credit','target'])if(d[k]!==null&&(!Number.isInteger(d[k])||d[k]<0||d[k]>1440))throw Error('Minuty musí být celé číslo 0–1440.');for(let k of ['lunchTotal','extraBreak'])if(d[k]!=null&&(!Number.isInteger(d[k])||d[k]<0||d[k]>1440))throw Error('Přestávka musí být 0–1440 minut.');let last=-1;for(let [i,x] of d.intervals.entries()){if(!Number.isInteger(x.start)||x.start<0||x.start>=1440||x.start<last)throw Error('Intervaly musí být chronologické a nesmí se překrývat.');if(x.end===null){if(i!==d.intervals.length-1||!allowOldOpen&&s!==today())throw Error('Neuzavřený interval je možný pouze jako poslední u dneška.');last=1440}else{if(!Number.isInteger(x.end)||x.end<=x.start||x.end>1440)throw Error('Odchod musí být později než příchod.');last=x.end}}let gaps=d.intervals.slice(1).reduce((a,x,i)=>a+x.start-d.intervals[i].end,0);if(d.lunchTotal==null&&d.lunch!==null&&d.lunch>gaps)throw Error('Minuty oběda v mezerách nesmí překročit celkovou délku mezer.');return d}
function punchMinute(n,departing,r=state.rules){return Math.max(0,Math.min(1440,n+(departing?(r.departureOffset??5):(r.arrivalOffset??-5))))}
function monthDates(m){let y=+m.slice(0,4),mo=+m.slice(5,7),n=new Date(y,mo,0).getDate();return Array.from({length:n},(_,i)=>m+'-'+pad(i+1))}
function summary(m){let dates=monthDates(m),rows=[],bal=carryBefore(m),work=0,credit=0,due=0,total=0,missing=0;for(let s of dates){let d=day(s),c=calc(s,d),future=s>today();total+=c.fund;if(!future){bal+=c.balance;work+=c.work;credit+=c.credit;due+=c.fund;if(s<today()&&c.fund>0&&!d)missing++}rows.push({s,d,c,future,running:bal})}return {rows,bal,work,credit,due,total,missing}}
function roundWork(n,step=0){return [5,10,15].includes(step)?Math.round(n/step)*step:n}
function latestOpen(records,s){return Object.keys(records).filter(k=>k<=s&&records[k]?.day?.intervals?.at(-1)?.end===null).sort().at(-1)}
function splitOpen(records,from,to,end){let changes={},first=clone(records[from].day),last=first.intervals.at(-1);if(from===to){if(end<=last.start)throw Error('Odchod musí být později než příchod.');last.end=end;changes[from]=first;return changes}last.end=1440;changes[from]=first;for(let s=plus(from,1);s<=to;s=plus(s,1)){let d=clone(records[s]?.day||empty()),n=s===to?end:1440;if(n===0)continue;if(d.intervals.length)throw Error('Noční směna se překrývá s již evidovaným dnem '+s);d.intervals=[{start:0,end:n}];changes[s]=d;}return changes}
function punchPlan(records,s,n,r){r=effective(s,r);let from=latestOpen(records,s), departing=!!from, t=n+(departing?(r.departureOffset??5):(r.arrivalOffset??-5)),date=s;while(t<0){t+=1440;date=plus(date,-1)}while(t>=1440){t-=1440;date=plus(date,1)}if(!departing&&date>s)throw Error("Korekce posouvá příchod na zítřek.");if(departing){if(from<plus(s,-1))throw Error('Starší neuzavřený interval oprav v historii.');if(date<from)throw Error('Odchod před příchodem.');return {action:'departure',days:splitOpen(records,from,date,t)}}let d=clone(records[date]?.day||empty()),last=d.intervals.at(-1);if(last&&last.end===null)throw Error('Předchozí příchod není uzavřen.');if(last)t=Math.max(t,last.end);if(t>=1440)throw Error('Dnešní intervaly již končí o půlnoci.');if(date<s){let nd=clone(records[s]?.day||empty());if(nd.intervals.length)throw Error('Noční směna se překrývá s již evidovaným dneškem.');d.intervals.push({start:t,end:1440});nd.intervals=[{start:0,end:null}];return {action:'arrival',days:{[date]:d,[s]:nd}}}d.intervals.push({start:t,end:null});return {action:'arrival',days:{[date]:d}}}

// Rules in a period contain only calculation inputs. UI preferences remain local.
const datedFields=['work','lunch','threshold','weekdays','holidays','daily','round','arrivalOffset','departureOffset'];
function datedPart(r){return Object.fromEntries(datedFields.map(k=>[k,clone(r[k]??null)]))}
function effective(date,r=state.rules){
    if(!r.periods?.length)return r;
    const period=r.periods.find(p=>date<p.until);
    return period?{...r,...period.values}:r;
}
function validatePeriods(list=[]){
    if(!Array.isArray(list)||list.length>500)throw Error('Neplatný počet období.');
    let last='';
    for(const period of list){
        if(!validDate(period.until)||period.until<=last)throw Error('Neplatné datum účinnosti.');
        const v=period.values;
        if(!v||!same22(Object.keys(v).sort(),datedFields.slice().sort()))throw Error('Neplatné historické údaje.');
        validShared22({...v,start:'2000-01-01',carry:false,vacationHours:0});
        last=period.until;
    }
}
function datedRules(old,next,from){
    if(same22(datedPart(old),datedPart(next)))return next;
    if(!from)throw Error('Zadej datum účinnosti.');
    if(state.closed?.some(m=>m>=from.slice(0,7)))throw Error('Účinnost zasahuje do uzavřeného měsíce.');
    if(!validDate(from))throw Error('Neplatné datum účinnosti.');
    const periods=(old.periods||[]).filter(p=>p.until<from);
    periods.push({until:from,values:datedPart(effective(plus(from,-1),old))});
    validatePeriods(periods);
    return {...next,periods};
}
function closed(s){return state.closed?.includes(s.slice(0,7))}
function allowDates(dates){
    const denied=dates.find(closed);
    if(denied)throw Error('Měsíc '+denied.slice(0,7)+' je uzavřený. Nejdřív ho odemkni.');
}
let cachedCarry=new Map(),cacheDate='';
function invalidateTotals(){cachedCarry.clear()}
function carryBefore(m,records=state.records,r=state.rules){
    if(!r.carry||m+'-01'<=r.start)return 0;
    const now=today(),cache=records===state.records&&r===state.rules&&m<=now.slice(0,7);
    if(now!==cacheDate){invalidateTotals();cacheDate=now}
    if(cache&&cachedCarry.has(m))return cachedCarry.get(m);
    let bal=0,start=r.start;
    if(cache)for(const [key,value] of cachedCarry){
        if(key<m&&key+'-01'>start){start=key+'-01';bal=value}
    }
    for(let s=start;s<m+'-01'&&s<=now;s=plus(s,1)){
        if(!validDate(s))break;
        if(cache&&s.endsWith('-01'))cachedCarry.set(s.slice(0,7),bal);
        bal+=calc(s,records[s]?.day,r,s===now?minute():0,now).balance;
    }
    if(cache)cachedCarry.set(m,bal);
    return bal;
}
