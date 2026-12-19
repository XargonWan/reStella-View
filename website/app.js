"use strict";
const I18N = {
  en: {slogan:"One station. One sky. One community.",onair:"On air now",next:"Up next",week:"Weekly schedule",
    localtime:"Times are shown in your local time zone (the schedule itself is published in UTC).",time:"Time",program:"Program",type:"Type",
    about:"About",aboutText:"reStella View is an open source, community-run revival of the Satellaview broadcast experience. One station, one shared schedule, for everyone.",
    copyright:"reStella View is independent from Nintendo. It distributes only metadata and authorised content; commercial ROMs and BIOS files are never provided.",
    footer:"Bringing the stars back on air.",in:"starts in",offline:"Showing fallback schedule (live schedule unavailable).",none:"Nothing scheduled.",end:"until"},
  it: {slogan:"Una stazione. Un cielo. Una community.",onair:"In onda ora",next:"A seguire",week:"Palinsesto settimanale",
    localtime:"Gli orari sono nel tuo fuso orario locale (il palinsesto è pubblicato in UTC).",time:"Ora",program:"Programma",type:"Tipo",
    about:"Info",aboutText:"reStella View è una rinascita open source e gestita dalla community dell'esperienza di trasmissione Satellaview. Una stazione, un palinsesto condiviso, per tutti.",
    copyright:"reStella View è indipendente da Nintendo. Distribuisce solo metadati e contenuti autorizzati; ROM commerciali e BIOS non vengono mai forniti.",
    footer:"Riportiamo le stelle in onda.",in:"inizia tra",offline:"Palinsesto di riserva (palinsesto live non disponibile).",none:"Nulla in programma.",end:"fino alle"},
  ja: {slogan:"ひとつの局。ひとつの空。ひとつのコミュニティ。",onair:"いま放送中",next:"つぎの番組",week:"1しゅうかんの番組表",
    localtime:"時間は、あなたの地域の時間です。（番組表は UTC で公開されます）",time:"時間",program:"番組",type:"しゅるい",
    about:"このサイトについて",aboutText:"reStella View は、サテラビューの放送をもういちど楽しむための、オープンソースのコミュニティ企画です。みんなで同じ番組を見ます。",
    copyright:"このプロジェクトは任天堂とは関係ありません。配布するのは、情報と許可された内容だけです。市販のROMやBIOSは配布しません。",
    footer:"星をもういちど、放送へ。",in:"はじまるまで",offline:"予備の番組表を表示しています。",none:"番組はありません。",end:"まで"}
};
let lang = localStorage.getItem("lang") || (navigator.language||"en").slice(0,2);
if (!I18N[lang]) lang = "en";
const $ = (id) => document.getElementById(id);
const t = (k) => I18N[lang][k] || I18N.en[k] || k;
const fmt = new Intl.DateTimeFormat(undefined, {weekday:"short", hour:"2-digit", minute:"2-digit"});
const fmtT = new Intl.DateTimeFormat(undefined, {hour:"2-digit", minute:"2-digit"});
let entries = [], offline = false, catalog = {};

function weekId(d){ // ISO week, UTC
  const x = new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate()));
  const day = x.getUTCDay() || 7; x.setUTCDate(x.getUTCDate() + 4 - day);
  const y = x.getUTCFullYear(); const w = Math.ceil(((x - Date.UTC(y,0,1))/864e5 + 1)/7);
  return `${y}-W${String(w).padStart(2,"0")}`;
}
async function getJSON(u){ const r = await fetch(u,{cache:"no-cache"}); if(!r.ok) throw new Error(u); return r.json(); }

async function load(){
  const now = new Date(), wks = [weekId(now), weekId(new Date(now.getTime()+7*864e5))];
  entries = []; offline = false;
  try {
    for (const w of wks) { try { entries.push(...(await getJSON(`api/v1/schedules/${w}.json`)).entries); } catch(e){ if (w===wks[0]) throw e; } }
  } catch(e) {
    offline = true;
    const fb = await getJSON("api/v1/schedules/fallback.json");
    const loopMs = 7*864e5, anchor = Date.parse(fb.start);
    const base = anchor + Math.floor((now - anchor)/loopMs)*loopMs;
    for (const k of [0,1]) for (const e of fb.entries)
      entries.push({...e, start:new Date(Date.parse(e.start)-anchor+base+k*loopMs).toISOString(), end:new Date(Date.parse(e.end)-anchor+base+k*loopMs).toISOString()});
  }
  render();
}
function render(){
  document.documentElement.lang = lang;
  document.querySelectorAll("[data-i18n]").forEach(el => el.textContent = t(el.dataset.i18n));
  $("lang").value = lang;
  const now = Date.now();
  const cur = entries.find(e => Date.parse(e.start) <= now && now < Date.parse(e.end));
  const nxt = entries.find(e => Date.parse(e.start) > now);
  $("now").textContent = cur ? cur.title : t("none");
  $("now-sub").textContent = cur ? `${t("end")} ${fmtT.format(new Date(cur.end))}` + (cur.event_title ? ` · ${cur.event_title}` : "") : "";
  $("next").textContent = nxt ? `${fmt.format(new Date(nxt.start))} — ${nxt.title}` : t("none");
  $("status").textContent = offline ? t("offline") : "";
  const tb = document.querySelector("#schedule tbody"); tb.textContent = "";
  for (const e of entries.filter(e => Date.parse(e.end) > now).slice(0, 120)) {
    const tr = document.createElement("tr");
    if (e === cur) tr.className = "now"; else if (e.source === "event" || e.source === "premiere") tr.className = "event";
    for (const v of [fmt.format(new Date(e.start)), e.title, e.source]) { const td = document.createElement("td"); td.textContent = v; tr.append(td); }
    tb.append(tr);
  }
  tick();
}
function tick(){
  const nxt = entries.find(e => Date.parse(e.start) > Date.now());
  if (!nxt) { $("countdown").textContent = ""; return; }
  let s = Math.max(0, Math.floor((Date.parse(nxt.start) - Date.now())/1000));
  const p = n => String(n).padStart(2,"0");
  $("countdown").textContent = `${t("in")} ${p(Math.floor(s/3600))}:${p(Math.floor(s%3600/60))}:${p(s%60)}`;
}
$("lang").addEventListener("change", e => { lang = e.target.value; localStorage.setItem("lang", lang); render(); });
setInterval(tick, 1000); setInterval(render, 60000);
load().catch(e => { $("status").textContent = String(e); });
