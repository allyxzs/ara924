package main

// paginaHTML é a bancada de laboratório clínico: prateleira com gradiente de
// tubos de ensaio (um por estudo, nível = risco no grupo intervenção),
// prontuário em prancheta com o CSV editável e o forest plot desenhado a
// partir da resposta real da API local. Sem CDN, sem fonte externa.
func paginaHTML() string {
	return `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 924 — Saúde de Precisão · bancada de evidências</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#173f3a;
background:linear-gradient(180deg,#b9cdc4 0,#9db8ab 34%,#5f7d6f 34.2%,#49655a 100%);min-height:100vh}
.bancada{max-width:1120px;margin:0 auto;padding:18px 16px 44px}
h1{margin:2px 0 0;font-size:30px;letter-spacing:.5px}
.sub{font-family:ui-monospace,Menlo,monospace;font-size:13px;color:#2c4a43;margin:4px 0 14px}
.carimbo{display:inline-block;border:3px double #8c2f22;color:#8c2f22;padding:4px 10px;
transform:rotate(-2deg);font-family:ui-monospace,monospace;font-weight:bold;font-size:13px;
background:rgba(255,250,235,.75);border-radius:4px}
/* prateleira com gradiente de tubos */
.prateleira{background:linear-gradient(180deg,#e8e2cd,#d9d0ae);border:2px solid #8a7d55;border-radius:8px;
padding:16px 18px 0;box-shadow:0 10px 24px rgba(0,0,0,.35)}
.gradiente{display:flex;gap:26px;justify-content:center;align-items:flex-end;flex-wrap:wrap}
.tubo{width:64px;text-align:center}
.vidro{width:40px;height:150px;margin:0 auto;border:3px solid #6d8a80;border-top:none;
border-radius:0 0 20px 20px;background:rgba(240,248,245,.55);position:relative;overflow:hidden}
.liquido{position:absolute;left:0;right:0;bottom:0;transition:height .8s ease}
.marcas{position:absolute;inset:0;background:repeating-linear-gradient(180deg,transparent 0 24px,rgba(23,63,58,.35) 24px 25px)}
.rotulo{font-family:ui-monospace,monospace;font-size:11px;margin-top:6px;color:#173f3a}
.madeira{height:20px;margin:10px -18px 0;background:repeating-linear-gradient(90deg,#7b5a38 0 46px,#6d4f30 46px 92px);
border-top:3px solid #543d24;border-radius:0 0 6px 6px}
/* prontuário em prancheta */
.colunas{display:grid;grid-template-columns:400px 1fr;gap:22px;margin-top:24px;align-items:start}
@media(max-width:860px){.colunas{grid-template-columns:1fr}}
.prancheta{background:#8a6a44;border-radius:10px;padding:26px 12px 12px;transform:rotate(-.6deg);
box-shadow:0 12px 26px rgba(0,0,0,.4);position:relative}
.prancheta:before{content:"";position:absolute;top:6px;left:50%;transform:translateX(-50%);
width:120px;height:22px;background:linear-gradient(180deg,#cfd4d1,#8f9794);border-radius:6px;border:1px solid #6c7471}
.folha{background:repeating-linear-gradient(180deg,#fdfbf2 0 27px,#e3ecd9 27px 28px);
border-radius:3px;padding:16px 16px 14px;min-height:420px}
.folha h2{margin:0 0 2px;font-size:19px}
.folha .linha{font-family:ui-monospace,monospace;font-size:11.5px;color:#5b6a63}
textarea{width:100%;height:196px;font-family:ui-monospace,Menlo,monospace;font-size:12px;line-height:1.5;
border:1px solid #b9c4a8;border-radius:4px;padding:8px;background:rgba(255,255,255,.8);color:#173f3a}
button{background:#1d7a6f;color:#fff;border:none;border-bottom:4px solid #0f4a43;border-radius:6px;
padding:11px 18px;font-family:Georgia,serif;font-size:16px;cursor:pointer;width:100%}
button:active{transform:translateY(2px);border-bottom-width:2px}
.erro{color:#8c2f22;font-family:ui-monospace,monospace;font-size:12.5px;min-height:18px}
/* laudo / forest plot */
.laudo{background:#f4f1e6;border:2px solid #8a7d55;border-radius:8px;padding:16px 18px;
box-shadow:0 10px 24px rgba(0,0,0,.35)}
.laudo h2{margin:0 0 8px;font-size:20px}
table{width:100%;border-collapse:collapse;font-family:ui-monospace,monospace;font-size:12.5px}
th,td{padding:5px 6px;border-bottom:1px solid #d8d2bd;text-align:right}
th:first-child,td:first-child{text-align:left}
.resumo{font-family:ui-monospace,monospace;font-size:13px;line-height:1.75;margin-top:12px}
.resumo b{color:#0f4a43}
.aviso{margin-top:14px;border-left:5px solid #8c2f22;background:#fdf3e3;padding:10px 12px;font-size:14px}
svg{width:100%;height:auto;display:block;margin-top:8px}
</style></head><body><div class="bancada">
<h1>🧪 ARA 924 — Saúde de Precisão</h1>
<p class="sub">bancada de laboratório clínico · síntese de evidências 100% local · 127.0.0.1:9240</p>
<span class="carimbo">ESTUDOS FICTÍCIOS/SINTÉTICOS — SEM DIAGNÓSTICO NEM RECOMENDAÇÃO MÉDICA</span>

<section class="prateleira" aria-label="gradiente de tubos de ensaio">
<div class="gradiente" id="tubos"></div>
<div class="madeira"></div>
</section>

<div class="colunas">
<section class="prancheta"><div class="folha">
<h2>Prontuário de estudos</h2>
<p class="linha">nome,eventos_trat,total_trat,eventos_ctrl,total_ctrl,estrato</p>
<textarea id="csv" spellcheck="false">nome,eventos_trat,total_trat,eventos_ctrl,total_ctrl,estrato
Alfa-01,18,120,30,118,marcador+
Alfa-02,25,200,41,195,marcador+
Alfa-03,8,90,19,88,marcador+
Beta-01,34,180,38,175,marcador-
Beta-02,28,150,30,148,marcador-
Beta-03,22,110,17,112,marcador-</textarea>
<p class="erro" id="erro"></p>
<button id="sintetizar">Sintetizar evidências →</button>
<p class="linha">Edite os números (ou cole estudos seus) e sintetize de novo.
Nada sai desta máquina: o cálculo roda no servidor local.</p>
</div></section>

<section class="laudo">
<h2>Laudo da síntese — forest plot</h2>
<div id="forest"></div>
<div id="tabela"></div>
<div class="resumo" id="resumo">Carregando a demonstração…</div>
<div class="aviso"><b>Aviso honesto:</b> esta bancada só faz estatística
(risco relativo, NNT, heterogeneidade) sobre números que você fornece.
Os estudos acima são fictícios. Não é diagnóstico, não recomenda
tratamento e não substitui avaliação médica.</div>
</section>
</div></div>
<script>
const $=id=>document.getElementById(id);
const fmt=(v,c=2)=>v.toFixed(c).replace('.',',');
function tubos(estudos){
  $('tubos').innerHTML=estudos.map(e=>{
    const cor=e.estrato==='marcador-'?'#c98f2e':'#1d9a8a';
    const nivel=Math.max(6,Math.min(96,e.risco_trat*320));
    return '<div class="tubo"><div class="vidro"><div class="liquido" style="height:'+nivel+
      '%;background:'+cor+'cc"></div><div class="marcas"></div></div>'+
      '<div class="rotulo">'+e.nome+'<br>'+(e.estrato||'')+'<br>risco '+fmt(e.risco_trat*100,1)+'%</div></div>';
  }).join('');
}
function forest(s){
  const W=640,H=54+s.estudos.length*36+64,E=118,D=150,pw=W-E-D;
  const x=rr=>{const v=(Math.log(rr)-Math.log(.25))/(Math.log(4)-Math.log(.25));
    return E+Math.max(0,Math.min(1,v))*pw;};
  let g='<svg viewBox="0 0 '+W+' '+H+'" role="img" aria-label="forest plot">';
  [0.25,0.5,1,2,4].forEach(rr=>{
    g+='<line x1="'+x(rr)+'" y1="30" x2="'+x(rr)+'" y2="'+(H-44)+'" stroke="'+
      (rr===1?'#8c2f22':'#d8d2bd')+'" stroke-width="'+(rr===1?2:1)+'"/>';
    g+='<text x="'+x(rr)+'" y="'+(H-26)+'" text-anchor="middle" font-family="monospace" font-size="11">'+rr+'</text>';
  });
  s.estudos.forEach((e,i)=>{
    const cy=48+i*36,cor=e.estrato==='marcador-'?'#b07d2b':'#1d7a6f',lado=7+e.peso_aleatorio_pct*.5;
    g+='<text x="4" y="'+(cy+4)+'" font-family="monospace" font-size="12">'+e.nome+'</text>';
    g+='<line x1="'+x(e.rr_ic95_inf)+'" y1="'+cy+'" x2="'+x(e.rr_ic95_sup)+'" y2="'+cy+'" stroke="'+cor+'" stroke-width="2.5"/>';
    g+='<rect x="'+(x(e.risco_relativo)-lado/2)+'" y="'+(cy-lado/2)+'" width="'+lado+'" height="'+lado+'" fill="'+cor+'"/>';
    g+='<text x="'+(W-D+10)+'" y="'+(cy+4)+'" font-family="monospace" font-size="11.5">'+
      fmt(e.risco_relativo)+' ('+fmt(e.rr_ic95_inf)+'–'+fmt(e.rr_ic95_sup)+')</text>';
  });
  const cy=48+s.estudos.length*36,a=s.efeito_aleatorio_dl;
  g+='<text x="4" y="'+(cy+4)+'" font-family="monospace" font-size="12" font-weight="bold">Combinado</text>';
  g+='<polygon points="'+x(a.ic95_inf)+','+cy+' '+x(a.risco_relativo)+','+(cy-11)+' '+
    x(a.ic95_sup)+','+cy+' '+x(a.risco_relativo)+','+(cy+11)+'" fill="#173f3a"/>';
  g+='<text x="'+(W-D+10)+'" y="'+(cy+4)+'" font-family="monospace" font-size="11.5" font-weight="bold">'+
    fmt(a.risco_relativo)+' ('+fmt(a.ic95_inf)+'–'+fmt(a.ic95_sup)+')</text>';
  g+='<text x="'+(E+pw/2)+'" y="'+(H-8)+'" text-anchor="middle" font-family="monospace" font-size="10.5">'+
    '← menos eventos na intervenção · RR (escala log) · mais eventos →</text></svg>';
  $('forest').innerHTML=g;
}
function mostrar(s){
  tubos(s.estudos);forest(s);
  $('tabela').innerHTML='<table><tr><th>estudo</th><th>interv.</th><th>controle</th><th>RR (IC 95%)</th><th>dif. risco</th><th>NNT</th></tr>'+
    s.estudos.map(e=>'<tr><td>'+e.nome+'</td><td>'+e.eventos_trat+'/'+e.total_trat+'</td><td>'+
      e.eventos_ctrl+'/'+e.total_ctrl+'</td><td>'+fmt(e.risco_relativo)+' ('+fmt(e.rr_ic95_inf)+'–'+
      fmt(e.rr_ic95_sup)+')</td><td>'+fmt(e.diferenca_risco,3)+'</td><td>'+fmt(e.nnt,1)+'</td></tr>').join('')+'</table>';
  let h='Efeito fixo: <b>RR '+fmt(s.efeito_fixo.risco_relativo)+' ('+fmt(s.efeito_fixo.ic95_inf)+'–'+fmt(s.efeito_fixo.ic95_sup)+')</b><br>'+
    'Aleatório (DerSimonian–Laird): <b>RR '+fmt(s.efeito_aleatorio_dl.risco_relativo)+' ('+
    fmt(s.efeito_aleatorio_dl.ic95_inf)+'–'+fmt(s.efeito_aleatorio_dl.ic95_sup)+')</b>, p='+fmt(s.efeito_aleatorio_dl.p_bilateral,4)+'<br>'+
    'Heterogeneidade: Q='+fmt(s.cochran_q)+' (gl='+s.graus_liberdade+'), <b>I²='+fmt(s.i2_pct,1)+'%</b>, tau²='+fmt(s.tau2,4)+'<br>'+
    'Diferença de risco combinada '+fmt(s.diferenca_risco_combinada,3)+' → <b>NNT ≈ '+fmt(s.nnt_combinado,1)+'</b>';
  if(s.estratos)h+='<br>Por estrato: '+s.estratos.map(e=>e.estrato+' RR '+fmt(e.efeito_aleatorio_dl.risco_relativo)+
    ' ('+fmt(e.efeito_aleatorio_dl.ic95_inf)+'–'+fmt(e.efeito_aleatorio_dl.ic95_sup)+')').join(' · ');
  $('resumo').innerHTML=h;
}
async function sintetizar(){
  $('erro').textContent='';
  const r=await fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify({csv:$('csv').value})});
  const dados=await r.json();
  if(!r.ok){$('erro').textContent='erro: '+(dados.erro||r.status);return;}
  mostrar(dados);
}
$('sintetizar').addEventListener('click',sintetizar);
fetch('/api/demo').then(r=>r.json()).then(mostrar)
  .catch(()=>{$('resumo').textContent='Servidor local indisponível.';});
</script></body></html>`
}
