"use strict";
const I18N={
en:{download:"Download",dlLabel:"GET THE CLIENT",dlTitle:"Download reStella View",dlText:"The standalone client shows the schedule and takes you into the BS-X town, where the programmes on air can be received. Bring your own BIOS and ROMs: none are included.",dlWin:"64-bit, Windows 10+",dlLinux:"x86-64, chmod +x and run",dlAndroid:"arm64, experimental",dlCli:"CLI launcher",dlCliText:"Python 3.11+, for RetroXR / RetroDECK",dlAll:"All releases and checksums",dlGuide:"Setup guide",oneStation:"ONE GLOBAL STATION",broadcastService:"THE BROADCAST SERVICE",slogan:"One station. One sky. One community.",heroText:"A shared Satellaview-inspired broadcast experience, brought back to life by the community.",viewSchedule:"View the schedule",github:"Explore on GitHub",onair:"On air now",simulated:"LIVE SCHEDULE",next:"Up next",specialEvents:"Special broadcasts",specialDescription:"Community-planned broadcasts for holidays, anniversaries and themed events, shared worldwide at scheduled times.",scheduleLabel:"THE PROGRAMME",comingDays:"Coming days",localtime:"Times are shown in your local time zone. Published schedules use UTC.",today:"Today",nextDay:"Next day",aboutLabel:"ABOUT THE PROJECT",about:"Bringing the stars back on air.",aboutText:"reStella View is an open source community revival. One schedule shared worldwide, generated each week with special community events.",copyright:"Independent from Nintendo. No commercial ROMs or proprietary BIOS files are distributed. Programmes are matched against files you already own, by hash.",scheduleApi:"Schedule API",catalogApi:"Content catalogue",contribute:"Contribute on GitHub",footer:"Bringing the stars back on air.",startsIn:"Starts in",endsAt:"Ends at",noBroadcast:"No broadcast scheduled",noEvents:"No special events in the coming days.",noDay:"No programmes are available for this day.",fallback:"Displaying a fallback demonstration schedule.",unavailable:"Schedule currently unavailable.",event:"Special event",premiere:"Premiere",replay:"Replay",automatic:"Automatic",dayToday:"Today"},
it:{download:"Scarica",dlLabel:"SCARICA IL CLIENT",dlTitle:"Scarica reStella View",dlText:"Il client mostra il palinsesto e ti porta nella città BS-X, dove ricevi i programmi in onda. BIOS e ROM le metti tu: non sono incluse.",dlWin:"64 bit, Windows 10+",dlLinux:"x86-64, chmod +x ed esegui",dlAndroid:"arm64, sperimentale",dlCli:"Launcher CLI",dlCliText:"Python 3.11+, per RetroXR / RetroDECK",dlAll:"Tutte le release e i checksum",dlGuide:"Guida all'installazione",oneStation:"UNA SOLA STAZIONE GLOBALE",broadcastService:"IL SERVIZIO DI TRASMISSIONE",slogan:"Una stazione. Un cielo. Una community.",heroText:"L'esperienza delle trasmissioni Satellaview torna a vivere grazie alla community.",viewSchedule:"Guarda il palinsesto",github:"Scopri su GitHub",onair:"In onda ora",simulated:"PALINSESTO LIVE",next:"A seguire",specialEvents:"Eventi speciali",specialDescription:"Trasmissioni organizzate dalla community per festività, anniversari ed eventi a tema, da vivere insieme in tutto il mondo agli orari previsti.",scheduleLabel:"IL PALINSESTO",comingDays:"I prossimi giorni",localtime:"Orari nel tuo fuso locale. I palinsesti sono pubblicati in UTC.",today:"Oggi",nextDay:"Giorno successivo",aboutLabel:"IL PROGETTO",about:"Riportiamo le stelle in onda.",aboutText:"reStella View è una rinascita open source gestita dalla community. Un palinsesto mondiale, generato ogni settimana con eventi speciali condivisi.",copyright:"Indipendente da Nintendo. Nessuna ROM commerciale o BIOS proprietario viene distribuito. I programmi vengono abbinati ai file che possiedi già, tramite hash.",scheduleApi:"API palinsesto",catalogApi:"Catalogo",contribute:"Contribuisci su GitHub",footer:"Riportiamo le stelle in onda.",startsIn:"Inizia tra",endsAt:"Termina alle",noBroadcast:"Nessuna trasmissione",noEvents:"Nessun evento speciale nei prossimi giorni.",noDay:"Nessun programma disponibile per questo giorno.",fallback:"È visualizzato il palinsesto dimostrativo di riserva.",unavailable:"Palinsesto non disponibile.",event:"Evento speciale",premiere:"Anteprima",replay:"Replica",automatic:"Automatico",dayToday:"Oggi"},
ja:{download:"ダウンロード",dlLabel:"クライアント入手",dlTitle:"reStella View をダウンロード",dlText:"番組表を表示し、BS-Xの街で放送中の番組を受信できるクライアントです。BIOSとROMはご自身で用意してください(同梱しません)。",dlWin:"64ビット、Windows 10以降",dlLinux:"x86-64、chmod +x して実行",dlAndroid:"arm64(試験版)",dlCli:"CLIランチャー",dlCliText:"Python 3.11以降、RetroXR / RetroDECK用",dlAll:"すべてのリリースとチェックサム",dlGuide:"セットアップガイド",oneStation:"世界にひとつの放送局",broadcastService:"放送サービス",slogan:"ひとつの局。ひとつの空。ひとつのコミュニティ。",heroText:"サテラビューの放送を、みんなでもう一度楽しもう。",viewSchedule:"番組表を見る",github:"GitHub で見る",onair:"いま放送中",simulated:"番組表",next:"つぎの番組",specialEvents:"とくべつな番組",specialDescription:"祝日や記念日などに合わせて、みんなで楽しむ特別な放送です。世界中で同じ時間に楽しめます。",scheduleLabel:"番組表",comingDays:"これからの番組",localtime:"時間はあなたの地域の時間です。番組表は UTC で公開しています。",today:"今日",nextDay:"つぎの日",aboutLabel:"プロジェクトについて",about:"星をもういちど、放送へ。",aboutText:"reStella View は、みんなで同じ番組を見るオープンソースの企画です。番組表は毎週、自動で作られます。",copyright:"任天堂とは関係ありません。市販の ROM や BIOS は配布しません。番組は、あなたが持っているファイルとハッシュで照合します。",scheduleApi:"番組表 API",catalogApi:"番組データ",contribute:"GitHub で参加",footer:"星をもういちど、放送へ。",startsIn:"はじまるまで",endsAt:"おわり",noBroadcast:"番組はありません",noEvents:"この先のとくべつな番組はありません。",noDay:"この日の番組はありません。",fallback:"予備のデモ番組表を表示しています。",unavailable:"番組表を読みこめません。",event:"とくべつな番組",premiere:"初放送",replay:"再放送",automatic:"自動",dayToday:"今日"}
};
const $=id=>document.getElementById(id);
let lang=localStorage.getItem("restella-language")||(navigator.language||"en").slice(0,2);if(!I18N[lang])lang="en";
let stationSlots=[],entries=[],events=[],fallback=false,dayOffset=0,loadError=false;
const t=k=>I18N[lang][k]||I18N.en[k]||k;
const fmt=(d,opts)=>new Intl.DateTimeFormat(lang==="ja"?"ja-JP":lang==="it"?"it-IT":"en-GB",opts).format(d);
const weekday=d=>fmt(d,{weekday:"short"});
const time=d=>fmt(d,{hour:"2-digit",minute:"2-digit"});
const dateLabel=d=>fmt(d,{weekday:"long",day:"numeric",month:"long"});
function localMidnight(d){return new Date(d.getFullYear(),d.getMonth(),d.getDate());}
function dayFromOffset(n){const x=localMidnight(new Date());x.setDate(x.getDate()+n);return x;}
function weekId(d){const x=new Date(Date.UTC(d.getUTCFullYear(),d.getUTCMonth(),d.getUTCDate()));const day=x.getUTCDay()||7;x.setUTCDate(x.getUTCDate()+4-day);const y=x.getUTCFullYear();return y+"-W"+String(Math.ceil(((x-Date.UTC(y,0,1))/864e5+1)/7)).padStart(2,"0");}
async function getJSON(url){const r=await fetch(url,{cache:"no-cache"});if(!r.ok)throw Error("HTTP "+r.status);return r.json();}
function canonicalize(items){const seen=new Set();return items.filter(e=>{if(!e||!e.start||!e.end||!e.title||!Number.isFinite(Date.parse(e.start))||!Number.isFinite(Date.parse(e.end)))return false;const k=e.id||e.start+"|"+e.content_id;if(seen.has(k))return false;seen.add(k);return true;}).sort((a,b)=>Date.parse(a.start)-Date.parse(b.start));}
let scheduleVariant=localStorage.getItem("restella-schedule")==="jp"?"jp":"world",loadGeneration=0;
function updateScheduleTabs(){document.querySelectorAll("[data-variant]").forEach(b=>b.setAttribute("aria-pressed",String(b.dataset.variant===scheduleVariant)));}
document.querySelectorAll("[data-variant]").forEach(b=>b.addEventListener("click",()=>{if(scheduleVariant===b.dataset.variant)return;scheduleVariant=b.dataset.variant;localStorage.setItem("restella-schedule",scheduleVariant);dayOffset=0;epgFollow=true;$("slot-filter").value="";entries=[];events=[];render();load();}));
async function load(){
  const generation=++loadGeneration,base="api/v1/schedules/"+scheduleVariant+"/";updateScheduleTabs();
  try{const station=await getJSON("api/v1/station.json");stationSlots=station.slots||[];}catch{} const today=new Date(),weeks=new Set();for(let i=0;i<9;i++){weeks.add(weekId(dayFromOffset(i)));}
  const fetched=await Promise.all([...weeks].map(async w=>{try{return (await getJSON(base+w+".json")).entries||[]}catch{return []}}));
  if(generation!==loadGeneration)return;
  entries=canonicalize(fetched.flat());fallback=false;loadError=false;
  if(!entries.length){
    try{const fb=await getJSON(base+"fallback.json");if(generation!==loadGeneration)return;const anchor=Date.parse(fb.start),period=7*864e5,base=anchor+Math.floor((Date.now()-anchor)/period)*period;entries=canonicalize([-1,0,1,2].flatMap(k=>fb.entries.map(e=>({...e,start:new Date(Date.parse(e.start)-anchor+base+k*period).toISOString(),end:new Date(Date.parse(e.end)-anchor+base+k*period).toISOString()}))));fallback=true;}catch{loadError=true;}
  }
  if(generation!==loadGeneration)return;
  events=entries.filter(e=>e.source==="event"||e.source==="premiere");
  render();
}
function render(){
  document.documentElement.lang=lang;
  document.querySelectorAll("[data-i18n]").forEach(el=>{el.textContent=t(el.dataset.i18n)});
  $("lang").value=lang;
  renderLive();
  $("status").textContent=loadError?t("unavailable"):fallback?t("fallback"):"";
  renderEvents();renderDays();const filter=$("slot-filter");const selected=filter.value;filter.replaceChildren(new Option(lang==="it"?"Tutti gli edifici":lang==="ja"?"すべての建物":"All buildings",""));for(const slot of [...new Set(entries.filter(isProgramme).map(e=>e.slot).filter(Boolean))])filter.add(new Option(slot.replace(/_/g," "),slot));filter.value=selected;renderSchedule();tick();
}
function renderEvents(){
  const box=$("events"),panel=$("special-broadcasts");box.replaceChildren();
  const groups=[],last=new Map();
  for(const e of [...events].sort((a,b)=>Date.parse(a.start)-Date.parse(b.start))){
    const key=JSON.stringify([e.slot||"broadcast_station",e.source,e.event_id||e.event_title||"",e.content_id||e.title]);
    const prev=last.get(key);
    if(prev&&Date.parse(prev.end)===Date.parse(e.start)){prev.end=e.end;prev.parts.push(e);}
    else{const group={start:e.start,end:e.end,parts:[e]};groups.push(group);last.set(key,group);}
  }
  const upcoming=groups.filter(g=>Date.parse(g.end)>Date.now()).slice(0,6);panel.hidden=!upcoming.length;
  for(const g of upcoming){const e=g.parts[0],start=new Date(g.start),end=new Date(g.end),item=document.createElement("div");item.className="event-item";const top=document.createElement("span");top.textContent=dateLabel(start)+" · "+time(start)+" – "+(start.toDateString()===end.toDateString()?"":dateLabel(end)+" · ")+time(end);const strong=document.createElement("strong");strong.textContent=e.event_title||e.title;const sub=document.createElement("span");sub.append(document.createTextNode((e.slot||"broadcast_station").replace(/_/g," ")+" · "));for(const [i,p] of [...new Map(g.parts.map(p=>[p.content_id,p])).values()].entries()){if(i)sub.append(document.createTextNode(" · "));const link=document.createElement("a");link.href=gameUrl(p);link.textContent=p.title;sub.append(link);}item.append(top,strong,sub);box.append(item);}
}

function renderDays(){
  const wrap=$("day-selector");wrap.replaceChildren();
  for(let i=0;i<7;i++){const d=dayFromOffset(i),button=document.createElement("button");button.type="button";button.className="day-button";button.setAttribute("aria-pressed",i===dayOffset?"true":"false");const day=document.createElement("span");day.textContent=i===0?t("dayToday"):weekday(d);const number=document.createElement("strong");number.textContent=d.getDate();button.append(day,number);button.addEventListener("click",()=>{dayOffset=i;renderDays();renderSchedule();});wrap.append(button);}
}
let epgScale=1800,epgFollow=true,epgDayKey="",epgScrollTarget=0;
function isProgramme(e){return e.source!=="filler"&&e.content_id!=="station_interlude";}
function gameUrl(e){return "games/"+encodeURIComponent(e.content_id)+"/";}
function renderSchedule(){
  const begin=dayFromOffset(dayOffset),end=dayFromOffset(dayOffset+1),list=$("schedule-list"),lo=+begin,hi=+end,span=hi-lo,previous=list.scrollLeft;
  list.replaceChildren();$("day-heading").textContent=dateLabel(begin);
  const slot=$("slot-filter").value,items=entries.filter(e=>isProgramme(e)&&(!slot||e.slot===slot)&&Date.parse(e.end)>lo&&Date.parse(e.start)<hi);
  if(!items.length){epgDayKey=begin.toDateString();return;}
  const grid=document.createElement("div");grid.className="epg-grid";grid.style.setProperty("--timeline-width",span/3600000*epgScale+"px");grid.style.setProperty("--grid-step",epgScale/6+"px");
  const ruler=document.createElement("div");ruler.className="epg-ruler";
  for(let ms=lo;ms<hi;ms+=600000){const mark=document.createElement("span");mark.style.left=(ms-lo)/span*100+"%";mark.textContent=time(new Date(ms));ruler.append(mark);}
  const corner=document.createElement("div");corner.className="epg-label epg-corner";corner.textContent="BS-X";grid.append(corner,ruler);
  const slots=[...new Set(items.map(e=>e.slot||"broadcast_station"))];
  for(const name of slots){
    const label=document.createElement("div");label.className="epg-label";label.textContent=name.replace(/_/g," ");const lane=document.createElement("div");lane.className="epg-lane";
    for(const e of items.filter(e=>(e.slot||"broadcast_station")===name)){
      const a=Math.max(lo,Date.parse(e.start)),b=Math.min(hi,Date.parse(e.end)),block=document.createElement("button");block.type="button";block.className="epg-block "+(e.source==="event"||e.source==="premiere"?"special":e.source==="replay"?"replay":"regular")+(Date.parse(e.start)<=Date.now()&&Date.now()<Date.parse(e.end)?" current":"");block.dataset.start=e.start;block.dataset.end=e.end;block.style.left=(a-lo)/span*100+"%";block.style.width=(b-a)/span*100+"%";
      const title=document.createElement("strong");title.textContent=e.title;const hours=document.createElement("span");hours.textContent=time(new Date(e.start))+" – "+time(new Date(e.end));block.title=e.title+" | "+hours.textContent;block.setAttribute("aria-label",block.title);const clip=document.createElement("div");clip.className="epg-clip-label";clip.append(title,hours);block.append(clip);block.addEventListener("click",()=>{location.href=gameUrl(e);});lane.append(block);
    }
    if(Date.now()>=lo&&Date.now()<hi){const marker=document.createElement("div");marker.className="epg-now";marker.style.left=(Date.now()-lo)/span*100+"%";lane.append(marker);}
    grid.append(label,lane);
  }
  list.append(grid);list.scrollLeft=previous;
  if(list.dataset.day!==String(dayOffset)){list.scrollLeft=0;list.dataset.day=String(dayOffset);epgFollow=dayOffset===0;}epgDayKey=begin.toDateString();updateTimeline();
}
function renderLive(){
 const root=$("live-buildings");root.replaceChildren();const slots=new Map(stationSlots.map(s=>[s.id,s.name||s.id]));for(const e of entries.filter(isProgramme)){const id=e.slot||"broadcast_station";if(!slots.has(id))slots.set(id,id.replace(/_/g," "));}
 for(const [id,name] of slots){const row=document.createElement("article");row.className="live-building";row.dataset.slot=id;const label=document.createElement("strong");label.className="building-name";label.textContent=name;const current=document.createElement("div");current.className="building-current";const sub=document.createElement("div");sub.className="building-sub";const track=document.createElement("div");track.className="progress-track";const fill=document.createElement("div");fill.className="progress-fill";track.append(fill);const next=document.createElement("div");next.className="building-next";row.append(label,current,sub,track,next);root.append(row);}
 updateLive();
}
function updateLive(){
 const now=Date.now();for(const row of $("live-buildings").children){const items=entries.filter(e=>isProgramme(e)&&(e.slot||"broadcast_station")===row.dataset.slot),cur=items.find(e=>Date.parse(e.start)<=now&&now<Date.parse(e.end)),next=items.find(e=>Date.parse(e.start)>now);row.hidden=!cur;const current=row.querySelector(".building-current");if(cur){if(current.dataset.content!==cur.content_id){const link=document.createElement("a");link.href=gameUrl(cur);link.textContent=cur.title;current.replaceChildren(link);current.dataset.content=cur.content_id;}}else{current.textContent="";delete current.dataset.content;}row.querySelector(".building-sub").textContent=cur?time(new Date(cur.start))+" – "+time(new Date(cur.end)):"";row.querySelector(".progress-fill").style.width=cur?Math.max(0,Math.min(100,(now-Date.parse(cur.start))/(Date.parse(cur.end)-Date.parse(cur.start))*100))+"%":"0%";row.querySelector(".building-next").textContent=next?t("next")+": "+time(new Date(next.start))+" · "+next.title:"";}
}
function positionClipLabels(){
 const list=$("schedule-list"),grid=list.querySelector(".epg-grid");if(!grid)return;
 const left=list.getBoundingClientRect().left+grid.querySelector(".epg-label").offsetWidth;
 const right=list.getBoundingClientRect().left+list.clientWidth;
 for(const block of grid.querySelectorAll(".epg-block")){
   const label=block.querySelector(".epg-clip-label");if(!label)continue;
   const rect=block.getBoundingClientRect(),offset=Math.max(0,left-rect.left);
   label.style.transform="translateX("+offset+"px)";
   label.style.width=Math.max(0,Math.min(rect.right,right)-Math.max(rect.left,left)-18)+"px";
 }
}
$("schedule-list").addEventListener("scroll",positionClipLabels,{passive:true});
window.addEventListener("resize",positionClipLabels);
function updateTimeline(){
 const list=$("schedule-list"),grid=list.querySelector(".epg-grid"),now=Date.now(),lo=+dayFromOffset(dayOffset),hi=+dayFromOffset(dayOffset+1);
 $("epg-live").setAttribute("aria-pressed",String(epgFollow&&dayOffset===0));
 if(!grid)return;
 const active=now>=lo&&now<hi;
 for(const lane of grid.querySelectorAll(".epg-lane")){let marker=lane.querySelector(".epg-now");if(active&&!marker){marker=document.createElement("div");marker.className="epg-now";lane.append(marker);}if(marker){marker.hidden=!active;marker.style.left=(now-lo)/(hi-lo)*100+"%";}}
 for(const block of grid.querySelectorAll(".epg-block"))block.classList.toggle("current",Date.parse(block.dataset.start)<=now&&now<Date.parse(block.dataset.end));
 if(epgFollow&&dayOffset===0&&active){const label=grid.querySelector(".epg-label").offsetWidth;const target=Math.max(0,(now-lo)/3600000*epgScale-(list.clientWidth-label)*.25);epgScrollTarget=Math.min(target,list.scrollWidth-list.clientWidth);list.scrollLeft=epgScrollTarget;}positionClipLabels();
}
function tick(){updateLive();if(dayOffset===0&&epgDayKey!==dayFromOffset(0).toDateString()){renderDays();renderSchedule();}else updateTimeline();}
$("epg-live").addEventListener("click",()=>{dayOffset=0;epgFollow=true;renderDays();renderSchedule();});
$("epg-zoom").addEventListener("change",e=>{const list=$("schedule-list"),old=epgScale,position=list.scrollLeft;epgScale=Number(e.target.value);renderSchedule();if(!epgFollow)list.scrollLeft=position*epgScale/old;});
const pauseTimeline=()=>{epgFollow=false;$("epg-live").setAttribute("aria-pressed","false");};
$("schedule-list").addEventListener("wheel",pauseTimeline,{passive:true});
$("schedule-list").addEventListener("touchstart",pauseTimeline,{passive:true});
$("schedule-list").addEventListener("pointerdown",pauseTimeline);
$("schedule-list").addEventListener("keydown",pauseTimeline);
$("lang").addEventListener("change",e=>{lang=e.target.value;localStorage.setItem("restella-language",lang);render();});
$("slot-filter").addEventListener("change",renderSchedule);
$("today").addEventListener("click",()=>{dayOffset=0;renderDays();renderSchedule();});
$("next-day").addEventListener("click",()=>{dayOffset=(dayOffset+1)%7;renderDays();renderSchedule();});
setInterval(tick,1000);setInterval(render,60000);setInterval(load,15*60000);
load().catch(()=>{loadError=true;render();});

(function(){var ua=navigator.userAgent||"",os=/Android/i.test(ua)?"android":/Windows/i.test(ua)?"windows":/Linux|X11/i.test(ua)?"linux":"";if(!os)return;var c=document.querySelector('.dl-card[data-os="'+os+'"]');if(c)c.classList.add("mine")})();
