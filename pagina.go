package main

// Trilingual page for ARA 1288 (EN default, PT, ES).
const paginaHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1288 — Commercial Projects Assistant</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:radial-gradient(900px 520px at 10% -10%,#2d4a32,transparent),radial-gradient(820px 520px at 112% 112%,#17301f,transparent),#0c1710;color:#eef6ee}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#eef6ee;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#a3c585,#5f8d6a);color:#10101e}
h1{font-size:clamp(30px,5vw,54px);margin:20px 0 4px;line-height:1.05}
.sub{color:#b7cbb4;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);margin-top:18px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:14px;margin-top:18px}
.kpi{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:22px;padding:18px;backdrop-filter:blur(12px)}
.kpi small{display:block;color:#a3c585;font-weight:800;letter-spacing:.06em;text-transform:uppercase;font-size:12px}
.kpi b{font-size:clamp(26px,4vw,40px);display:block;margin-top:6px;overflow-wrap:anywhere}
.bar{height:12px;border-radius:99px;background:rgba(255,255,255,.15);overflow:hidden;margin-top:10px}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#a3c585,#5f8d6a)}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:rgba(0,0,0,.35);color:#eef6ee;padding:14px;font-family:ui-monospace,monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#a3c585,#5f8d6a);color:#10101e;cursor:pointer;margin-top:12px}
.note{color:#b7cbb4;font-size:14px;line-height:1.55;margin-top:16px}
.chip{display:inline-block;border-radius:999px;padding:4px 12px;font-size:12px;font-weight:800;background:rgba(255,255,255,.12)}
@media(max-width:640px){.wrap{padding:14px}.card{padding:16px}}

.lanes{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:14px}
.lane{border-radius:22px;padding:16px;background:rgba(255,255,255,.05);border-top:6px solid #5f8d6a;min-height:180px}
.lane.overdue{border-top-color:#f87171}.lane.today{border-top-color:#a3c585}.lane.week{border-top-color:#fbbf24}.lane.later{border-top-color:#7dd3fc}
.lane h3{margin:0 0 12px;display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px}
.task{background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.12);border-radius:16px;padding:12px;margin-bottom:10px}
.task b{display:block}.task small{color:#b7cbb4;line-height:1.5}
.filters{display:flex;flex-wrap:wrap;gap:8px;margin-bottom:14px}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;align-items:center;padding:12px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1288</strong></div>
<nav class="pill"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>

<section class="kpis">
<div class="kpi"><small data-i18n="k_overdue"></small><b id="k-overdue">–</b></div>
<div class="kpi"><small data-i18n="k_today"></small><b id="k-today">–</b></div>
<div class="kpi"><small data-i18n="k_week"></small><b id="k-week">–</b></div>
<div class="kpi"><small data-i18n="k_invoice"></small><b id="k-invoice">–</b></div>
</section>
<section class="card"><h2 data-i18n="lanes"></h2>
<div class="filters pill" id="filters">
<button data-kind="all" class="on" data-i18n="all"></button><button data-kind="invoice" data-i18n="invoice"></button>
<button data-kind="milestone" data-i18n="milestone"></button><button data-kind="followup" data-i18n="followup"></button>
<button data-kind="report" data-i18n="report"></button></div>
<div class="lanes" id="lanes"></div></section>
<section class="card"><h2 data-i18n="next"></h2><div id="queue"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en":{"title":"Commercial Projects Assistant","subtitle":"Sage-green automation for repetitive commercial-project work: milestones, invoices, follow-ups and reports sorted into overdue, today, this week and later — with the next action for each. Private and offline.","k_overdue":"Overdue","k_today":"Due today","k_week":"This week","k_invoice":"Open invoices","lanes":"Automation lanes","next":"Next actions queue","all":"All","invoice":"Invoices","milestone":"Milestones","followup":"Follow-ups","report":"Reports","overdue":"Overdue","today":"Today","week":"This week","later":"Later","done":"Done","tryhint":"Paste JSON like the example ({\"reference\":\"2026-12-17\",\"tasks\":[...]}) and build the queue locally.","analyze":"Build queue","ok":"Queue updated.","err":"Invalid JSON or values.","send_invoice_reminder":"Send invoice reminder","confirm_milestone":"Confirm milestone with client","follow_up_client":"Follow up with client","prepare_report":"Prepare and send report","none":"No action","amount":"amount","priority":"priority","limits":"Honest limits: a local planner that organizes dates and amounts you provide. It does not send messages, issue invoices or charge anyone; you review and send everything yourself.","try":"Plan your tasks"},"pt":{"title":"Assistente de Projetos Comerciais","subtitle":"Automação verde-sálvia para o trabalho repetitivo de projetos comerciais: marcos, cobranças, acompanhamentos e relatórios separados em atrasado, hoje, esta semana e depois — com a próxima ação de cada um. Privado e offline.","k_overdue":"Atrasadas","k_today":"Vencem hoje","k_week":"Esta semana","k_invoice":"Cobranças abertas","lanes":"Faixas de automação","next":"Fila de próximas ações","all":"Todas","invoice":"Cobranças","milestone":"Marcos","followup":"Acompanhamentos","report":"Relatórios","overdue":"Atrasado","today":"Hoje","week":"Esta semana","later":"Depois","done":"Feito","tryhint":"Cole JSON como o exemplo ({\"reference\":\"2026-12-17\",\"tasks\":[...]}) e monte a fila localmente.","analyze":"Montar fila","ok":"Fila atualizada.","err":"JSON ou valores inválidos.","send_invoice_reminder":"Enviar lembrete de cobrança","confirm_milestone":"Confirmar marco com o cliente","follow_up_client":"Acompanhar com o cliente","prepare_report":"Preparar e enviar relatório","none":"Sem ação","amount":"valor","priority":"prioridade","limits":"Limites honestos: planejador local que organiza datas e valores que você fornece. Ele não envia mensagens, não emite cobranças nem cobra ninguém; você revisa e envia tudo.","try":"Planeje suas tarefas"},"es":{"title":"Asistente de Proyectos Comerciales","subtitle":"Automatización verde salvia para el trabajo repetitivo de proyectos comerciales: hitos, cobros, seguimientos e informes separados en vencido, hoy, esta semana y después — con la próxima acción de cada uno. Privado y sin conexión.","k_overdue":"Vencidas","k_today":"Vencen hoy","k_week":"Esta semana","k_invoice":"Cobros abiertos","lanes":"Carriles de automatización","next":"Cola de próximas acciones","all":"Todas","invoice":"Cobros","milestone":"Hitos","followup":"Seguimientos","report":"Informes","overdue":"Vencido","today":"Hoy","week":"Esta semana","later":"Después","done":"Hecho","tryhint":"Pega JSON como el ejemplo ({\"reference\":\"2026-12-17\",\"tasks\":[...]}) y arma la cola localmente.","analyze":"Armar cola","ok":"Cola actualizada.","err":"JSON o valores no válidos.","send_invoice_reminder":"Enviar recordatorio de cobro","confirm_milestone":"Confirmar hito con el cliente","follow_up_client":"Hacer seguimiento con el cliente","prepare_report":"Preparar y enviar informe","none":"Sin acción","amount":"importe","priority":"prioridad","limits":"Límites honestos: planificador local que organiza fechas e importes que aportas. No envía mensajes, no emite cobros ni cobra a nadie; tú revisas y envías todo.","try":"Planifica tus tareas"}};
const LANGKEY="ara1288-lang";
let lang=localStorage.getItem("ara1288-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,filter="all";

function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem(LANGKEY,lang);apply();});
function money(v){return v.toLocaleString(lang==="en"?"en-US":lang==="pt"?"pt-BR":"es-ES",{maximumFractionDigits:0});}
function esc(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;");}

function taskCard(tk){const t=I18N[lang];
 return '<div class="task"><b>'+esc(tk.title)+'</b><small>'+esc(tk.project)+' · '+t[tk.kind]+' · '+tk.due+
 (tk.amount?' · '+t.amount+' '+money(tk.amount):'')+'<br>'+t[tk.action]+' · '+t.priority+' '+tk.priority+'</small></div>';}
function render(){const t=I18N[lang];
 document.getElementById("k-overdue").textContent=data.counts.overdue;
 document.getElementById("k-today").textContent=data.counts.today;
 document.getElementById("k-week").textContent=data.counts.week;
 document.getElementById("k-invoice").textContent=money(data.invoice_open_total);
 const vis=data.tasks.filter(tk=>filter==="all"||tk.kind===filter);
 document.getElementById("lanes").innerHTML=["overdue","today","week","later"].map(b=>{
   const items=vis.filter(tk=>tk.bucket===b);
   return '<div class="lane '+b+'"><h3><span>'+t[b]+'</span><span class="chip">'+items.length+'</span></h3>'+
     items.map(taskCard).join("")+'</div>';}).join("");
 document.getElementById("queue").innerHTML=data.next_actions.slice(0,6).map(tk=>
   '<div class="row"><strong>'+esc(tk.title)+'</strong><span>'+t[tk.action]+' · '+tk.due+' · '+t.priority+' '+tk.priority+'</span></div>').join("");}
document.querySelectorAll("[data-kind]").forEach(b=>b.onclick=()=>{filter=b.dataset.kind;
 document.querySelectorAll("[data-kind]").forEach(x=>x.classList.toggle("on",x===b));if(data)render();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0;data=await r.json();render();document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({reference:"2026-12-17",tasks:[{title:"Invoice #1042 — Aurora",project:"Aurora Storefront",kind:"invoice",due:"2026-12-14",amount:18000}]},null,2);
apply();
</script></body></html>
`
