package api

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
)

// writeSourceError traduce los errores de dominio propios de un origen a
// respuestas con mensaje fijo. Devuelve false si el error no es uno de ellos
// (el llamador sigue con su switch actual). Los errores de Postgres no
// envuelven ninguna sentinela de origen, así que siempre devuelve false para
// ellos.
func writeSourceError(c *gin.Context, err error) bool {
	return false
}

// writeNotSupported responde 501 cuando el executor del origen del módulo no
// implementa la capacidad pedida (opciones dinámicas o filtrado por acción).
func writeNotSupported(c *gin.Context) {
	writeError(c, http.StatusNotImplemented, "E501_NOT_SUPPORTED", "El origen del módulo no soporta esta operación")
}

// msgSourceNoResponse es el mensaje fijo de los listados cuando el origen falla.
const msgSourceNoResponse = "El origen del módulo no respondió. Intenta de nuevo o contacta al administrador."

// writeSourceInfraError responde un fallo de infraestructura del origen (driver,
// SDK, red, consulta) SIN exponer el error al cliente: el mensaje es fijo y
// termina con una referencia corta "(ref: xxxxxxxx)". El detalle completo, con
// la misma referencia, el slug, la acción y el endpoint, se registra solo en el
// log del servidor. action puede ir vacío cuando la operación no es una acción.
// Es el único punto para errores de driver/SDK de cualquier origen.
func writeSourceInfraError(c *gin.Context, status int, errorCode, message, slug, action string, err error) {
	ref := newErrorRef()
	log.Printf("origen: ref=%s slug=%s action=%q endpoint=%s %s status=%d code=%s: %s",
		ref, slug, action, c.Request.Method, c.Request.URL.Path, status, errorCode, redactSecrets(err.Error()))
	writeError(c, status, errorCode, fmt.Sprintf("%s (ref: %s)", message, ref))
}

// newErrorRef genera una referencia aleatoria de 8 caracteres hexadecimales.
func newErrorRef() string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "00000000"
	}
	return hex.EncodeToString(b)
}

var (
	secretKVPattern  = regexp.MustCompile(`(?i)\b(password|pwd|passwd)=\S+`)
	secretURLPattern = regexp.MustCompile(`(://[^/\s:@]+):[^@\s]+@`)
)

// redactSecrets enmascara contraseñas que un error de driver pudiera arrastrar
// (formato clave=valor o URL con credenciales) antes de escribirlo al log.
func redactSecrets(s string) string {
	s = secretKVPattern.ReplaceAllString(s, "$1=***")
	return secretURLPattern.ReplaceAllString(s, "$1:***@")
}
