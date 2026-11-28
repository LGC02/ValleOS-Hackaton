// Package postgres is a small parameterized libpq adapter. Each operation owns
// its connection; concurrency is bounded. No SQL is interpolated with user data.
package postgres

/*
#cgo pkg-config: libpq
#include <libpq-fe.h>
#include <stdlib.h>
*/
import "C"
import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unsafe"
)

type DB struct {
	dsn   string
	slots chan struct{}
}

func New(dsn string) *DB { return &DB{dsn, make(chan struct{}, 12)} }

type Conn struct{ p *C.PGconn }
type Error struct {
	State   string
	Message string
}

func (e *Error) Error() string { return "postgres " + e.State + ": " + e.Message }
func (d *DB) With(ctx context.Context, fn func(*Conn) error) error {
	select {
	case d.slots <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-d.slots }()
	s := C.CString(d.dsn)
	defer C.free(unsafe.Pointer(s))
	p := C.PQconnectdb(s)
	if p == nil {
		return errors.New("no se pudo crear conexión")
	}
	defer C.PQfinish(p)
	if C.PQstatus(p) != C.CONNECTION_OK {
		return errors.New("PostgreSQL no disponible: " + C.GoString(C.PQerrorMessage(p)))
	}
	c := &Conn{p}
	if _, e := c.Q("SET statement_timeout='10s'"); e != nil {
		return e
	}
	return fn(c)
}

// Tx serializes MVP writes across all processes and takes a consistent snapshot.
func (d *DB) Tx(ctx context.Context, write bool, fn func(*Conn) error) error {
	return d.With(ctx, func(c *Conn) error {
		begin := "BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY"
		if write {
			begin = "BEGIN"
		}
		if _, e := c.Q(begin); e != nil {
			return e
		}
		defer c.Q("ROLLBACK")
		if write {
			if _, e := c.Q("SELECT pg_advisory_xact_lock(28061128)"); e != nil {
				return e
			}
		}
		if e := fn(c); e != nil {
			return e
		}
		_, e := c.Q("COMMIT")
		return e
	})
}
func (c *Conn) result(r *C.PGresult) ([][]string, error) {
	if r == nil {
		return nil, errors.New("sin respuesta PostgreSQL")
	}
	defer C.PQclear(r)
	s := C.PQresultStatus(r)
	if s != C.PGRES_TUPLES_OK && s != C.PGRES_COMMAND_OK {
		return nil, &Error{C.GoString(C.PQresultErrorField(r, C.PG_DIAG_SQLSTATE)), C.GoString(C.PQresultErrorMessage(r))}
	}
	out := make([][]string, 0, int(C.PQntuples(r)))
	for i := C.int(0); i < C.PQntuples(r); i++ {
		row := make([]string, int(C.PQnfields(r)))
		for j := C.int(0); j < C.PQnfields(r); j++ {
			row[int(j)] = C.GoString(C.PQgetvalue(r, i, j))
		}
		out = append(out, row)
	}
	return out, nil
}
func (c *Conn) Q(sql string, args ...any) ([][]string, error) {
	q := C.CString(sql)
	defer C.free(unsafe.Pointer(q))
	v := make([]*C.char, len(args))
	for i, a := range args {
		if a == nil {
			continue
		}
		s := fmt.Sprint(a)
		if strings.ContainsRune(s, 0) {
			return nil, errors.New("parámetro contiene NUL")
		}
		v[i] = C.CString(s)
		defer C.free(unsafe.Pointer(v[i]))
	}
	var pv **C.char
	if len(v) > 0 {
		pv = &v[0]
	}
	return c.result(C.PQexecParams(c.p, q, C.int(len(v)), nil, pv, nil, nil, 0))
}

// Script is exclusively for trusted migration files, never request strings.
func (c *Conn) Script(sql string) error {
	q := C.CString(sql)
	defer C.free(unsafe.Pointer(q))
	_, e := c.result(C.PQexec(c.p, q))
	return e
}
func (c *Conn) JSON(sql string, args ...any) (json.RawMessage, error) {
	r, e := c.Q(sql, args...)
	if e != nil {
		return nil, e
	}
	if len(r) != 1 || len(r[0]) != 1 || !json.Valid([]byte(r[0][0])) {
		return nil, errors.New("consulta JSON inesperada")
	}
	return json.RawMessage(r[0][0]), nil
}
