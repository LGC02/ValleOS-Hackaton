"""Smoke test de UI con backend simulado; no toca PostgreSQL. Requiere playwright y Chromium."""
import json, os, subprocess, threading, time, urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from playwright.sync_api import sync_playwright
ROOT = Path(__file__).resolve().parents[1]
PRODUCT = {'id':'PROD-01','nombre':'Silpancho Clásico','area':'cocina','precio':'28.00'}
orders=[]; commands=[]; fail_sync=False; payloads=[]
class Mock(BaseHTTPRequestHandler):
    def log_message(self,*args): pass
    def reply(self,obj,status=200):
        self.send_response(status);self.send_header('Content-Type','application/json');self.end_headers();self.wfile.write(json.dumps(obj).encode())
    def body(self): return json.loads(self.rfile.read(int(self.headers.get('Content-Length',0))) or b'{}')
    def do_GET(self):
        p=self.path.split('?')[0].removeprefix('/api/v1/')
        obj={'menu':{'version':1,'productos':[PRODUCT]},'mesas':[{'numero':3,'activo':True}], 'pedidos':orders,'comandas':commands,'inventario':[{'id':'INS-01','nombre':'Carne de res','unidad':'g','stock':2500,'stock_minimo':1500,'costo_unitario':'0.0480','alerta':False}], 'inventario/alertas':[],'costos/productos':[{'id':'PROD-01','nombre':'Silpancho Clásico','precio':'28.00','costo':'11.40','costo_para_llevar':'12.20','margen_bruto':'59.3'}],'reportes/ventas':[{'pedidos_nuevos':'0','importe_cobrado':'0'}],'reportes/rentabilidad':[{'ganancia_bruta_teorica':'0'}],'estado/servicios':{'ia_configurada':False},'analisis':[]}.get(p,[])
        self.reply(obj)
    def do_POST(self):
        global fail_sync
        p=self.path.removeprefix('/api/v1/');b=self.body()
        if p=='auth/login':
            role=b['usuario'];self.reply({'token':'fixture','usuario':{'id':role,'usuario':role,'nombre':'Demo '+role,'rol':role}})
        elif p=='sincronizacion/pedidos':
            payloads.extend(b['pedidos']);
            if fail_sync:self.reply({'error':{'mensaje':'Sin servidor'}},502);return
            results=[]
            for x in b['pedidos']:
                if not any(y['uuid']==x['uuid'] for y in orders):
                    o={**x,'numero':'PED-101','total':'56.00','estado':'aceptado','estado_pago':'pendiente','detalles':[{'nombre_producto':PRODUCT['nombre'],'cantidad':2,'subtotal':'56.00'}]};orders.append(o);commands.append({'id':x['uuid'],'numero':'PED-101','mesa':3,'area':'cocina','estado':'pendiente','detalles':o['detalles']})
                results.append({'uuid':x['uuid'],'estado':'sincronizado'})
            self.reply({'resultados':results})
        elif p=='analisis/comparar':self.reply({'tradicional':{'resultado':{'regla':'Regla tradicional','alertas':[],'ajustes':[],'limitacion':'Revisión humana'}},'ia':{'estado':'no_disponible','motivo':'IA sin configurar'}})
        else:self.reply({'ok':True})
    def do_PATCH(self):
        b=self.body();commands[0]['estado']=b['estado'];self.reply(commands[0])
server=ThreadingHTTPServer(('127.0.0.1',0),Mock);threading.Thread(target=server.serve_forever,daemon=True).start()
proc=subprocess.Popen(['go','run','.','-addr','127.0.0.1:5179','-backend',f'http://127.0.0.1:{server.server_port}'],cwd=ROOT,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,start_new_session=True)
try:
    for _ in range(100):
        try:urllib.request.urlopen('http://127.0.0.1:5179',timeout=.2);break
        except Exception:time.sleep(.1)
    with sync_playwright() as p:
        browser=p.chromium.launch(executable_path=os.getenv('CHROMIUM','/usr/bin/chromium'),args=['--no-sandbox']);page=browser.new_page(viewport={'width':1100,'height':850});errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
        def login(role):
            page.goto('http://127.0.0.1:5179');page.get_by_label('Usuario',exact=True).fill(role);page.get_by_label('Contraseña',exact=True).fill('demo-password');page.get_by_role('button',name='Ingresar').click()
        login('mesero');page.get_by_role('button',name='Agregar',exact=True).wait_for();page.get_by_label('Nombre',exact=True).fill('Ana');page.get_by_label('Apellido',exact=True).fill('Prueba');page.get_by_role('button',name='Agregar',exact=True).click();page.get_by_role('button',name='+',exact=True).click();assert page.get_by_label('Nombre',exact=True).input_value()=='Ana';fail_sync=True;page.get_by_role('button',name='Guardar y enviar pedido').click();page.get_by_text('Sin servidor; cola conservada').wait_for();page.get_by_role('button',name='Sincronización',exact=True).click();page.get_by_text('Ana Prueba',exact=True).wait_for();fail_sync=False;page.get_by_role('button',name='Reintentar sincronización').click();page.get_by_text('Pedido confirmado por el servidor').wait_for();assert payloads[0]['uuid']==payloads[-1]['uuid'];assert payloads[-1]['apellido_cliente']=='Prueba';page.get_by_role('button',name='Mis pedidos').click();page.get_by_text('PED-101 · Ana Prueba',exact=False).wait_for();print('PASS mesero: pedido, nombre/apellido, cola, reintento mismo UUID')
        login('cocina');page.get_by_role('button',name='Iniciar preparación').click();page.get_by_role('button',name='Marcar listo').click();page.get_by_text('listo',exact=True).first.wait_for();print('PASS cocina: estados de preparación');
        login('barra');page.get_by_role('heading',name='Barra',exact=True).wait_for();print('PASS barra: inicio de sesión y vista');
        login('cajero');page.get_by_role('button',name='Pedidos y cobros').click();page.get_by_text('PED-101 · Ana Prueba',exact=False).wait_for();page.get_by_text('PED-101 · Ana Prueba',exact=False).click();page.get_by_role('button',name='Cobrar efectivo').wait_for();print('PASS caja: acceso al cobro');
        login('administrador');page.get_by_role('button',name='Inventario',exact=True).click();page.get_by_text('Carne de res',exact=True).wait_for();page.get_by_role('button',name='Análisis inteligente').click();page.get_by_role('button',name='Comparar con IA').click();page.get_by_text('IA sin configurar',exact=True).wait_for();print('PASS administración: inventario y comparación sin IA');
        assert not errors,errors;browser.close()
finally:
    import signal
    os.killpg(proc.pid,signal.SIGTERM);proc.wait();server.shutdown()
