"""Prueba del navegador contra una API simulada; no utiliza datos reales."""
from pathlib import Path
from http.server import ThreadingHTTPServer, SimpleHTTPRequestHandler
from threading import Thread
from functools import partial
from playwright.sync_api import sync_playwright
import json
base=Path(__file__).resolve().parents[1]/'web'
pid='11111111-1111-4111-8111-111111111111'
state={'payment':None,'enabled':True,'creates':0}
class Handler(SimpleHTTPRequestHandler):
 def log_message(self,*args): pass
 def respond(self,data):
  raw=json.dumps(data).encode();self.send_response(200);self.send_header('Content-Type','application/json');self.send_header('Content-Length',str(len(raw)));self.end_headers();self.wfile.write(raw)
 def do_GET(self):
  path=self.path.split('?')[0]
  if path=='/api/v1/estado/servicios':return self.respond({'qr_simulado':state['enabled']})
  if path=='/api/v1/pedidos':return self.respond([{'uuid':pid,'numero':'PED-101','nombre_cliente':'Demo','apellido_cliente':'Prueba','estado':'aceptado','estado_pago':state['payment']['estado'] if state['payment'] else 'pendiente','total':'28.00'}])
  if path.endswith('/pagos'):return self.respond([state['payment']] if state['payment'] else [])
  if path.startswith('/api/v1/pagos/'):return self.respond(state['payment'])
  return super().do_GET()
 def do_POST(self):
  data=json.loads(self.rfile.read(int(self.headers.get('Content-Length',0))) or b'{}')
  if self.path.endswith('/auth/login'):return self.respond({'token':'demo','usuario':{'id':'demo','nombre':'Caja Demo','rol':'cajero'}})
  if self.path.endswith('/pagos/qr'):
   state['creates']+=1;state['payment']={'id':data['uuid'],'metodo':'qr_simulado','importe':'28.00','estado':'esperando_confirmacion'};return self.respond({'simulacion':True,'pago':state['payment']})
  if self.path.endswith('/simular'):
   state['payment']['estado']=data['estado'];return self.respond(state['payment'])
  return self.respond({'ok':True})
server=ThreadingHTTPServer(('127.0.0.1',0),partial(Handler,directory=str(base)))
Thread(target=server.serve_forever,daemon=True).start()
try:
 with sync_playwright() as p:
  browser=p.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox','--disable-dev-shm-usage'])
  page=browser.new_page();page.on('dialog',lambda d:d.accept());url=f'http://127.0.0.1:{server.server_port}/qr-demo.html?pedido={pid}'
  def login():
   page.goto(url);page.locator('input[name=usuario]').fill('cajero');page.locator('input[name=password]').fill('demo');page.locator('#loginForm button').click();page.wait_for_function("document.querySelector('#orders').value !== ''")
  login();page.locator('#generate').click();page.locator('#code').wait_for(state='visible');assert state['creates']==1
  login();page.locator('#code').wait_for(state='visible');assert state['creates']==1
  page.locator('#confirm').click();page.wait_for_function("document.querySelector('#paymentState').textContent.includes('confirmado')");assert state['payment']['estado']=='confirmado';assert state['creates']==1
  state['enabled']=False;state['payment']=None;login();assert page.locator('#generate').is_disabled();assert 'deshabilitado' in page.locator('#availability').inner_text().lower()
  browser.close();print('Navegador: generación, recuperación sin duplicados, confirmación y bandera deshabilitada OK (API simulada).')
finally:server.shutdown()
