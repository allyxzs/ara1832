package main

import "encoding/json"

// Dicionarios: trilingual UI strings, identical key sets (tested).
var Dicionarios = map[string]map[string]string{
	"en": {
		"alert_after_dark": "Shooting well after dark",
		"alert_crowded": "Crowd above your tolerance",
		"alert_missed_light": "Arrives far from the spot's ideal light",
		"alert_no_tripod": "Tripod not allowed at this spot",
		"alerts": "Alerts",
		"arrive": "arrive",
		"depart": "leave",
		"detailHint": "Tap a stop in the hero to inspect it.",
		"error": "Could not plan. Check the values and try again.",
		"fP1": "Sunset time",
		"fP2": "Crowd tolerance (0–100)",
		"fStart": "Start time",
		"finish": "Finish",
		"footer": "ARA 1832 · runs only on 127.0.0.1 · no account, no telemetry, no external network.",
		"hero": "Camera viewfinder",
		"limits": "Honest limits: sunset, light and crowd values are the ones you provide; weather, clouds and local rules (tripods, permits) can change everything. Check the forecast and site rules yourself.",
		"loadDemo": "Reload demo plan",
		"loading": "Loading demo plan…",
		"minutes": "min",
		"noAlerts": "No alerts in this plan.",
		"planBtn": "Plan it",
		"planHint": "Adjust the settings and re-plan the demo stops. Nothing leaves this machine.",
		"planTitle": "Re-plan with your settings",
		"rec_leave_earlier": "Leave earlier to hit the ideal light at each spot.",
		"rec_stay_blue_hour": "Stay for blue hour at the last spot.",
		"rec_swap_order": "Swap the order of spots to follow the sun.",
		"rec_travel_light": "Travel light where tripods are banned.",
		"recommendations": "Recommended next steps",
		"result": "Result",
		"score": "Plan score",
		"stops": "Stops",
		"subtitle": "Golden-hour photo walk: each spot timed against sunset, light quality and crowd level.",
		"sum1": "Golden window",
		"sum2": "Average light",
		"timeline": "Timeline",
		"title": "Photography Walk Planner",
		"totalTime": "Total time",
	},
	"pt": {
		"alert_after_dark": "Fotografando bem depois de escurecer",
		"alert_crowded": "Multidão acima da sua tolerância",
		"alert_missed_light": "Chega longe da luz ideal do ponto",
		"alert_no_tripod": "Tripé não permitido neste ponto",
		"alerts": "Alertas",
		"arrive": "chega",
		"depart": "sai",
		"detailHint": "Toque numa parada no destaque para inspecionar.",
		"error": "Não foi possível planejar. Confira os valores e tente de novo.",
		"fP1": "Horário do pôr do sol",
		"fP2": "Tolerância a multidão (0–100)",
		"fStart": "Horário de início",
		"finish": "Termina",
		"footer": "ARA 1832 · roda só em 127.0.0.1 · sem conta, sem telemetria, sem rede externa.",
		"hero": "Visor da câmera",
		"limits": "Limites honestos: pôr do sol, luz e movimento são os valores que você informa; clima, nuvens e regras locais (tripés, licenças) podem mudar tudo. Confira a previsão e as regras do local por conta própria.",
		"loadDemo": "Recarregar plano demo",
		"loading": "Carregando plano demo…",
		"minutes": "min",
		"noAlerts": "Nenhum alerta neste plano.",
		"planBtn": "Planejar",
		"planHint": "Ajuste os valores e repleneje as paradas demo. Nada sai desta máquina.",
		"planTitle": "Replanejar com seus ajustes",
		"rec_leave_earlier": "Saia mais cedo para pegar a luz ideal em cada ponto.",
		"rec_stay_blue_hour": "Fique para a hora azul no último ponto.",
		"rec_swap_order": "Troque a ordem dos pontos para seguir o sol.",
		"rec_travel_light": "Viaje leve onde tripé é proibido.",
		"recommendations": "Próximos passos recomendados",
		"result": "Resultado",
		"score": "Nota do plano",
		"stops": "Paradas",
		"subtitle": "Caminhada fotográfica na hora dourada: cada ponto cronometrado contra o pôr do sol, a luz e o movimento.",
		"sum1": "Janela dourada",
		"sum2": "Luz média",
		"timeline": "Linha do tempo",
		"title": "Passeio Fotográfico Planejado",
		"totalTime": "Tempo total",
	},
	"es": {
		"alert_after_dark": "Fotografiando mucho después del anochecer",
		"alert_crowded": "Multitud por encima de tu tolerancia",
		"alert_missed_light": "Llega lejos de la luz ideal del punto",
		"alert_no_tripod": "Trípode no permitido en este punto",
		"alerts": "Alertas",
		"arrive": "llega",
		"depart": "sale",
		"detailHint": "Toca una parada en el destacado para inspeccionarla.",
		"error": "No se pudo planificar. Revisa los valores e inténtalo de nuevo.",
		"fP1": "Hora de la puesta de sol",
		"fP2": "Tolerancia a multitudes (0–100)",
		"fStart": "Hora de inicio",
		"finish": "Termina",
		"footer": "ARA 1832 · funciona solo en 127.0.0.1 · sin cuenta, sin telemetría, sin red externa.",
		"hero": "Visor de la cámara",
		"limits": "Límites honestos: puesta de sol, luz y gente son los valores que tú introduces; el clima, las nubes y las reglas locales (trípodes, permisos) pueden cambiarlo todo. Revisa el pronóstico y las reglas del lugar por tu cuenta.",
		"loadDemo": "Recargar plan demo",
		"loading": "Cargando plan demo…",
		"minutes": "min",
		"noAlerts": "Sin alertas en este plan.",
		"planBtn": "Planificar",
		"planHint": "Ajusta los valores y replanifica las paradas demo. Nada sale de esta máquina.",
		"planTitle": "Replanificar con tus ajustes",
		"rec_leave_earlier": "Sal más temprano para lograr la luz ideal en cada punto.",
		"rec_stay_blue_hour": "Quédate para la hora azul en el último punto.",
		"rec_swap_order": "Cambia el orden de los puntos para seguir el sol.",
		"rec_travel_light": "Viaja ligero donde el trípode está prohibido.",
		"recommendations": "Próximos pasos recomendados",
		"result": "Resultado",
		"score": "Nota del plan",
		"stops": "Paradas",
		"subtitle": "Caminata fotográfica en la hora dorada: cada punto cronometrado contra la puesta de sol, la luz y la gente.",
		"sum1": "Ventana dorada",
		"sum2": "Luz media",
		"timeline": "Línea de tiempo",
		"title": "Paseo Fotográfico Planificado",
		"totalTime": "Tiempo total",
	},
}

func Page() string {
	raw, _ := json.Marshal(Dicionarios)
	return replaceOnce(pageTemplate, "__DICT__", string(raw))
}

func replaceOnce(s, old, new string) string {
	for i := 0; i+len(old) <= len(s); i++ {
		if s[i:i+len(old)] == old {
			return s[:i] + new + s[i+len(old):]
		}
	}
	return s
}

const pageTemplate = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1832</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;color:#f1f5f9;
background:radial-gradient(900px 480px at 85% -10%,#fbbf2433,transparent 60%),radial-gradient(700px 420px at -10% 110%,#fbbf2422,transparent 60%),#0b0f17;min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:26px 18px 44px}
header{display:flex;flex-wrap:wrap;gap:16px;align-items:flex-start;justify-content:space-between}
h1{margin:0;font-size:clamp(28px,4.4vw,46px);letter-spacing:-.02em}
.sub{color:#b6c2d4;max-width:720px;line-height:1.5;margin:8px 0 0}
.pill{display:inline-block;padding:5px 12px;border:1px solid #fbbf24;color:#fbbf24;border-radius:999px;font-size:13px;font-weight:700;letter-spacing:.06em;text-transform:uppercase}
.langs{display:flex;gap:6px;background:#ffffff12;border:1px solid #ffffff26;padding:5px;border-radius:999px;backdrop-filter:blur(10px)}
.langs button{border:0;background:transparent;color:#cbd5e1;padding:7px 16px;border-radius:999px;font-weight:800;cursor:pointer}
.langs button.on{background:#fbbf24;color:#111827}
.hero{margin-top:20px;background:linear-gradient(145deg,#ffffff14,#ffffff06);border:1px solid #ffffff24;border-radius:26px;padding:18px;backdrop-filter:blur(14px);box-shadow:0 24px 60px #0008}
.heroSvg{width:100%;height:auto;display:block}
.chips{display:flex;flex-wrap:wrap;gap:8px;margin-top:12px}
.chip{border:1px solid #ffffff30;background:#0f172acc;color:#e2e8f0;border-radius:999px;padding:8px 14px;cursor:pointer;font-weight:650}
.chip.on{background:#fbbf24;color:#111827;border-color:#fbbf24}
.detail{margin-top:12px;color:#dbe7f5;line-height:1.55;min-height:24px}
.grid{display:grid;grid-template-columns:.8fr 1.2fr;gap:18px;margin-top:18px}
.card{background:linear-gradient(160deg,#ffffff12,#ffffff05);border:1px solid #ffffff22;border-radius:24px;padding:20px;backdrop-filter:blur(14px)}
.card h2{margin:0 0 14px;font-size:20px}
.big{font-size:76px;font-weight:900;line-height:1;color:#fbbf24}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(130px,1fr));gap:12px;margin-top:16px}
.stat{background:#0f172a99;border:1px solid #ffffff1c;border-radius:16px;padding:12px}
.stat b{display:block;font-size:24px;margin-top:4px}.stat span{color:#9fb0c6;font-size:13px}
.stop{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;padding:11px 0;border-bottom:1px solid #ffffff14}
.stop:last-child{border-bottom:0}.stop .when{color:#fbbf24;font-weight:800;font-variant-numeric:tabular-nums}
.stop .note{color:#9fb0c6;width:100%;font-size:14px}
.alert{border-left:4px solid #fbbf24;background:#ffffff0d;border-radius:10px;padding:10px 12px;margin:8px 0}
ul{margin:8px 0;padding-left:20px;line-height:1.6;color:#dbe7f5}
form{display:grid;gap:12px}.fld{display:grid;gap:6px;color:#cbd5e1;font-weight:650}
.fld input[type=number],.fld input[type=time]{background:#0f172a;border:1px solid #ffffff2e;color:#fff;border-radius:12px;padding:11px 12px;font-size:16px;width:100%}
.fld.check{display:flex;align-items:center;gap:10px}.fld.check input{width:20px;height:20px;accent-color:#fbbf24}
.go{background:#fbbf24;color:#111827;border:0;border-radius:999px;padding:13px 20px;font-weight:900;font-size:16px;cursor:pointer}
.ghost{background:transparent;color:#fbbf24;border:1px solid #fbbf24;border-radius:999px;padding:11px 18px;font-weight:800;cursor:pointer}
.limits{color:#9fb0c6;line-height:1.6}footer{color:#7d8da3;margin-top:22px;font-size:14px}
@media(max-width:820px){.grid{grid-template-columns:1fr}.big{font-size:58px}}
</style></head><body><div class="wrap">
<header><div><span class="pill" data-i18n="hero"></span><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<section class="hero"><svg viewBox="0 0 740 170" class="heroSvg" aria-hidden="true"><defs><linearGradient id="sky" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#312e81"/><stop offset=".62" stop-color="#9a3412"/><stop offset="1" stop-color="#fbbf24"/></linearGradient></defs><rect x="18" y="18" width="704" height="134" rx="18" fill="url(#sky)" opacity=".85"/><circle cx="520" cy="112" r="30" fill="#fef3c7"/><path d="M18 152 L180 84 L320 152 L470 96 L722 152 Z" fill="#111827" opacity=".82"/><path d="M30 78 V38 Q30 30 38 30 H78" fill="none" stroke="#fbbf24" stroke-width="6" stroke-linecap="round"/><path d="M662 30 H702 Q710 30 710 38 V78" fill="none" stroke="#fbbf24" stroke-width="6" stroke-linecap="round"/><path d="M710 92 V132 Q710 140 702 140 H662" fill="none" stroke="#fbbf24" stroke-width="6" stroke-linecap="round"/><path d="M78 140 H38 Q30 140 30 132 V92" fill="none" stroke="#fbbf24" stroke-width="6" stroke-linecap="round"/><circle cx="370" cy="85" r="26" fill="none" stroke="#fff" stroke-width="2" opacity=".8"/><path d="M370 48 V66 M370 104 V122 M333 85 H351 M389 85 H407" stroke="#fff" stroke-width="2" opacity=".8"/><circle cx="676" cy="52" r="7" fill="#ef4444"/><text x="646" y="58" fill="#fff" font-size="15" font-family="monospace">REC</text></svg><div class="chips" id="chips"></div><p class="detail" id="detail"></p></section>
<div class="grid">
<section class="card"><h2 data-i18n="score"></h2><div class="big" id="score">–</div>
<div class="stats">
<div class="stat"><span data-i18n="finish"></span><b id="finish">–</b></div>
<div class="stat"><span data-i18n="totalTime"></span><b id="total">–</b></div>
<div class="stat"><span data-i18n="stops"></span><b id="count">–</b></div>
<div class="stat"><span data-i18n="sum1"></span><b id="sum1">–</b></div>
<div class="stat"><span data-i18n="sum2"></span><b id="sum2">–</b></div>
</div>
<h2 style="margin-top:22px" data-i18n="alerts"></h2><div id="alerts"></div>
<h2 style="margin-top:22px" data-i18n="recommendations"></h2><ul id="recs"></ul></section>
<section class="card"><h2 data-i18n="timeline"></h2><div id="stops"></div>
<h2 style="margin-top:24px" data-i18n="planTitle"></h2><p class="limits" data-i18n="planHint"></p>
<form id="form">
<label class="fld"><span data-i18n="fStart"></span><input id="in-start" type="time" value="17:40"></label>
<label class="fld"><span data-i18n="fP1"></span><input id="in-sunset" type="time" value="19:12"></label><label class="fld"><span data-i18n="fP2"></span><input id="in-maxCrowd" type="number" value="70"></label>
<button class="go" type="submit" data-i18n="planBtn"></button>
<button class="ghost" type="button" id="reload" data-i18n="loadDemo"></button>
<p class="detail" id="msg"></p></form></section>
</div>
<section class="card" style="margin-top:18px"><p class="limits" data-i18n="limits"></p></section>
<footer data-i18n="footer"></footer></div>
<script>
var DICIONARIOS = __DICT__;
var lang = localStorage.getItem('ara1832-lang') || 'en';
if (!DICIONARIOS[lang]) lang = 'en';
var demoInput = null, plan = null, selected = 0;
function t(k){ return DICIONARIOS[lang][k] || k; }
function applyLang(){
  document.documentElement.lang = lang === 'pt' ? 'pt-BR' : lang;
  document.title = 'ARA 1832 · ' + t('title');
  document.querySelectorAll('[data-i18n]').forEach(function(el){ el.textContent = t(el.getAttribute('data-i18n')); });
  document.querySelectorAll('.langs button').forEach(function(b){ b.classList.toggle('on', b.getAttribute('data-lang') === lang); });
  if (plan) render();
}
document.querySelectorAll('.langs button').forEach(function(b){
  b.addEventListener('click', function(){ lang = b.getAttribute('data-lang'); localStorage.setItem('ara1832-lang', lang); applyLang(); });
});
function esc(s){ return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;'); }
function render(){
  document.getElementById('score').textContent = Math.round(plan.score);
  document.getElementById('finish').textContent = plan.finish;
  document.getElementById('total').textContent = plan.totalMin + ' ' + t('minutes');
  document.getElementById('count').textContent = plan.items.length;
  document.getElementById('sum1').textContent = plan.summary[0].value;
  document.getElementById('sum2').textContent = plan.summary[1].value;
  var chips = document.getElementById('chips'); chips.innerHTML = '';
  plan.items.forEach(function(it, i){
    var b = document.createElement('button'); b.className = 'chip' + (i === selected ? ' on' : '');
    b.textContent = (i + 1) + '. ' + it.name;
    b.addEventListener('click', function(){ selected = i; render(); });
    chips.appendChild(b);
  });
  var sel = plan.items[selected];
  document.getElementById('detail').textContent = sel ? (sel.name + ' · ' + t('arrive') + ' ' + sel.arrive + ' · ' + t('depart') + ' ' + sel.depart + (sel.note ? ' · ' + sel.note : '')) : t('detailHint');
  document.getElementById('stops').innerHTML = plan.items.map(function(it){
    return '<div class="stop"><span>' + esc(it.name) + '</span><span class="when">' + it.arrive + ' → ' + it.depart + '</span>' +
      (it.note ? '<span class="note">' + esc(it.note) + '</span>' : '') + '</div>';
  }).join('');
  document.getElementById('alerts').innerHTML = plan.alerts.length ? plan.alerts.map(function(al){
    return '<div class="alert"><strong>' + esc(t('alert_' + al.code)) + '</strong>' + (al.item ? ' — ' + esc(al.item) : '') + '</div>';
  }).join('') : '<p class="limits">' + esc(t('noAlerts')) + '</p>';
  document.getElementById('recs').innerHTML = plan.recommendations.map(function(r){ return '<li>' + esc(t('rec_' + r)) + '</li>'; }).join('');
}
function loadDemo(){
  document.getElementById('msg').textContent = t('loading');
  fetch('/api/demo').then(function(r){ return r.json(); }).then(function(d){
    demoInput = d.input; plan = d.plan; selected = 0;
    document.getElementById('msg').textContent = ''; render();
  }).catch(function(){ document.getElementById('msg').textContent = t('error'); });
}
document.getElementById('reload').addEventListener('click', loadDemo);
document.getElementById('form').addEventListener('submit', function(ev){
  ev.preventDefault(); if (!demoInput) return;
  var body = JSON.parse(JSON.stringify(demoInput));
  body.start = document.getElementById('in-start').value || body.start;
  body.sunset = document.getElementById('in-sunset').value || body.sunset;
  body.maxCrowd = Number(document.getElementById('in-maxCrowd').value);
  fetch('/api/plan', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify(body)})
    .then(function(r){ if (!r.ok) throw new Error('bad'); return r.json(); })
    .then(function(d){ plan = d; selected = 0; document.getElementById('msg').textContent = t('result') + ': ' + Math.round(plan.score) + '/100'; render(); })
    .catch(function(){ document.getElementById('msg').textContent = t('error'); });
});
applyLang(); loadDemo();
</script></body></html>
`
