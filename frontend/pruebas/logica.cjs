// Tests de lógica cliente sin navegador ni PostgreSQL. Ejecutar con Node 18+.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const {webcrypto} = require('node:crypto');
const els = new Map(), storage = new Map();
const ctx = vm.createContext({console, assert, crypto:webcrypto, AbortController, setTimeout:()=>1, clearTimeout:()=>{},setInterval:()=>{},document:{querySelector(s){if(!els.has(s))els.set(s,{innerHTML:'',textContent:'',classList:{add(){},remove(){}},addEventListener(){}});return els.get(s)}},localStorage:{getItem:k=>storage.get(k)||null,setItem:(k,v)=>storage.set(k,v)},fetch:null});
const tests = `
(async()=>{
 assert.ok(app.innerHTML.includes('Bienvenido'));
 assert.equal(esc('<script>'), '&lt;script&gt;');
 assert.match(uuid(), /^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/);
 user={id:'mesero-demo',rol:'mesero',nombre:'Demo'};token='fixture';view='nuevo';
 data={menu:{productos:[{id:'PROD-01',nombre:'Silpancho',area:'cocina',precio:'28.00'}]},mesas:[{numero:3}]};cart={'PROD-01':2};draft={nombre:'Ana',apellido:'Prueba',modalidad:'mesa',mesa:'3',observaciones:''};
 assert.ok(newOrder().includes('Bs 56.00'));assert.ok(newOrder().includes('Apellido'));assert.ok(newOrder().includes('required'));
 assert.ok(!newOrder().includes('Envases previstos'));
 user.rol='cajero';
 draft.modalidad='para_llevar';
 data.menu.productos.push(
   {id:'PROD-03',nombre:'Trancapecho',area:'cocina',precio:'22.00'},
   {id:'PROD-05',nombre:'Soda',area:'barra',precio:'8.00'}
 );
 cart={'PROD-01':4,'PROD-03':4,'PROD-05':2};
 assert.ok(newOrder().includes('Bs 216.00'));
 assert.ok(newOrder().includes('Envases previstos al confirmar: <strong>8</strong>'));
 cart={'PROD-05':2};
 assert.ok(!newOrder().includes('Envases previstos'));
 user.rol='mesero';
 const p={uuid:uuid(),nombre_cliente:'Ana',apellido_cliente:'Prueba',modalidad:'mesa',mesa:3,detalles:[{producto_id:'PROD-01',cantidad:2,precio_unitario_esperado:'28.00'}]};
 saveQueue([{p,estado:'pendiente'}]);let seen=[];
 globalThis.fetch=async(path,o)=>{seen.push(JSON.parse(o.body).pedidos[0].uuid);throw Error('sin red')};
 await syncQueue();assert.equal(queue().length,1);
 globalThis.fetch=async(path,o)=>{seen.push(JSON.parse(o.body).pedidos[0].uuid);return {ok:true,json:async()=>({resultados:[{uuid:p.uuid,estado:'sincronizado'}]})}};
 await syncQueue();assert.equal(queue().length,0);assert.deepEqual(seen,[p.uuid,p.uuid]);
 saveQueue([{p,estado:'pendiente'}]);globalThis.fetch=async()=>({ok:true,json:async()=>({resultados:[{uuid:p.uuid,estado:'rechazado',codigo:'stock_insuficiente',mensaje:'Sin stock'}]})});await syncQueue();assert.equal(queue()[0].estado,'conflicto');
 for(const role of Object.keys(navs)){user={id:role,rol:role,nombre:'Demo'};view=navs[role][0][0];data={};shell();assert.ok(app.innerHTML.includes('ValleOS'));}
 assert.ok(resultCard({ia:{estado:'no_disponible',motivo:'IA sin configurar'}}).includes('No se simulan respuestas'));
 const comparison={tradicional:{duracion_ms:1,resultado:{alertas:[{insumo_id:'INS-01'},{insumo_id:'INS-11'}],ajustes:[{producto_id:'PROD-02'}]}},ia:{estado:'generado',duracion_ms:250,resultado:{recomendaciones:[{referencia:'INS-01'},{referencia:'INS-01'},{referencia:'PROD-02'},{referencia:'general'}]}}};
 const evidence=comparisonEvidence(comparison);assert.ok(evidence.includes('2/3'));assert.ok(evidence.includes('INS-11'));assert.ok(evidence.includes('250 ms'));assert.ok(evidence.includes('no exactitud'));
 assert.equal(comparisonEvidence({tradicional:comparison.tradicional,ia:{estado:'no_disponible'}}),'');
 assert.ok(comparisonEvidence({...comparison,tradicional:{duracion_ms:0,resultado:{alertas:[],ajustes:[]}}}).includes('No aplica'));
 console.log('PASS: comparación, cobertura de IDs únicos, ausencia de IA y sin alertas');
 console.log('PASS: UUID, escape, total estimado, nombre/apellido, cola y reintento, conflicto, 5 roles y ausencia de IA');
})()`;
vm.runInContext(fs.readFileSync(require('node:path').join(__dirname,'../web/app.js'),'utf8')+'\n'+tests,ctx).catch(e=>{console.error(e);process.exitCode=1});
