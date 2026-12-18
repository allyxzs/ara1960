package main

// Trilingual page (EN default, PT/ES selector, localStorage).
const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Mediterranean Diet Notebook · ara1960</title>
<style>
:root{--acc:#f59e0b;--acc2:#84cc16}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#f59e0b33,transparent),radial-gradient(700px 420px at 0% 110%,#84cc1626,transparent),#0b0f17;color:#e8edf5;min-height:100vh}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}
h1{font-size:clamp(25px,4.4vw,42px);margin:0;letter-spacing:-.02em}h1 .num{color:var(--acc)}
.sub{color:#9fb0c7;margin:6px 0 0;font-size:clamp(14px,2vw,17px)}
.langs{display:flex;gap:6px;background:#141d2d;border:1px solid #26344c;border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#9fb0c7;padding:7px 15px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:var(--acc);color:#0b0f17}
main{padding:18px clamp(16px,4vw,44px) 34px;max-width:1180px;margin:0 auto}
.card{background:linear-gradient(160deg,#16202f,#101826);border:1px solid #26344c;border-radius:22px;padding:22px;box-shadow:0 18px 44px #0008}
.hero svg{max-width:100%;height:auto}.hero p{color:var(--acc);font-weight:700;margin:8px 0 0;font-size:17px}
.form{display:grid;gap:14px}
label{display:flex;flex-direction:column;gap:7px;font-size:13px;font-weight:700;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em}
input,select{background:#0d1420;border:1px solid #2b3c58;color:#e8edf5;border-radius:13px;padding:12px 13px;font-size:16px;width:100%}
.actions{display:flex;flex-wrap:wrap;gap:11px;margin-top:18px}
button.go{background:var(--acc);color:#0b0f17;border:0;border-radius:999px;padding:13px 26px;font-size:16px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:var(--acc);border:1.5px solid var(--acc);border-radius:999px;padding:12px 22px;font-size:15px;font-weight:700;cursor:pointer}
.note{margin-top:16px;background:#f59e0b14;border:1px solid #f59e0b55;border-radius:14px;padding:12px 15px;color:#d7e1ef;font-size:14px}
h2{margin:0 0 14px;font-size:20px}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(158px,1fr));gap:12px}
.stat{background:#0d1420;border:1px solid #26344c;border-radius:16px;padding:14px}.stat b{display:block;font-size:26px;color:var(--acc);word-break:break-word}
.stat span{font-size:12px;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em;font-weight:700}
.warn{grid-column:1/-1;background:#2a1a12;border:1px solid #b4530955;border-radius:14px;padding:12px 15px;color:#fcd9b8}
footer{padding:0 clamp(16px,4vw,44px) 26px;color:#7286a0;font-size:13px;text-align:center}
.wrap{display:grid;grid-template-columns:1.05fr .95fr;gap:18px;align-items:stretch}.form{grid-template-columns:1fr 1fr}@media(max-width:820px){.wrap{grid-template-columns:1fr}}
</style></head><body>
<header><div><h1><span class="num">ara1960</span> <span id="t-title"></span></h1><p class="sub" id="t-subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main><div class="wrap">
<section class="card hero"><svg viewBox="0 0 340 240" width="340" height="240" role="img" aria-label="olive branch plate"><circle cx="150" cy="122" r="96" fill="#141d2d" stroke="#f59e0b" stroke-width="5"/><circle cx="150" cy="122" r="68" fill="none" stroke="#f59e0b" stroke-width="2" opacity="0.45"/><path d="M92 176 Q150 96 214 62" fill="none" stroke="#84cc16" stroke-width="5" stroke-linecap="round"/><g fill="#84cc16"><ellipse cx="118" cy="140" rx="17" ry="7" transform="rotate(-38 118 140)"/><ellipse cx="142" cy="116" rx="17" ry="7" transform="rotate(-38 142 116)"/><ellipse cx="168" cy="94" rx="16" ry="7" transform="rotate(-38 168 94)"/><ellipse cx="192" cy="76" rx="15" ry="6" transform="rotate(-38 192 76)"/></g><g fill="#3f6212" stroke="#a3e635" stroke-width="2"><circle cx="128" cy="152" r="10"/><circle cx="156" cy="128" r="10"/><circle cx="182" cy="106" r="9"/></g><circle cx="262" cy="70" r="30" fill="none" stroke="#f59e0b" stroke-width="4"/><path d="M262 48 q12 14 0 26 q-12-12 0-26" fill="#f59e0b"/><rect x="238" y="150" width="76" height="12" rx="6" fill="#f59e0b" opacity="0.55"/><rect x="250" y="172" width="52" height="12" rx="6" fill="#84cc16" opacity="0.55"/></svg><div><p id="t-hero"></p><div class="note" id="t-note"></div></div></section>
<section class="card"><form class="form" id="form"></form>
<div class="actions"><button class="go" id="run"></button><button class="ghost" id="demo"></button></div></section>
</div>
<section class="card" style="margin-top:22px"><h2 id="t-result"></h2><div class="grid" id="out"></div></section>
</main><footer id="t-footer"></footer>
<script>
var I18N={"en": {"title": "Mediterranean Diet Notebook", "subtitle": "Eating pattern and pantry notebook for the week", "hero": "An olive branch over the weekly plate", "run": "Plan the week", "demo": "Load demo", "result": "Week plan", "note": "A planning notebook inspired by the traditional pattern — no health promises, not medical advice.", "footer": "Local and private · 127.0.0.1 only · zero dependencies", "f_people": "People", "f_days": "Days", "f_fish_meals": "Fish meals / week", "f_legume_meals": "Legume meals / week", "f_red_meat_meals": "Red meat meals / week", "r_people": "People", "r_days": "Days", "r_olive_oil_ml": "Olive oil (ml)", "r_vegetables_kg": "Vegetables (kg)", "r_fruit_kg": "Fruit (kg)", "r_whole_grains_g": "Whole grains dry (g)", "r_legumes_dry_g": "Legumes dry (g)", "r_fish_g": "Fish (g)", "r_red_meat_g": "Red meat (g)", "r_nuts_g": "Nuts (g)", "r_pattern_score": "Pattern score / 100", "r_warnings": "Notes", "w_low_fish": "Fish appears less than twice a week in this plan.", "w_low_legumes": "Legumes appear less than three times a week in this plan.", "w_frequent_red_meat": "Red meat is frequent here; the traditional pattern keeps it occasional.", "w_pattern_note": "Score describes only the frequencies entered; it is not a health assessment."}, "pt": {"title": "Mediterranean Diet Notebook", "subtitle": "Caderno do padrão alimentar e da despensa da semana", "hero": "Um ramo de oliveira sobre o prato da semana", "run": "Planejar a semana", "demo": "Carregar demo", "result": "Plano da semana", "note": "Caderno de planejamento inspirado no padrão tradicional — sem promessas de saúde, não é conselho médico.", "footer": "Local e privado · só 127.0.0.1 · zero dependências", "f_people": "Pessoas", "f_days": "Dias", "f_fish_meals": "Refeições de peixe / semana", "f_legume_meals": "Refeições de leguminosas / semana", "f_red_meat_meals": "Refeições de carne vermelha / semana", "r_people": "Pessoas", "r_days": "Dias", "r_olive_oil_ml": "Azeite (ml)", "r_vegetables_kg": "Vegetais (kg)", "r_fruit_kg": "Frutas (kg)", "r_whole_grains_g": "Grãos integrais secos (g)", "r_legumes_dry_g": "Leguminosas secas (g)", "r_fish_g": "Peixe (g)", "r_red_meat_g": "Carne vermelha (g)", "r_nuts_g": "Oleaginosas (g)", "r_pattern_score": "Nota do padrão / 100", "r_warnings": "Observações", "w_low_fish": "O peixe aparece menos de duas vezes por semana neste plano.", "w_low_legumes": "As leguminosas aparecem menos de três vezes por semana neste plano.", "w_frequent_red_meat": "A carne vermelha está frequente; o padrão tradicional a mantém ocasional.", "w_pattern_note": "A nota descreve só as frequências informadas; não é avaliação de saúde."}, "es": {"title": "Mediterranean Diet Notebook", "subtitle": "Cuaderno del patrón alimentario y la despensa de la semana", "hero": "Una rama de olivo sobre el plato de la semana", "run": "Planificar la semana", "demo": "Cargar demo", "result": "Plan de la semana", "note": "Cuaderno de planificación inspirado en el patrón tradicional — sin promesas de salud, no es consejo médico.", "footer": "Local y privado · solo 127.0.0.1 · cero dependencias", "f_people": "Personas", "f_days": "Días", "f_fish_meals": "Comidas de pescado / semana", "f_legume_meals": "Comidas de legumbres / semana", "f_red_meat_meals": "Comidas de carne roja / semana", "r_people": "Personas", "r_days": "Días", "r_olive_oil_ml": "Aceite de oliva (ml)", "r_vegetables_kg": "Verduras (kg)", "r_fruit_kg": "Fruta (kg)", "r_whole_grains_g": "Cereales integrales secos (g)", "r_legumes_dry_g": "Legumbres secas (g)", "r_fish_g": "Pescado (g)", "r_red_meat_g": "Carne roja (g)", "r_nuts_g": "Frutos secos (g)", "r_pattern_score": "Nota del patrón / 100", "r_warnings": "Notas", "w_low_fish": "El pescado aparece menos de dos veces por semana en este plan.", "w_low_legumes": "Las legumbres aparecen menos de tres veces por semana en este plan.", "w_frequent_red_meat": "La carne roja es frecuente; el patrón tradicional la mantiene ocasional.", "w_pattern_note": "La nota describe solo las frecuencias indicadas; no es una evaluación de salud."}};
var FIELDS=[{"id": "people", "type": "number", "options": null, "default": 4}, {"id": "days", "type": "number", "options": null, "default": 7}, {"id": "fish_meals", "type": "number", "options": null, "default": 2}, {"id": "legume_meals", "type": "number", "options": null, "default": 3}, {"id": "red_meat_meals", "type": "number", "options": null, "default": 1}];
var lang=localStorage.getItem("ara1960-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k;}
function buildForm(){
  var f=document.getElementById("form");f.innerHTML="";
  FIELDS.forEach(function(fd){
    var lab=document.createElement("label");lab.textContent=t("f_"+fd.id);
    var inp;
    if(fd.type==="select"){inp=document.createElement("select");
      fd.options.forEach(function(o){var op=document.createElement("option");op.value=o;op.textContent=t("opt_"+o);inp.appendChild(op);});
    }else{inp=document.createElement("input");inp.type="number";inp.step="any";}
    inp.id="in-"+fd.id;inp.value=fd.default;lab.appendChild(inp);f.appendChild(lab);
  });
}
function applyLang(){
  document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  ["title","subtitle","hero","note","result","footer"].forEach(function(k){
    document.getElementById("t-"+k).textContent=t(k);});
  document.getElementById("run").textContent=t("run");
  document.getElementById("demo").textContent=t("demo");
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on",b.dataset.lang===lang);});
  var vals={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);if(el)vals[fd.id]=el.value;});
  buildForm();
  FIELDS.forEach(function(fd){if(vals[fd.id]!==undefined)document.getElementById("in-"+fd.id).value=vals[fd.id];});
}
function fmt(v){
  if(Array.isArray(v))return v.map(function(x){return t("w_"+x)!==("w_"+x)?t("w_"+x):x;}).join(" ");
  if(v&&typeof v==="object")return Object.keys(v).map(function(k){return k.replace(/_/g," ")+": "+v[k];}).join(" · ");
  return String(v);
}
function render(data){
  var out=document.getElementById("out");out.innerHTML="";
  Object.keys(data).forEach(function(k){
    if(k==="warnings"&&(!data[k]||!data[k].length))return;
    var d=document.createElement("div");
    if(k==="warnings"){d.className="warn";d.textContent=t("r_warnings")+": "+fmt(data[k]);}
    else{d.className="stat";var b=document.createElement("b");b.textContent=fmt(data[k]);
      var s=document.createElement("span");s.textContent=t("r_"+k)!==("r_"+k)?t("r_"+k):k.replace(/_/g," ");
      d.appendChild(b);d.appendChild(s);}
    out.appendChild(d);
  });
}
function payload(){
  var p={};FIELDS.forEach(function(fd){var v=document.getElementById("in-"+fd.id).value;
    p[fd.id]=fd.type==="select"?v:Number(v);});return p;
}
document.getElementById("run").addEventListener("click",function(){
  fetch("/api/week",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
    .then(function(r){return r.json();}).then(render);
});
document.getElementById("demo").addEventListener("click",function(){
  fetch("/api/demo").then(function(r){return r.json();}).then(render);
});
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click",function(){lang=b.dataset.lang;
    localStorage.setItem("ara1960-lang",lang);applyLang();});
});
applyLang();
fetch("/api/demo").then(function(r){return r.json();}).then(render);
</script></body></html>
`
