package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1404 — Constellation Guide</title>
<style>
:root{--acc:#a78bfa}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 10% -10%,#a78bfa33,transparent),radial-gradient(800px 520px at 110% 110%,#a78bfa22,transparent),#070b14;color:#eef4ff}
.wrap{max-width:1160px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbeafe;font-weight:700;cursor:pointer}
.pill button.on{background:var(--acc);color:#0b1020}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#b9c7de;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);margin-top:18px}
.hero{border-radius:999px 999px 28px 28px;text-align:center;padding:34px 22px 10px}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(260px,1fr));gap:16px}
.big{font-size:clamp(44px,8vw,76px);font-weight:900;color:var(--acc);line-height:1}
.row{display:flex;flex-wrap:wrap;gap:8px 14px;justify-content:space-between;align-items:center;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px}
.bar{height:10px;border-radius:99px;background:rgba(255,255,255,.15);margin-top:8px;overflow:hidden;flex:1 1 140px}
.bar i{display:block;height:100%;background:linear-gradient(90deg,var(--acc),#fff)}
label{display:block;margin-top:12px;color:#c9d6ee;font-size:14px}
input,select,textarea{width:100%;margin-top:6px;border-radius:14px;border:1px solid rgba(255,255,255,.22);background:#0b1220;color:#eef4ff;padding:11px 13px;font-size:16px}
textarea{min-height:150px;font-family:monospace;font-size:13px}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:var(--acc);color:#0b1020;cursor:pointer;margin-top:16px}
.note{color:#9fb2cf;font-size:14px;line-height:1.55;margin-top:16px}
.chip{border:1px solid var(--acc);color:var(--acc);border-radius:999px;padding:3px 12px;font-size:13px;font-weight:700}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1404</strong><span class="chip" data-i18n="badge"></span></div>
<nav class="pill"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card hero"><svg viewBox="0 0 600 190" style="width:100%;max-width:640px" aria-hidden="true"><path d="M40 180 A260 160 0 0 1 560 180" fill="none" stroke="#a78bfa" stroke-width="2" opacity=".7"/><path d="M110 180 A190 115 0 0 1 490 180" fill="none" stroke="#a78bfa" stroke-width="1.5" opacity=".45"/><path d="M190 180 A110 70 0 0 1 410 180" fill="none" stroke="#a78bfa" stroke-width="1.5" opacity=".3"/><polyline points="150,140 220,90 300,60 380,95 450,130" fill="none" stroke="#fff" stroke-width="2"/><g fill="#fff"><circle cx="150" cy="140" r="5"/><circle cx="220" cy="90" r="4"/><circle cx="300" cy="60" r="6" fill="#a78bfa"/><circle cx="380" cy="95" r="4"/><circle cx="450" cy="130" r="5"/><circle cx="90" cy="90" r="2.5"/><circle cx="510" cy="80" r="2.5"/><circle cx="260" cy="130" r="2.5"/><circle cx="350" cy="150" r="2.5"/></g><line x1="20" y1="180" x2="580" y2="180" stroke="#a78bfa" stroke-width="3"/></svg><div class="big" id="heroValue">–</div><p class="note" data-i18n="heroLabel"></p></section>
<div class="grid">
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p><label><span data-i18n="f_hemisphere"></span><select id="in_hemisphere"><option value="south" data-i18n="opt_south"></option><option value="north" data-i18n="opt_north"></option></select></label><label><span data-i18n="f_month"></span><input id="in_month" type="number" step="1" value="12"></label><label><span data-i18n="f_hour"></span><input id="in_hour" type="number" step="0.5" value="22"></label><label><span data-i18n="f_latitude"></span><input id="in_latitude" type="number" step="0.1" value="-23.5"></label>
<button class="btn" id="run" data-i18n="run"></button><p id="msg" class="note"></p></section>
<section class="card"><h2 data-i18n="results"></h2><div id="rows"></div></section>
</div>
<p class="note" data-i18n="limits"></p></div>
<script id="i18n-data" type="application/json">{"en": {"badge": "star-map dome", "title": "Constellation Guide", "subtitle": "A seasonal star-map dome: tell it your hemisphere, month and hour and it ranks the constellations standing over your horizon, with altitude and rising/culminating/setting notes. Local and private.", "heroLabel": "constellations well placed in this sky", "try": "Find your constellations", "tryhint": "Choose hemisphere, month, local hour and latitude; the dome recomputes locally.", "run": "Scan the dome", "results": "Ranked constellations", "limits": "Honest limits: a simplified sky model (approximate local sidereal time, no refraction, no light-pollution or Moon glare). Great for planning a night out; for precise pointing use a full planetarium.", "ok": "Sky updated.", "err": "Invalid input — check month, hour and latitude.", "f_hemisphere": "Hemisphere", "f_month": "Month (1–12)", "f_hour": "Local hour (0–24)", "f_latitude": "Latitude (-66 to 66)", "opt_south": "Southern", "opt_north": "Northern", "m_brightStar": "brightest star", "m_altitudeDeg": "altitude °", "m_direction": "phase", "rising": "rising in the east", "culminating": "culminating", "setting": "setting in the west"}, "pt": {"badge": "cúpula de mapa estelar", "title": "Guia de Constelações", "subtitle": "Uma cúpula-mapa estelar sazonal: informe hemisfério, mês e hora e ela classifica as constelações sobre o seu horizonte, com altitude e notas de nascendo/culminando/se pondo. Local e privado.", "heroLabel": "constelações bem posicionadas neste céu", "try": "Encontre suas constelações", "tryhint": "Escolha hemisfério, mês, hora local e latitude; a cúpula recalcula localmente.", "run": "Varrer a cúpula", "results": "Constelações classificadas", "limits": "Limites honestos: modelo de céu simplificado (tempo sideral local aproximado, sem refração, sem poluição luminosa nem brilho da Lua). Ótimo para planejar a noite; para apontamento preciso use um planetário completo.", "ok": "Céu atualizado.", "err": "Entrada inválida — confira mês, hora e latitude.", "f_hemisphere": "Hemisfério", "f_month": "Mês (1–12)", "f_hour": "Hora local (0–24)", "f_latitude": "Latitude (-66 a 66)", "opt_south": "Sul", "opt_north": "Norte", "m_brightStar": "estrela mais brilhante", "m_altitudeDeg": "altitude °", "m_direction": "fase", "rising": "nascendo no leste", "culminating": "culminando", "setting": "se pondo no oeste"}, "es": {"badge": "cúpula de mapa estelar", "title": "Guía de Constelaciones", "subtitle": "Una cúpula-mapa estelar estacional: indica hemisferio, mes y hora y clasifica las constelaciones sobre tu horizonte, con altitud y notas de saliendo/culminando/poniéndose. Local y privado.", "heroLabel": "constelaciones bien ubicadas en este cielo", "try": "Encuentra tus constelaciones", "tryhint": "Elige hemisferio, mes, hora local y latitud; la cúpula recalcula localmente.", "run": "Explorar la cúpula", "results": "Constelaciones clasificadas", "limits": "Límites honestos: modelo de cielo simplificado (tiempo sidéreo local aproximado, sin refracción, sin contaminación lumínica ni brillo lunar). Ideal para planificar la noche; para apuntamiento preciso usa un planetario completo.", "ok": "Cielo actualizado.", "err": "Entrada no válida: revisa mes, hora y latitud.", "f_hemisphere": "Hemisferio", "f_month": "Mes (1–12)", "f_hour": "Hora local (0–24)", "f_latitude": "Latitud (-66 a 66)", "opt_south": "Sur", "opt_north": "Norte", "m_brightStar": "estrella más brillante", "m_altitudeDeg": "altitud °", "m_direction": "fase", "rising": "saliendo por el este", "culminating": "culminando", "setting": "poniéndose por el oeste"}}</script>
<script>
const I18N=JSON.parse(document.getElementById("i18n-data").textContent);
const FIELDS=[{"key": "hemisphere", "type": "select"}, {"key": "month", "type": "number"}, {"key": "hour", "type": "number"}, {"key": "latitude", "type": "number"}];
let lang=localStorage.getItem("ara1404-lang") || "en"; if(!I18N[lang])lang="en";
let data=null;
function fmt(v){return typeof v==="number"?(Math.round(v*100)/100).toString():String(v);}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]||e.dataset.i18n);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const t=I18N[lang];
 document.getElementById("heroValue").textContent=fmt(data["visibleCount"]);
 const items=data["constellations"]||[];
 document.getElementById("rows").innerHTML=items.map(it=>{
   const meta=["brightStar", "altitudeDeg", "direction"].map(k=>'<span>'+(t["m_"+k]||k)+': <strong>'+(t[it[k]]||fmt(it[k]))+'</strong></span>').join("");
   const bar=it["score"]!==undefined?'<div class="bar"><i style="width:'+Math.max(0,Math.min(100,it["score"]))+'%"></i></div>':"";
   return '<div class="row"><strong>'+it["name"]+'</strong>'+meta+bar+'</div>';}).join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1404-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{
 let payload;
 const ta=document.getElementById("input");
 if(ta){payload=JSON.parse(ta.value);}
 else{payload={};FIELDS.forEach(f=>{const el=document.getElementById("in_"+f.key);
   payload[f.key]=f.type==="number"?parseFloat(el.value):el.value;});}
 const r=await fetch("/api/find",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload)});
 if(!r.ok)throw 0; data=await r.json(); render();
 document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
apply();
</script></body></html>
`
