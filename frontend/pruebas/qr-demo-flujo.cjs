// Prueba de integración de la lógica JS con DOM mínimo y API simulados.
const assert=require('node:assert/strict');const vm=require('node:vm');const fs=require('node:fs');const path=require('node:path');
const pid='11111111-1111-4111-8111-111111111111';let payment=null,enabled=true,creates=0;
const nodes=new Map();const storage=new Map();
function make(){return {hidden:false,disabled:false,value:'',textContent:'',children:[],events:{},classList:{toggle(){}},addEventListener(k,f){this.events[k]=f},replaceChildren(){this.children=[];this.value=''},append(o){this.children.push(o);if(this.children.length===1)this.value=o.value},getContext(){return {fillRect(){}}},reset(){}};}
const get=id=>{if(!nodes.has(id))nodes.set(id,make());return nodes.get(id)};
const document={getElementById:get,createElement:make};const sessionStorage={getItem:k=>storage.get(k)||null,setItem:(k,v)=>storage.set(k,v),removeItem:k=>storage.delete(k)};
const fetch=async(url,o)=>{const p=url.split('?')[0];const body=o.body?JSON.parse(o.body):{};let data;
if(p.endsWith('/auth/login'))data={token:'mock',usuario:{id:'caja',rol:'cajero',nombre:'Demo'}};
else if(p.endsWith('/estado/servicios'))data={qr_simulado:enabled};
else if(p.endsWith('/pedidos'))data=[{uuid:pid,numero:'PED-101',estado:'aceptado',estado_pago:payment?.estado||'pendiente',total:'28.00'}];
else if(p.endsWith('/pagos/qr')){creates++;payment={id:body.uuid,metodo:'qr_simulado',estado:'esperando_confirmacion',importe:'28.00'};data=payment&&{simulacion:true,pago:payment};}
else if(p.endsWith('/simular')){payment.estado=body.estado;data=payment;}
else if(p.endsWith('/pagos'))data=payment?[payment]:[];else if(p.includes('/pagos/'))data=payment;else data={ok:true};
return {ok:true,json:async()=>JSON.parse(JSON.stringify(data))};};
const ctx=vm.createContext({document,sessionStorage,fetch,URLSearchParams,location:{search:'?pedido='+pid},crypto:require('node:crypto').webcrypto,AbortController,setTimeout,clearTimeout,confirm:()=>true,FormData:class{*[Symbol.iterator](){yield ['usuario','cajero'];yield ['password','demo'];}}});
for(const f of ['qr-demo-encoder.js','qr-demo.js'])vm.runInContext(fs.readFileSync(path.join(__dirname,'../web',f),'utf8'),ctx);
const tick=()=>new Promise(r=>setImmediate(r));
async function fire(id,event='click'){await get(id).events[event]({preventDefault(){},target:get(id)});for(let i=0;i<20;i++)await tick();}
(async()=>{await fire('loginForm','submit');assert.equal(get('orders').value,pid);assert.equal(get('generate').disabled,false);await fire('generate');assert.equal(creates,1);assert.equal(get('payment').hidden,false);assert.equal(get('code').hidden,false);assert.match(get('paymentState').textContent,/esperando confirmacion/);await fire('load');assert.equal(creates,1);assert.equal(get('code').hidden,false);await fire('confirm');assert.equal(payment.estado,'confirmado');assert.match(get('paymentState').textContent,/confirmado/);assert.equal(get('code').hidden,true);assert.equal(creates,1);enabled=false;payment=null;await fire('load');assert.equal(get('generate').disabled,true);assert.match(get('availability').textContent,/deshabilitado/);console.log('Flujo QR: generación, recuperación sin duplicar, confirmación y bandera deshabilitada OK (DOM y API simulados).');})().catch(e=>{console.error(e);process.exitCode=1;});
