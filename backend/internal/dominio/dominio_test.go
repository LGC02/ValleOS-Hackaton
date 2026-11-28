package dominio

import (
	"encoding/json"
	"os"
	"testing"
)

func fixtures(t *testing.T) (map[string]Producto, map[string]Insumo) {
	t.Helper()
	var data struct {
		Productos []struct {
			Producto
			Precio string `json:"precio"`
		} `json:"productos"`
		Insumos []struct {
			Insumo
			Costo string `json:"costo_unitario"`
		} `json:"insumos"`
	}
	b, e := os.ReadFile("../../../datos/oficiales/datos.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &data); e != nil {
		t.Fatal(e)
	}
	p := map[string]Producto{}
	i := map[string]Insumo{}
	for _, v := range data.Productos {
		v.Producto.Precio, e = Parse(v.Precio)
		if e != nil {
			t.Fatal(e)
		}
		p[v.ID] = v.Producto
	}
	for _, v := range data.Insumos {
		v.Insumo.Costo, e = Parse(v.Costo)
		if e != nil {
			t.Fatal(e)
		}
		i[v.ID] = v.Insumo
	}
	return p, i
}
func escenario(t *testing.T) struct {
	Precio  string            `json:"precio_carne"`
	Pedidos []Pedido          `json:"pedidos"`
	Totales []string          `json:"totales"`
	Stock   map[string]int64  `json:"stock_final"`
	Costos  map[string]string `json:"costos_actualizados"`
} {
	t.Helper()
	var d struct {
		Precio  string            `json:"precio_carne"`
		Pedidos []Pedido          `json:"pedidos"`
		Totales []string          `json:"totales"`
		Stock   map[string]int64  `json:"stock_final"`
		Costos  map[string]string `json:"costos_actualizados"`
	}
	b, e := os.ReadFile("../../../datos/evaluacion/escenario.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &d); e != nil {
		t.Fatal(e)
	}
	return d
}
func TestEscenarioOficialDeterminista(t *testing.T) {
	p, i := fixtures(t)
	d := escenario(t)
	if len(p) != 5 || len(i) != 13 {
		t.Fatal("catálogo")
	}
	for id, want := range map[string]string{"PROD-01": "11.40", "PROD-02": "15.40", "PROD-03": "9.55", "PROD-04": "3.60", "PROD-05": "4.50"} {
		got, e := Costo(p[id], i, false)
		if e != nil || got.Bs() != want {
			t.Fatalf("base %s: %s %v", id, got.Bs(), e)
		}
	}
	x := i["INS-01"]
	x.Costo, _ = Parse(d.Precio)
	i[x.ID] = x
	for id, want := range d.Costos {
		got, e := Costo(p[id], i, false)
		if e != nil || got.Bs() != want {
			t.Fatalf("actualizado %s: %s %v", id, got.Bs(), e)
		}
	}
	for id, want := range map[string]string{"PROD-01": "55.3", "PROD-02": "51.4", "PROD-03": "52.6"} {
		c, _ := Costo(p[id], i, false)
		if got := Margen(p[id].Precio, c); got != want {
			t.Fatal(id, got, want)
		}
	}
	var total, costo Dinero
	for n, o := range d.Pedidos {
		if e := Validar(&o); e != nil {
			t.Fatal(e)
		}
		r, e := Calcular(o, p, i)
		if e != nil {
			t.Fatal(e)
		}
		if r.Total.Bs() != d.Totales[n] {
			t.Fatal(n, r.Total.Bs())
		}
		if n == 1 && r.Consumo["INS-13"] != 8 {
			t.Fatal("envases", r.Consumo)
		}
		if n != 1 && r.Consumo["INS-13"] != 0 {
			t.Fatal("envase incorrecto")
		}
		for id, q := range r.Consumo {
			v := i[id]
			v.Stock -= q
			i[id] = v
		}
		total += r.Total
		costo += r.Costo
	}
	if total.Bs() != "504.00" || costo.Bs() != "233.75" {
		t.Fatal(total.Bs(), costo.Bs())
	}
	alerts := map[string]bool{}
	for id, v := range i {
		if v.Stock != d.Stock[id] {
			t.Fatalf("stock %s: %d != %d", id, v.Stock, d.Stock[id])
		}
		if v.Stock < v.Minimo {
			alerts[id] = true
		}
	}
	if len(alerts) != 2 || !alerts["INS-01"] || !alerts["INS-11"] {
		t.Fatal(alerts)
	}
	t.Log("Escenario determinista: Bs 504.00; costo Bs 233.75; carne 440g; naranja 500g; envases 92; dos alertas")
}
func TestValidacionesYConflictos(t *testing.T) {
	d := escenario(t)
	p, i := fixtures(t)
	o := d.Pedidos[0]
	o.Nombre = " "
	if Validar(&o) == nil {
		t.Fatal("nombre vacío")
	}
	o = d.Pedidos[0]
	o.Apellido = ""
	if Validar(&o) == nil {
		t.Fatal("apellido vacío")
	}
	o = d.Pedidos[0]
	o.Nombre = "María-José"
	o.Apellido = "De la Peña"
	if e := Validar(&o); e != nil {
		t.Fatal(e)
	}
	o.Mesa = nil
	if Validar(&o) == nil {
		t.Fatal("mesa")
	}
	o = d.Pedidos[0]
	o.Detalles = append([]Detalle(nil), o.Detalles...)
	o.Detalles[0].PrecioEsperado = "27.00"
	if _, e := Calcular(o, p, i); e == nil {
		t.Fatal("precio antiguo")
	}
	o = d.Pedidos[0]
	x := i["INS-01"]
	x.Stock = 1
	i[x.ID] = x
	if _, e := Calcular(o, p, i); e == nil {
		t.Fatal("stock insuficiente")
	}
}
func TestDecimal(t *testing.T) {
	for in, want := range map[string]string{"9.5450": "9.55", "10.425": "10.43", "0.005": "0.01", "0.0049": "0.00"} {
		d, e := Parse(in)
		if e != nil || d.Bs() != want {
			t.Fatal(in, d.Bs(), e)
		}
	}
	for _, s := range []string{"NaN", "1e3", "1,20", "-1", "0.00001", "9999999999"} {
		if _, e := Parse(s); e == nil {
			t.Fatal(s)
		}
	}
	if !TransicionComanda("pendiente", "en_preparacion") || !TransicionComanda("en_preparacion", "listo") || TransicionComanda("pendiente", "listo") || TransicionComanda("listo", "pendiente") {
		t.Fatal("estado")
	}
}
