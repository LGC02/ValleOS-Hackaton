package seguridad

/*
#cgo LDFLAGS: -l:libargon2.so.1
#include <stdint.h>
#include <stddef.h>
extern int argon2id_hash_raw(uint32_t,uint32_t,uint32_t,const void*,size_t,const void*,size_t,void*,size_t);
*/
import "C"
import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unsafe"
)

func aleatorio(n int) ([]byte, error) { b := make([]byte, n); _, e := rand.Read(b); return b, e }
func argon(p string, s []byte) ([]byte, error) {
	if len(p) < 1 || len(p) > 256 || len(s) != 16 {
		return nil, errors.New("credenciales inválidas")
	}
	pw := []byte(p)
	defer clear(pw)
	out := make([]byte, 32)
	r := C.argon2id_hash_raw(3, 65536, 1, unsafe.Pointer(&pw[0]), C.size_t(len(pw)), unsafe.Pointer(&s[0]), C.size_t(len(s)), unsafe.Pointer(&out[0]), 32)
	if r != 0 {
		return nil, errors.New("argon2id falló")
	}
	return out, nil
}
func Password(p string) (string, error) {
	if len(p) < 12 || len(p) > 256 {
		return "", errors.New("contraseña entre 12 y 256 bytes")
	}
	s, e := aleatorio(16)
	if e != nil {
		return "", e
	}
	h, e := argon(p, s)
	if e != nil {
		return "", e
	}
	return "argon2id$v1$" + hex.EncodeToString(s) + "$" + hex.EncodeToString(h), nil
}
func Verificar(p, encoded string) bool {
	v := strings.Split(encoded, "$")
	if len(v) != 4 || v[0] != "argon2id" || v[1] != "v1" {
		return false
	}
	s, e := hex.DecodeString(v[2])
	if e != nil {
		return false
	}
	h, e := hex.DecodeString(v[3])
	if e != nil || len(h) != 32 {
		return false
	}
	got, e := argon(p, s)
	return e == nil && subtle.ConstantTimeCompare(got, h) == 1
}
func Token() (string, error)    { b, e := aleatorio(32); return hex.EncodeToString(b), e }
func HashToken(t string) string { h := sha256.Sum256([]byte(t)); return hex.EncodeToString(h[:]) }
func UUID() (string, error) {
	b, e := aleatorio(16)
	if e != nil {
		return "", e
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}
