// Package dominio contains the deterministic rules, without network or database.
package dominio

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Dinero stores ten-thousandths of one boliviano, never binary floating point.
type Dinero int64

func (d Dinero) String() string {
	n := int64(d)
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	return fmt.Sprintf("%s%d.%04d", sign, n/10000, n%10000)
}
func (d Dinero) Centavos() int64 {
	if d < 0 {
		return -((-int64(d) + 50) / 100)
	}
	return (int64(d) + 50) / 100
}
func (d Dinero) Bs() string {
	c := d.Centavos()
	sign := ""
	if c < 0 {
		sign = "-"
		c = -c
	}
	return fmt.Sprintf("%s%d.%02d", sign, c/100, c%100)
}

var decimal = regexp.MustCompile(`^[0-9]{1,9}(\.[0-9]{1,4})?$`)

func Parse(s string) (Dinero, error) {
	if !decimal.MatchString(s) {
		return 0, errors.New("importe decimal inválido; use hasta cuatro decimales")
	}
	p := strings.Split(s, ".")
	a, _ := strconv.ParseInt(p[0], 10, 64)
	b := int64(0)
	if len(p) == 2 {
		b, _ = strconv.ParseInt(p[1]+strings.Repeat("0", 4-len(p[1])), 10, 64)
	}
	return Dinero(a*10000 + b), nil
}
func Margen(precio, costo Dinero) string {
	if precio <= 0 {
		return "0.0"
	}
	n := int64(precio-costo) * 1000
	p := int64(precio)
	if n < 0 {
		v := (-n + p/2) / p
		return fmt.Sprintf("-%d.%d", v/10, v%10)
	}
	v := (n + p/2) / p
	return fmt.Sprintf("%d.%d", v/10, v%10)
}

type Insumo struct {
	ID        string `json:"id"`
	Nombre    string `json:"nombre"`
	Unidad    string `json:"unidad"`
	Proveedor string `json:"proveedor_id"`
	Costo     Dinero `json:"-"`
	Stock     int64  `json:"stock"`
	Minimo    int64  `json:"stock_minimo"`
}
type Producto struct {
	ID     string           `json:"id"`
	Nombre string           `json:"nombre"`
	Area   string           `json:"area"`
	Precio Dinero           `json:"-"`
	Receta map[string]int64 `json:"receta"`
}
type Detalle struct {
	ProductoID     string `json:"producto_id"`
	Cantidad       int64  `json:"cantidad"`
	PrecioEsperado string `json:"precio_unitario_esperado"`
	Observaciones  string `json:"observaciones,omitempty"`
}
type Pedido struct {
	UUID          string    `json:"uuid"`
	Nombre        string    `json:"nombre_cliente"`
	Apellido      string    `json:"apellido_cliente"`
	Modalidad     string    `json:"modalidad"`
	Mesa          *int      `json:"mesa"`
	Detalles      []Detalle `json:"detalles"`
	Observaciones string    `json:"observaciones,omitempty"`
	Dispositivo   string    `json:"dispositivo_id,omitempty"`
	FechaLocal    string    `json:"fecha_local,omitempty"`
}
type Linea struct {
	ProductoID    string
	Nombre        string
	Area          string
	Cantidad      int64
	Precio        Dinero
	Costo         Dinero
	Observaciones string
}
type Calculo struct {
	Lineas  []Linea
	Consumo map[string]int64
	Total   Dinero
	Costo   Dinero
}
type Error struct {
	Codigo  string
	Mensaje string
	HTTP    int
}

func (e *Error) Error() string                 { return e.Mensaje }
func E(http int, codigo, mensaje string) error { return &Error{codigo, mensaje, http} }

var uuid = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func UUID(s string) bool { return uuid.MatchString(s) }
func nombre(s string) bool {
	if !utf8.ValidString(s) || utf8.RuneCountInString(s) > 100 || strings.TrimSpace(s) == "" {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
func Validar(p *Pedido) error {
	p.Nombre = strings.TrimSpace(p.Nombre)
	p.Apellido = strings.TrimSpace(p.Apellido)
	p.UUID = strings.ToLower(p.UUID)
	if !UUID(p.UUID) || !nombre(p.Nombre) || !nombre(p.Apellido) {
		return E(400, "pedido_invalido", "UUID, nombre y apellido del cliente son obligatorios y válidos")
	}
	if p.Modalidad != "mesa" && p.Modalidad != "para_llevar" {
		return E(400, "modalidad_invalida", "modalidad debe ser mesa o para_llevar")
	}
	if (p.Modalidad == "mesa" && (p.Mesa == nil || *p.Mesa <= 0)) || (p.Modalidad == "para_llevar" && p.Mesa != nil) {
		return E(400, "mesa_invalida", "mesa obligatoria solo para modalidad mesa")
	}
	if len(p.Detalles) == 0 || len(p.Detalles) > 50 || len(p.Observaciones) > 1000 || len(p.Dispositivo) > 128 {
		return E(400, "pedido_invalido", "detalles u observaciones fuera de límites")
	}
	for _, l := range p.Detalles {
		if l.Cantidad < 1 || l.Cantidad > 100 || len(l.Observaciones) > 500 || len(l.ProductoID) > 40 {
			return E(400, "detalle_invalido", "cantidad o detalle inválido")
		}
		if _, e := Parse(l.PrecioEsperado); e != nil {
			return E(400, "precio_esperado_invalido", "precio_unitario_esperado obligatorio y decimal")
		}
	}
	return nil
}
func Costo(p Producto, ins map[string]Insumo, llevar bool) (Dinero, error) {
	var c Dinero
	if len(p.Receta) == 0 {
		return 0, errors.New("producto sin receta")
	}
	for id, q := range p.Receta {
		i, ok := ins[id]
		if !ok || q <= 0 {
			return 0, errors.New("receta inválida")
		}
		c += Dinero(q) * i.Costo
	}
	if llevar && p.Area == "cocina" {
		i, ok := ins["INS-13"]
		if !ok {
			return 0, errors.New("falta envase")
		}
		c += i.Costo
	}
	return c, nil
}
func Calcular(p Pedido, prod map[string]Producto, ins map[string]Insumo) (Calculo, error) {
	c := Calculo{Consumo: map[string]int64{}}
	for _, d := range p.Detalles {
		pr, ok := prod[d.ProductoID]
		if !ok {
			return c, E(400, "producto_invalido", "producto no disponible: "+d.ProductoID)
		}
		esperado, e := Parse(d.PrecioEsperado)
		if e != nil || esperado != pr.Precio {
			return c, E(409, "precio_cambiado", fmt.Sprintf("%s precio vigente Bs %s", pr.ID, pr.Precio.Bs()))
		}
		cu, e := Costo(pr, ins, p.Modalidad == "para_llevar")
		if e != nil {
			return c, e
		}
		c.Lineas = append(c.Lineas, Linea{pr.ID, pr.Nombre, pr.Area, d.Cantidad, pr.Precio, cu, d.Observaciones})
		c.Total += Dinero(d.Cantidad) * pr.Precio
		c.Costo += Dinero(d.Cantidad) * cu
		for id, q := range pr.Receta {
			c.Consumo[id] += q * d.Cantidad
		}
		if p.Modalidad == "para_llevar" && pr.Area == "cocina" {
			c.Consumo["INS-13"] += d.Cantidad
		}
	}
	for id, q := range c.Consumo {
		if ins[id].Stock < q {
			return c, E(409, "stock_insuficiente", fmt.Sprintf("%s: requiere %d, disponible %d", id, q, ins[id].Stock))
		}
	}
	return c, nil
}
func TransicionComanda(a, b string) bool {
	return (a == "pendiente" && b == "en_preparacion") || (a == "en_preparacion" && b == "listo")
}
