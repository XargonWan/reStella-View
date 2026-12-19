"use strict";
const I18N={
en:{download:"Download",dlLabel:"GET THE CLIENT",dlTitle:"Download reStella View",dlText:"The standalone client shows the schedule around the emulator. Bring your own BIOS and ROMs: none are included.",dlWin:"64-bit, Windows 10+",dlLinux:"x86-64, chmod +x and run",dlAndroid:"arm64, experimental",dlCli:"CLI launcher",dlCliText:"Python 3.11+, for RetroXR / RetroDECK",dlAll:"All releases and checksums",dlGuide:"Setup guide",oneStation:"ONE GLOBAL STATION",broadcastService:"THE BROADCAST SERVICE",slogan:"One station. One sky. One community.",heroText:"A shared Satellaview-inspired broadcast experience, brought back to life by the community.",viewSchedule:"View the schedule",github:"Explore on GitHub",onair:"On air now",simulated:"LIVE SCHEDULE",next:"Up next",specialEvents:"Special broadcasts",scheduleLabel:"THE PROGRAMME",comingDays:"Coming days",localtime:"Times are shown in your local time zone. Published schedules use UTC.",today:"Today",nextDay:"Next day",aboutLabel:"ABOUT THE PROJECT",about:"Bringing the stars back on air.",aboutText:"reStella View is an open source community revival. One schedule shared worldwide, generated each week with special community events.",copyright:"Independent from Nintendo. No commercial ROMs or proprietary BIOS files are distributed. Programmes are matched against files you already own, by hash.",scheduleApi:"Schedule API",catalogApi:"Content catalogue",contribute:"Contribute on GitHub",footer:"Bringing the stars back on air.",startsIn:"Starts in",endsAt:"Ends at",noBroadcast:"No broadcast scheduled",noEvents:"No special events in the coming days.",noDay:"No programmes are available for this day.",fallback:"Displaying a fallback demonstration schedule.",unavailable:"Schedule currently unavailable.",event:"Special event",premiere:"Premiere",replay:"Replay",automatic:"Automatic",dayToday:"Today"},
it:{download:"Scarica",dlLabel:"SCARICA IL CLIENT",dlTitle:"Scarica reStella View",dlText:"Il client mostra il palinsesto attorno all'emulatore. BIOS e ROM le metti tu: non sono incluse.",dlWin:"64 bit, Windows 10+",dlLinux:"x86-64, chmod +x ed esegui",dlAndroid:"arm64, sperimentale",dlCli:"Launcher CLI",dlCliText:"Python 3.11+, per RetroXR / RetroDECK",dlAll:"Tutte le release e i checksum",dlGuide:"Guida all'installazione",oneStation:"UNA SOLA STAZIONE GLOBALE",broadcastService:"IL SERVIZIO DI TRASMISSIONE",slogan:"Una stazione. Un cielo. Una community.",heroText:"L'esperienza delle trasmissioni Satellaview torna a vivere grazie alla community.",viewSchedule:"Guarda il palinsesto",github:"Scopri su GitHub",onair:"In onda ora",simulated:"PALINSESTO LIVE",next:"A seguire",specialEvents:"Eventi speciali",scheduleLabel:"IL PALINSESTO",comingDays:"I prossimi giorni",localtime:"Orari nel tuo fuso locale. I palinsesti sono pubblicati in UTC.",today:"Oggi",nextDay:"Giorno successivo",aboutLabel:"IL PROGETTO",about:"Riportiamo le stelle in onda.",aboutText:"reStella View è una rinascita open source gestita dalla community. Un palinsesto mondiale, generato ogni settimana con eventi speciali condivisi.",copyright:"Indipendente da Nintendo. Nessuna ROM commerciale o BIOS proprietario viene distribuito. I programmi vengono abbinati ai file che possiedi già, tramite hash.",scheduleApi:"API palinsesto",catalogApi:"Catalogo",contribute:"Contribuisci su GitHub",footer:"Riportiamo le stelle in onda.",startsIn:"Inizia tra",endsAt:"Termina alle",noBroadcast:"Nessuna trasmissione",noEvents:"Nessun evento speciale nei prossimi giorni.",noDay:"Nessun programma disponibile per questo giorno.",fallback:"È visualizzato il palinsesto dimostrativo di riserva.",unavailable:"Palinsesto non disponibile.",event:"Evento speciale",premiere:"Anteprima",replay:"Replica",automatic:"Automatico",dayToday:"Oggi"},
ja:{download:"ダウンロード",dlLabel:"クライアント入手",dlTitle:"reStella View をダウンロード",dlText:"エミュレータの周りに番組表を表示するクライアントです。BIOSとROMはご自身で用意してください(同梱しません)。",dlWin:"64ビット、Windows 10以降",dlLinux:"x86-64、chmod +x して実行",dlAndroid:"arm64(試験版)",dlCli:"CLIランチャー",dlCliText:"Python 3.11以降、RetroXR / RetroDECK用",dlAll:"すべてのリリースとチェックサム",dlGuide:"セットアップガイド",oneStation:"世界にひとつの放送局",broadcastService:"放送サービス",slogan:"ひとつの局。ひとつの空。ひとつのコミュニティ。",heroText:"サテラビューの放送を、みんなでもう一度楽しもう。",viewSchedule:"番組表を見る",github:"GitHub で見る",onair:"いま放送中",simulated:"番組表",next:"つぎの番組",specialEvents:"とくべつな番組",scheduleLabel:"番組表",comingDays:"これからの番組",localtime:"時間はあなたの地域の時間です。番組表は UTC で公開しています。",today:"今日",nextDay:"つぎの日",aboutLabel:"プロジェクトについて",about:"星をもういちど、放送へ。",aboutText:"reStella View は、みんなで同じ番組を見るオープンソースの企画です。番組表は毎週、自動で作られます。",copyright:"任天堂とは関係ありません。市販の ROM や BIOS は配布しません。番組は、あなたが持っているファイルとハッシュで照合します。",scheduleApi:"番組表 API",catalogApi:"番組データ",contribute:"GitHub で参加",footer:"星をもういちど、放送へ。",startsIn:"はじまるまで",endsAt:"おわり",noBroadcast:"番組はありません",noEvents:"この先のとくべつな番組はありません。",noDay:"この日の番組はありません。",fallback:"予備のデモ番組表を表示しています。",unavailable:"番組表を読みこめません。",event:"とくべつな番組",premiere:"初放送",replay:"再放送",automatic:"自動",dayToday:"今日"}
};
const $=id=>document.getElementById(id);
let lang=localStorage.getItem("restella-language")||(navigator.language||"en").slice(0,2);if(!I18N[lang])lang="en";
let entries=[],events=[],fallback=false,dayOffset=0,loadError=false;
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
async function load(){
  const today=new Date(),weeks=new Set();for(let i=0;i<9;i++){weeks.add(weekId(dayFromOffset(i)));}
  const fetched=await Promise.all([...weeks].map(async w=>{try{return (await getJSON("api/v1/schedules/"+w+".json")).entries||[]}catch{return []}}));
  entries=canonicalize(fetched.flat());fallback=false;loadError=false;
  if(!entries.length){
    try{const fb=await getJSON("api/v1/schedules/fallback.json");const anchor=Date.parse(fb.start),period=7*864e5,base=anchor+Math.floor((Date.now()-anchor)/period)*period;entries=canonicalize([-1,0,1,2].flatMap(k=>fb.entries.map(e=>({...e,start:new Date(Date.parse(e.start)-anchor+base+k*period).toISOString(),end:new Date(Date.parse(e.end)-anchor+base+k*period).toISOString()}))));fallback=true;}catch{loadError=true;}
  }
  events=entries.filter(e=>e.source==="event"||e.source==="premiere").filter(e=>Date.parse(e.end)>Date.now()).slice(0,6);
  render();
}
function render(){
  document.documentElement.lang=lang;
  document.querySelectorAll("[data-i18n]").forEach(el=>{el.textContent=t(el.dataset.i18n)});
  $("lang").value=lang;
  const now=Date.now(),cur=entries.find(e=>Date.parse(e.start)<=now&&now<Date.parse(e.end)),next=entries.find(e=>Date.parse(e.start)>now);
  $("now").textContent=cur?cur.title:t("noBroadcast");
  $("now-sub").textContent=cur?t("endsAt")+" "+time(new Date(cur.end))+(cur.event_title?" · "+cur.event_title:""):"";
  $("next").textContent=next?time(new Date(next.start))+" · "+next.title:t("noBroadcast");
  $("progress").style.width=cur?Math.max(0,Math.min(100,(now-Date.parse(cur.start))/(Date.parse(cur.end)-Date.parse(cur.start))*100))+"%":"0%";
  $("status").textContent=loadError?t("unavailable"):fallback?t("fallback"):"";
  renderEvents();renderDays();const filter=$("slot-filter");const selected=filter.value;filter.replaceChildren(new Option(lang==="it"?"Tutti gli edifici":lang==="ja"?"すべての建物":"All buildings",""));for(const slot of [...new Set(entries.map(e=>e.slot).filter(Boolean))])filter.add(new Option(slot.replace(/_/g," "),slot));filter.value=selected;renderSchedule();tick();
}
function renderEvents(){
  const box=$("events");box.replaceChildren();
  if(!events.length){const p=document.createElement("p");p.className="muted";p.textContent=t("noEvents");box.append(p);return;}
  for(const e of events){const item=document.createElement("div");item.className="event-item";const top=document.createElement("span");top.textContent=dateLabel(new Date(e.start))+" · "+time(new Date(e.start));const strong=document.createElement("strong");strong.textContent=e.event_title||e.title;const sub=document.createElement("span");sub.textContent=e.event_title?e.title:t(e.source==="premiere"?"premiere":"event");item.append(top,strong,sub);box.append(item);}
}
function renderDays(){
  const wrap=$("day-selector");wrap.replaceChildren();
  for(let i=0;i<7;i++){const d=dayFromOffset(i),button=document.createElement("button");button.type="button";button.className="day-button";button.setAttribute("aria-pressed",i===dayOffset?"true":"false");const day=document.createElement("span");day.textContent=i===0?t("dayToday"):weekday(d);const number=document.createElement("strong");number.textContent=d.getDate();button.append(day,number);button.addEventListener("click",()=>{dayOffset=i;renderDays();renderSchedule();});wrap.append(button);}
}
function renderSchedule(){
  const begin=dayFromOffset(dayOffset),end=dayFromOffset(dayOffset+1),list=$("schedule-list");list.replaceChildren();$("day-heading").textContent=dateLabel(begin);
  const slot=$("slot-filter").value;const items=entries.filter(e=>(!slot||e.slot===slot)&&Date.parse(e.end)>begin.getTime()&&Date.parse(e.start)<end.getTime());
  if(!items.length){const p=document.createElement("p");p.className="empty";p.textContent=t("noDay");list.append(p);return;}
  const now=Date.now();
  for(const e of items){const isEvent=e.source==="event"||e.source==="premiere";const item=document.createElement("div");item.className="programme"+(isEvent?" event":"")+(Date.parse(e.start)<=now&&Date.parse(e.end)>now?" current":"");
    const hh=document.createElement("div");hh.className="programme-time";hh.textContent=time(new Date(Math.max(Date.parse(e.start),begin.getTime())))+"–"+time(new Date(Math.min(Date.parse(e.end),end.getTime())));const body=document.createElement("div");const title=document.createElement("div");title.className="programme-title";title.textContent=e.title;const meta=document.createElement("div");meta.className="programme-meta";meta.textContent=(e.slot?"["+String(e.slot).replace(/_/g," ")+"] ":"")+(e.event_title?e.event_title+" · ":"")+"";body.append(title,meta);const tag=document.createElement("span");tag.className="programme-type";tag.textContent=isEvent?t(e.source==="premiere"?"premiere":"event"):e.category||t("automatic");item.append(hh,body,tag);list.append(item);}
}
function tick(){const now=Date.now(),next=entries.find(e=>Date.parse(e.start)>now),cur=entries.find(e=>Date.parse(e.start)<=now&&now<Date.parse(e.end));if(next){const s=Math.max(0,Math.floor((Date.parse(next.start)-now)/1000)),p=n=>String(n).padStart(2,"0");$("countdown").textContent=t("startsIn")+" "+p(Math.floor(s/3600))+":"+p(Math.floor(s%3600/60))+":"+p(s%60);}else $("countdown").textContent="";$("progress").style.width=cur?Math.max(0,Math.min(100,(now-Date.parse(cur.start))/(Date.parse(cur.end)-Date.parse(cur.start))*100))+"%":"0%";}
$("lang").addEventListener("change",e=>{lang=e.target.value;localStorage.setItem("restella-language",lang);render();});
$("slot-filter").addEventListener("change",renderSchedule);
$("today").addEventListener("click",()=>{dayOffset=0;renderDays();renderSchedule();});
$("next-day").addEventListener("click",()=>{dayOffset=(dayOffset+1)%7;renderDays();renderSchedule();});
setInterval(tick,1000);setInterval(render,60000);setInterval(load,15*60000);
load().catch(()=>{loadError=true;render();});

(function(){var ua=navigator.userAgent||"",os=/Android/i.test(ua)?"android":/Windows/i.test(ua)?"windows":/Linux|X11/i.test(ua)?"linux":"";if(!os)return;var c=document.querySelector('.dl-card[data-os="'+os+'"]');if(c)c.classList.add("mine")})();
