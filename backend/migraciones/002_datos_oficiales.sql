INSERT INTO proveedores(id,nombre) VALUES
('PROV-01','Frigorífico del Valle'),
('PROV-02','Abarrotes Central'),
('PROV-03','Agrícola Quillacollo'),
('PROV-04','Avícola Tunari'),
('PROV-05','Panadería La Espiga'),
('PROV-06','Frutas del Trópico'),
('PROV-07','Embotelladora Boliviana'),
('PROV-08','EcoEmpaques SRL');
INSERT INTO insumos(id,nombre,unidad,proveedor_id,costo_unitario,stock,stock_minimo) VALUES
('INS-01','Carne de res (filete para apanar)','g','PROV-01','0.0480',2500,1500),
('INS-02','Arroz blanco','g','PROV-02','0.0080',5000,2000),
('INS-03','Papa blanca','g','PROV-03','0.0060',6000,2500),
('INS-04','Huevo fresco de granja','unidad','PROV-04','0.9000',60,24),
('INS-05','Pan molido (para apanar)','g','PROV-05','0.0140',2000,800),
('INS-06','Pan marraqueta / redondo grande','unidad','PROV-05','1.2000',30,12),
('INS-07','Tomate fresco (para sarza)','g','PROV-03','0.0080',2500,1000),
('INS-08','Cebolla roja (para sarza)','g','PROV-03','0.0070',2000,800),
('INS-09','Locoto fresco (para sarza)','g','PROV-03','0.0150',600,200),
('INS-10','Aceite vegetal de fritura','ml','PROV-02','0.0160',4000,1500),
('INS-11','Naranja fresca para jugo','g','PROV-06','0.0072',3500,2000),
('INS-12','Soda / Gaseosa botella 500 ml','unidad','PROV-07','4.5000',48,20),
('INS-13','Envase desechable (solo para llevar)','unidad','PROV-08','0.8000',100,30);
INSERT INTO productos(id,nombre,area,precio) VALUES
('PROD-01','Silpancho Clásico Cochabambino','cocina','28.00'),
('PROD-02','Silpancho Especial (Doble Huevo y Extra Carne)','cocina','35.00'),
('PROD-03','Trancapecho (Silpancho en Pan)','cocina','22.00'),
('PROD-04','Jugo de Naranja Natural (400 ml)','barra','10.00'),
('PROD-05','Soda / Gaseosa Personal (500 ml)','barra','8.00');
INSERT INTO recetas(producto_id,insumo_id,cantidad) VALUES
('PROD-01','INS-01',140),
('PROD-01','INS-02',120),
('PROD-01','INS-03',180),
('PROD-01','INS-04',1),
('PROD-01','INS-05',30),
('PROD-01','INS-07',50),
('PROD-01','INS-08',30),
('PROD-01','INS-09',10),
('PROD-01','INS-10',35),
('PROD-02','INS-01',200),
('PROD-02','INS-02',120),
('PROD-02','INS-03',180),
('PROD-02','INS-04',2),
('PROD-02','INS-05',40),
('PROD-02','INS-07',50),
('PROD-02','INS-08',30),
('PROD-02','INS-09',10),
('PROD-02','INS-10',40),
('PROD-03','INS-06',1),
('PROD-03','INS-01',110),
('PROD-03','INS-02',60),
('PROD-03','INS-03',80),
('PROD-03','INS-04',1),
('PROD-03','INS-05',25),
('PROD-03','INS-07',30),
('PROD-03','INS-08',20),
('PROD-03','INS-09',5),
('PROD-03','INS-10',25),
('PROD-04','INS-11',500),
('PROD-05','INS-12',1);
INSERT INTO mesas(numero) SELECT generate_series(1,10);
INSERT INTO precios_historicos(id,insumo_id,proveedor_id,fecha,precio_unitario,observacion,aplicado) VALUES
('PH-01','INS-01','PROV-01','2026-11-06T00:00:00-04:00','0.0460','Inicio de mes',true),
('PH-02','INS-01','PROV-01','2026-11-13T00:00:00-04:00','0.0480','Ajuste quincenal',true),
('PH-03','INS-01','PROV-01','2026-11-20T00:00:00-04:00','0.0480','Estable',true),
('PH-04','INS-01','PROV-01','2026-11-27T00:00:00-04:00','0.0560','Alza caso práctico',false),
('PH-05','INS-03','PROV-03','2026-11-10T00:00:00-04:00','0.0055','Papa blanca',true),
('PH-06','INS-03','PROV-03','2026-11-20T00:00:00-04:00','0.0060','Papa blanca',true),
('PH-07','INS-04','PROV-04','2026-11-12T00:00:00-04:00','0.8500','Huevo fresco',true),
('PH-08','INS-04','PROV-04','2026-11-22T00:00:00-04:00','0.9000','Huevo fresco',true),
('PH-09','INS-10','PROV-02','2026-11-15T00:00:00-04:00','0.0160','Aceite vegetal',true),
('PH-10','INS-11','PROV-06','2026-11-15T00:00:00-04:00','0.0072','Naranja fresca',true);
INSERT INTO mermas(id,insumo_id,cantidad,motivo,fecha,historico) VALUES
('MER-01','INS-07',250,'Tomate sobre-madurado descartado en limpieza','2026-11-22T00:00:00-04:00',true),
('MER-02','INS-08',180,'Descarte de capas externas dañadas','2026-11-23T00:00:00-04:00',true),
('MER-03','INS-10',350,'Recambio de aceite quemado en freidora','2026-11-24T00:00:00-04:00',true),
('MER-04','INS-04',2,'Huevos quebrados durante recepción','2026-11-25T00:00:00-04:00',true),
('MER-05','INS-11',400,'Naranjas con daño en cáscara','2026-11-26T00:00:00-04:00',true),
('MER-06','INS-01',180,'Recorte de nervios y grasa no aprovechable','2026-11-27T00:00:00-04:00',true);
INSERT INTO pedidos(id,numero,modalidad,mesa,creado,actualizado,estado,total,historico) VALUES
('00000000-0000-4000-8000-000000000098','PED-098','mesa',2,'2026-11-27T13:10:00-04:00','2026-11-27T13:10:00-04:00','entregado',76,true);
INSERT INTO detalles_pedido(pedido_id,producto_id,nombre_producto,area,cantidad,precio_unitario) VALUES
('00000000-0000-4000-8000-000000000098','PROD-01','Silpancho Clásico Cochabambino','cocina',2,'28.00'),
('00000000-0000-4000-8000-000000000098','PROD-04','Jugo de Naranja Natural (400 ml)','barra',2,'10.00');
INSERT INTO pedidos(id,numero,modalidad,mesa,creado,actualizado,estado,total,historico) VALUES
('00000000-0000-4000-8000-000000000099','PED-099','para_llevar',NULL,'2026-11-27T13:25:00-04:00','2026-11-27T13:25:00-04:00','entregado',70,true);
INSERT INTO detalles_pedido(pedido_id,producto_id,nombre_producto,area,cantidad,precio_unitario) VALUES
('00000000-0000-4000-8000-000000000099','PROD-02','Silpancho Especial (Doble Huevo y Extra Carne)','cocina',2,'35.00');
INSERT INTO pedidos(id,numero,modalidad,mesa,creado,actualizado,estado,total,historico) VALUES
('00000000-0000-4000-8000-000000000100','PED-100','mesa',4,'2026-11-27T13:40:00-04:00','2026-11-27T13:40:00-04:00','entregado',66,true);
INSERT INTO detalles_pedido(pedido_id,producto_id,nombre_producto,area,cantidad,precio_unitario) VALUES
('00000000-0000-4000-8000-000000000100','PROD-03','Trancapecho (Silpancho en Pan)','cocina',3,'22.00');
