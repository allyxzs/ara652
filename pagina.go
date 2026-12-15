package main

// Interface-objeto: esteira de bagagem de aeroporto — malas chegando
// com etiquetas, painel de chegadas e balcão de extraviados (rejeitados).

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 652 — Importador Universal</title>
<style>
*{box-sizing:border-box}
body{margin:0;font-family:'Trebuchet MS',Verdana,sans-serif;color:#22303a;min-height:100vh;
background:linear-gradient(#dfe9ee 0 300px,#b9c6cd 300px)}
header{text-align:center;padding:18px 10px 0}
h1{margin:0;font-size:34px;letter-spacing:1px;color:#173a4d}
.sub{color:#3d5a6b;margin:4px 0 0}
.painel{max-width:760px;margin:14px auto 0;background:#14202a;color:#ffd54f;border-radius:10px;
padding:12px 20px;font-family:ui-monospace,monospace;letter-spacing:1px;text-align:center;
box-shadow:0 10px 22px #0006}
.esteira{position:relative;max-width:1060px;margin:26px auto 0;padding:26px 18px 14px;
background:linear-gradient(#455a64,#37474f);border-radius:60px;box-shadow:0 20px 36px #0006}
.cinta{position:relative;overflow:hidden;border-radius:44px;padding:22px 10px;
background:repeating-linear-gradient(90deg,#263238 0 46px,#2e3d45 46px 92px)}
.malas{display:flex;gap:18px;animation:anda 26s linear infinite;width:max-content}
@keyframes anda{from{transform:translateX(0)}to{transform:translateX(-50%)}}
.mala{position:relative;width:190px;border-radius:16px;padding:26px 14px 12px;color:#fff;
box-shadow:inset 0 0 0 3px #0003,0 10px 18px #0007}
.mala:before{content:"";position:absolute;left:50%;top:-14px;transform:translateX(-50%);
width:74px;height:24px;border:7px solid #37474f;border-bottom:0;border-radius:40px 40px 0 0}
.mala .etiqueta{position:absolute;right:-8px;top:14px;background:#fffdf4;color:#37474f;
border:1px dashed #8a7a63;border-radius:4px;padding:2px 8px;font-size:11px;transform:rotate(6deg);
font-family:ui-monospace,monospace}
.mala b{font-size:16px}.mala .meta{font-size:12px;opacity:.92}
.rodizios{display:flex;justify-content:space-between;padding:10px 30px 0}
.rodizios i{width:26px;height:26px;border-radius:50%;background:radial-gradient(circle at 35% 35%,#90a4ae,#455a64 70%)}
main{max-width:1060px;margin:18px auto 36px;padding:0 14px;display:grid;
grid-template-columns:1.15fr .85fr;gap:16px}
@media(max-width:820px){main{grid-template-columns:1fr}}
.balcao{background:#fffdf4;border:2px solid #90a4ae;border-radius:10px;padding:18px;
box-shadow:5px 5px 0 #90a4ae66}
.balcao h2{margin-top:0;color:#173a4d}
.linha{border-bottom:1px dashed #b0bec5;padding:8px 0;font-size:14px}
.acao{float:right;font-weight:bold;border-radius:9px;padding:0 10px;color:#fff;font-size:12px}
.importar{background:#2e7d6b}.ignorar_ja_existe{background:#3a6ea5}
.ignorar_duplicado{background:#c9932b}.rejeitar{background:#b5533c}
textarea{width:100%;min-height:150px;font-family:ui-monospace,monospace;font-size:12px;
border:2px solid #90a4ae;border-radius:6px;background:#fff;padding:8px}
button{background:#173a4d;color:#ffd54f;border:0;border-radius:7px;padding:9px 16px;
font:inherit;font-weight:bold;cursor:pointer}
button:hover{background:#0f2a3a}
.nota{font-size:13px;color:#607d8b;font-style:italic}
code{font-size:11px;color:#607d8b}
</style></head><body>
<header><h1>🧳 Importador Universal</h1>
<p class="sub">ARA 652 · dados antigos entrando limpos no serviço novo — esteira local, 127.0.0.1:6520</p></header>
<div class="painel" id="painel">CHEGADAS · carregando o lote…</div>
<section class="esteira" aria-label="Esteira de bagagem com as malas do lote">
<div class="cinta"><div class="malas" id="malas"></div></div>
<div class="rodizios"><i></i><i></i><i></i><i></i><i></i><i></i><i></i><i></i></div>
</section>
<main>
<section class="balcao"><h2>Balcão de conferência — plano do lote</h2>
<div id="plano">…</div>
<p class="nota">Plano idempotente: depois de importar, as chaves entram em
<code>existentes</code> e rodar de novo importa zero. Rejeitado sempre vem com motivo.</p>
</section>
<section class="balcao"><h2>Despachar outro lote legado</h2>
<p class="nota">Cole o pacote JSON (<code>destino, chave, mapeamento,
obrigatorios, existentes, registros</code>). A conferência é local — nada
é gravado nem enviado a serviço nenhum.</p>
<textarea id="pacote" aria-label="Pacote de importação em JSON">{"destino":"contatos-crm","chave":"email","mapeamento":{"e_mail":"email","nome_completo":"nome"},"obrigatorios":["nome","email"],"existentes":[],"registros":[{"nome_completo":"  ana ribeiro","e_mail":"ANA@exemplo.com"}]}</textarea>
<p><button id="conferir">Passar pela esteira</button></p>
<div id="resultado"></div>
</section>
</main>
<script>
const esc=s=>String(s).replace(/[&<>\"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
const cores={importar:'#2e7d6b',ignorar_ja_existe:'#3a6ea5',ignorar_duplicado:'#c9932b',rejeitar:'#b5533c'};
const rotulos={importar:'importar',ignorar_ja_existe:'já existe',ignorar_duplicado:'duplicado',rejeitar:'rejeitar'};
function mostrar(plano){
 const r=plano.resumo;
 document.getElementById('painel').textContent='CHEGADAS · '+plano.destino+' · '+
  r.importar+' importar · '+(r.ignorar_ja_existe+r.ignorar_duplicado)+' ignorar · '+r.rejeitar+' rejeitar';
 const malas=plano.itens.map(i=>{
  const nome=(i.registro&&i.registro.nome)||i.chave||'(sem nome)';
  return '<article class="mala" style="background:'+cores[i.acao]+'">'+
   '<span class="etiqueta">'+esc(rotulos[i.acao])+'</span><b>'+esc(nome)+'</b>'+
   '<div class="meta">'+esc(i.chave||'sem chave')+'</div>'+
   '<div class="meta">'+esc(i.motivo)+'</div></article>'}).join('');
 document.getElementById('malas').innerHTML=malas+malas;
 document.getElementById('plano').innerHTML=plano.itens.map(i=>
  '<div class="linha"><span class="acao '+i.acao+'">'+rotulos[i.acao]+'</span>'+
  '<b>#'+(i.indice+1)+' '+esc(i.chave||'(sem chave)')+'</b><br>'+esc(i.motivo)+
  (i.chave_idempotencia?'<br><code>idempotência '+esc(i.chave_idempotencia)+'</code>':'')+
  (i.registro?'<br><code>'+esc(JSON.stringify(i.registro))+'</code>':'')+'</div>').join('');
}
fetch('/api/demo').then(r=>r.json()).then(d=>mostrar(d.plano));
document.getElementById('conferir').onclick=async()=>{
 const r=await fetch('/api/importar',{method:'POST',
  headers:{'Content-Type':'application/json'},
  body:document.getElementById('pacote').value});
 const d=await r.json();
 if(d.erro){document.getElementById('resultado').innerHTML='<p>⚠️ '+esc(d.erro)+'</p>';return}
 document.getElementById('resultado').innerHTML='<p>✅ '+d.resumo.importar+
  ' para importar, '+d.resumo.rejeitar+' rejeitado(s) — plano na esteira acima.</p>';
 mostrar(d);
};
</script></body></html>
`
