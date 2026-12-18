package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1736 · Softball Lineup Planner</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;background:radial-gradient(1100px 600px at 85% -10%,#fb923c33,transparent),#0a0e14;color:#e8eef6}
.wrap{max-width:1120px;margin:0 auto;padding:22px 18px 48px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;flex-wrap:wrap}.badge{background:#fb923c;color:#10131a;font-weight:800;border-radius:999px;padding:6px 14px}
h1{font-size:clamp(26px,4.5vw,42px);margin:0;line-height:1.05}.tag{color:#a9b8ca;margin:6px 0 0;max-width:620px}
.lang{display:flex;gap:6px}.lang button{background:rgba(255,255,255,.06);color:#e8eef6;border:1px solid rgba(255,255,255,.18);border-radius:999px;padding:7px 14px;cursor:pointer;font-weight:700}
.lang button.on{background:#fb923c;color:#10131a;border-color:#fb923c}
.grid{display:grid;gap:18px;margin-top:22px}.layout-side{grid-template-columns:minmax(260px,1fr) 1.4fr}.layout-top{grid-template-columns:1fr}.layout-columns{grid-template-columns:1fr}
@media(max-width:760px){.layout-side{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.055);border:1px solid rgba(255,255,255,.12);border-radius:22px;padding:20px;backdrop-filter:blur(10px);box-shadow:0 18px 44px rgba(0,0,0,.35)}
.hero-svg{width:100%;height:auto;display:block}.scorecard{display:grid;grid-template-columns:repeat(9,1fr);gap:8px}
.sc-col{background:rgba(255,255,255,.06);border-top:4px solid #fb923c;border-radius:12px;padding:14px 4px;text-align:center}.sc-col span{display:block;color:#93a5bb;font-size:12px}.sc-col b{font-size:26px}
.metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin-top:16px}
.metric{background:linear-gradient(150deg,#fb923c2e,rgba(255,255,255,.04));border:1px solid #fb923c66;border-radius:18px;padding:16px}
.metric small{color:#a9b8ca;display:block;overflow-wrap:anywhere}.metric b{font-size:clamp(26px,4vw,38px);color:#fb923c;overflow-wrap:anywhere}
button.act{background:#fb923c;color:#10131a;border:0;border-radius:999px;padding:11px 20px;font-weight:800;cursor:pointer;margin:6px 8px 6px 0}
button.ghost{background:transparent;color:#e8eef6;border:1px solid rgba(255,255,255,.3)}
textarea{width:100%;min-height:170px;background:#0d1219;color:#dbe7f5;border:1px solid rgba(255,255,255,.16);border-radius:14px;padding:12px;font-family:ui-monospace,monospace;font-size:13px}
table{width:100%;border-collapse:collapse}td,th{padding:8px 6px;border-bottom:1px solid rgba(255,255,255,.09);text-align:left;overflow-wrap:anywhere}
.bar{height:9px;background:rgba(255,255,255,.1);border-radius:99px;min-width:70px}.bar i{display:block;height:100%;background:#fb923c;border-radius:99px}
.pill{display:inline-block;border:1px solid #fb923c;color:#fb923c;border-radius:999px;padding:3px 11px;font-size:12px;font-weight:700}
.muted{color:#93a5bb}.warn{color:#ffd479}h2{margin:4px 0 12px;font-size:20px}
</style></head><body><div class="wrap">
<header><div class="brand"><span class="badge">ARA 1736</span><div><h1>Softball Lineup Planner</h1><p class="tag" data-i="tagline"></p></div></div>
<nav class="lang" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<p><span class="pill" data-i="local"></span> <span class="muted">127.0.0.1:17360</span></p>
<div class="grid layout-side">
<section class="card"><svg viewBox="0 0 300 220" class="hero-svg" aria-hidden="true"><polygon points="150,20 270,120 150,205 30,120" fill="none" stroke="#fb923c" stroke-width="3"/><circle cx="150" cy="120" r="26" fill="none" stroke="#fb923c" opacity=".6"/><circle cx="150" cy="205" r="7" fill="#fb923c"/><circle cx="270" cy="120" r="7" fill="#fb923c"/><circle cx="150" cy="20" r="7" fill="#fb923c"/><circle cx="30" cy="120" r="7" fill="#fb923c"/><circle cx="150" cy="120" r="6" fill="#fff"/></svg><div class="metrics">
<div class="metric"><small data-i="m1"></small><b id="v1">–</b></div>
<div class="metric"><small data-i="m2"></small><b id="v2">–</b></div>
<div class="metric"><small data-i="m3"></small><b id="v3">–</b></div></div>
<p id="headline" class="muted"></p></section>
<section class="card"><h2 data-i="input"></h2><p class="muted" data-i="inputLabel"></p>
<textarea id="inp" spellcheck="false">{
 "players": [
  {
   "name": "Ana",
   "pos": "P",
   "obp": 0.31,
   "slg": 0.38,
   "speed": 5,
   "defense": 9
  },
  {
   "name": "Bia",
   "pos": "C",
   "obp": 0.36,
   "slg": 0.52,
   "speed": 4,
   "defense": 9
  },
  {
   "name": "Cris",
   "pos": "1B",
   "obp": 0.39,
   "slg": 0.61,
   "speed": 3,
   "defense": 7
  },
  {
   "name": "Duda",
   "pos": "2B",
   "obp": 0.42,
   "slg": 0.44,
   "speed": 9,
   "defense": 8
  },
  {
   "name": "Eva",
   "pos": "3B",
   "obp": 0.35,
   "slg": 0.55,
   "speed": 5,
   "defense": 8
  },
  {
   "name": "Fabi",
   "pos": "SS",
   "obp": 0.4,
   "slg": 0.47,
   "speed": 10,
   "defense": 10
  },
  {
   "name": "Gabi",
   "pos": "LF",
   "obp": 0.33,
   "slg": 0.49,
   "speed": 7,
   "defense": 6
  },
  {
   "name": "Hana",
   "pos": "CF",
   "obp": 0.38,
   "slg": 0.46,
   "speed": 10,
   "defense": 9
  },
  {
   "name": "Iris",
   "pos": "RF",
   "obp": 0.34,
   "slg": 0.58,
   "speed": 6,
   "defense": 7
  },
  {
   "name": "Ju",
   "pos": "SS",
   "obp": 0.29,
   "slg": 0.35,
   "speed": 8,
   "defense": 7
  },
  {
   "name": "Kika",
   "pos": "CF",
   "obp": 0.3,
   "slg": 0.4,
   "speed": 9,
   "defense": 6
  },
  {
   "name": "Lara",
   "pos": "1B",
   "obp": 0.27,
   "slg": 0.33,
   "speed": 4,
   "defense": 6
  }
 ]
}</textarea>
<div><button class="act" id="run" data-i="analyze"></button><button class="act ghost" id="demo" data-i="runDemo"></button></div>
<h2 data-i="result"></h2><h3 data-i="rows"></h3><div id="rows"></div>
<h3 data-i="warnings"></h3><ul id="warn" class="warn"></ul></section></div>
<footer class="card" style="margin-top:18px"><p data-i="privacy"></p><p class="muted" data-i="limits"></p></footer></div>
<script>
const I18N={"en": {"runDemo": "Run demo", "analyze": "Analyze my data", "input": "Your data (JSON)", "result": "Result", "rows": "Breakdown", "warnings": "Notes & warnings", "privacy": "Local & private: runs only on 127.0.0.1, no cloud, no telemetry, zero dependencies.", "limits": "Honest limits: planning aid with fixed formulas — it does not replace a coach, official rules, or medical advice. Stop and seek professional care if you feel pain.", "local": "local-first · offline demo", "tagline": "Build the batting order, check every glove on the diamond.", "inputLabel": "Players: name, pos, obp, slg, speed, defense", "m1": "Team score", "m2": "Positions covered", "m3": "Bench"}, "pt": {"runDemo": "Rodar demo", "analyze": "Analisar meus dados", "input": "Seus dados (JSON)", "result": "Resultado", "rows": "Detalhamento", "warnings": "Notas e avisos", "privacy": "Local e privado: roda só em 127.0.0.1, sem nuvem, sem telemetria, zero dependências.", "limits": "Limites honestos: apoio de planejamento com fórmulas fixas — não substitui treinador, regras oficiais nem orientação médica. Pare e procure cuidado profissional se sentir dor.", "local": "local-first · demo offline", "tagline": "Monte a ordem de rebatida e confira cada luva no diamante.", "inputLabel": "Jogadoras: nome, pos, obp, slg, velocidade, defesa", "m1": "Pontuação do time", "m2": "Posições cobertas", "m3": "Banco"}, "es": {"runDemo": "Ejecutar demo", "analyze": "Analizar mis datos", "input": "Tus datos (JSON)", "result": "Resultado", "rows": "Desglose", "warnings": "Notas y avisos", "privacy": "Local y privado: funciona solo en 127.0.0.1, sin nube, sin telemetría, cero dependencias.", "limits": "Límites honestos: ayuda de planificación con fórmulas fijas; no sustituye a un entrenador, las reglas oficiales ni el consejo médico. Detente y busca atención profesional si sientes dolor.", "local": "local-first · demo sin conexión", "tagline": "Arma el orden de bateo y revisa cada guante en el diamante.", "inputLabel": "Jugadoras: nombre, pos, obp, slg, velocidad, defensa", "m1": "Puntuación del equipo", "m2": "Posiciones cubiertas", "m3": "Banquillo"}};
let lang=localStorage.getItem("ara1736-lang")||"en"; if(!I18N[lang])lang="en";
function applyLang(l){lang=l;localStorage.setItem("ara1736-lang",l);document.documentElement.lang=l==="pt"?"pt-BR":l;
document.querySelectorAll("[data-i]").forEach(e=>{e.textContent=I18N[l][e.dataset.i]||e.textContent});
document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===l));}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>applyLang(b.dataset.lang));
function render(r){document.getElementById("v1").textContent=r.metrics.m1;document.getElementById("v2").textContent=r.metrics.m2;
document.getElementById("v3").textContent=r.metrics.m3;document.getElementById("headline").textContent=r.headline;
const mx=Math.max(1,...r.rows.map(x=>Math.abs(x.value)));
document.getElementById("rows").innerHTML="<table>"+r.rows.map(x=>"<tr><td>"+x.label+"</td><td><b>"+x.value+"</b></td><td>"+(x.note||"")+"</td><td><div class='bar'><i style='width:"+Math.round(Math.abs(x.value)/mx*100)+"%'></i></div></td></tr>").join("")+"</table>";
document.getElementById("warn").innerHTML=(r.warnings||[]).map(w=>"<li>"+w+"</li>").join("");}
async function demo(){const r=await fetch("/api/demo");render(await r.json());}
document.getElementById("demo").onclick=demo;
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("inp").value});
const j=await r.json(); if(j.error){document.getElementById("warn").innerHTML="<li>"+j.error+"</li>";return;} render(j);}catch(e){document.getElementById("warn").innerHTML="<li>"+e+"</li>";}};
applyLang(lang); demo();
</script></body></html>`
