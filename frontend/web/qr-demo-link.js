/* Enlace independiente: no modifica la lógica ni la sesión de Caja. */
(()=>{'use strict';
function link(id){const a=document.createElement('a');a.className='valle-qr-link';a.href='/qr-demo.html'+(id?'?pedido='+encodeURIComponent(id):'');a.textContent='Cobrar QR (simulado)';return a;}
function update(){
 const app=document.getElementById('app');if(!app)return;
 for(const b of app.querySelectorAll('button[data-action="cash"][data-id]')){if(!b.parentElement.querySelector('.valle-qr-link'))b.after(link(b.dataset.id));}
 const nav=app.querySelector('nav');if(nav&&!nav.querySelector('.valle-qr-link')&&(/pedidos y cobros|análisis inteligente|administraci[oó]n|caja/i.test(nav.textContent)||app.querySelector('button[data-action="cash"]')))nav.append(link());
}
function start(){const app=document.getElementById('app');if(app){new MutationObserver(update).observe(app,{childList:true,subtree:true});update();}}
if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',start);else start();})();
